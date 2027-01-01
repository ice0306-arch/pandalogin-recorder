package preview

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

var ErrClipUnsupported = errors.New("recording format is not supported by live preview")
var ErrClipNotReady = errors.New("recording preview is not ready")
var partPrefix = regexp.MustCompile(`^pt([0-9]+)_`)
var mapURI = regexp.MustCompile(`URI="([^"]+)"`)

const maxClipBytes = 2 << 20
const maxTailBytes = 16 << 20

type clipCache struct {
	at   time.Time
	data []byte
}

// LiveClipper runs one low-priority, single-threaded encoder at a time. It
// reads only snapshots of already-recorded local media; no platform connection.
type LiveClipper struct {
	path  func() (string, error)
	log   *slog.Logger
	sem   chan struct{}
	mu    sync.Mutex
	cache map[string]clipCache
}

func NewLiveClipper(path func() (string, error), log *slog.Logger) *LiveClipper {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &LiveClipper{path: path, log: log, sem: make(chan struct{}, 1), cache: map[string]clipCache{}}
}
func (c *LiveClipper) cached(dir string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	v, ok := c.cache[dir]
	return v.data, ok && time.Since(v.at) < 8*time.Second
}
func (c *LiveClipper) Clip(ctx context.Context, dir string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	absolute, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	dir = absolute
	if data, ok := c.cached(dir); ok {
		return data, nil
	}
	select {
	case c.sem <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	defer func() { <-c.sem }()
	if data, ok := c.cached(dir); ok {
		return data, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	temp, err := os.MkdirTemp("", "vlrec-hover-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(temp)
	input, seek, err := prepareLiveInput(dir, temp)
	if err != nil {
		return nil, err
	}
	binary, err := c.path()
	if err != nil {
		return nil, err
	}
	args := []string{"-hide_banner", "-loglevel", "error", "-nostdin", "-threads", "1", "-filter_threads", "1", "-protocol_whitelist", "file,pipe"}
	if strings.HasSuffix(input, ".m3u8") {
		args = append(args, "-allowed_extensions", "ALL", "-ss", seek)
	} else {
		args = append(args, "-sseof", "-10")
	}
	args = append(args, "-i", input, "-t", "10", "-map", "0:v:0", "-an", "-sn", "-dn", "-map_metadata", "-1", "-map_chapters", "-1", "-vf", "scale=480:270:force_original_aspect_ratio=decrease:force_divisible_by=2", "-r", "10", "-c:v", "libx264", "-preset", "ultrafast", "-crf", "30", "-maxrate", "600k", "-bufsize", "1M", "-threads", "1", "-pix_fmt", "yuv420p", "-movflags", "frag_keyframe+empty_moov+default_base_moof", "-f", "mp4", "pipe:1")
	cmd := exec.CommandContext(ctx, binary, args...)
	lowerPriority(cmd)
	out := &clipBuffer{limit: maxClipBytes}
	stderr := &clipBuffer{limit: 16 << 10, discard: true}
	cmd.Stdout = out
	cmd.Stderr = stderr
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	afterStart(cmd)
	if err := cmd.Wait(); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		c.log.Info("Local recording preview unavailable", "error", err, "detail", stderr.String())
		return nil, ErrClipNotReady
	}
	if out.Len() < 24 || !bytes.Contains(out.Bytes()[:min(out.Len(), 64)], []byte("ftyp")) {
		return nil, ErrClipNotReady
	}
	data := bytes.Clone(out.Bytes())
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.cache) >= 4 {
		var oldest string
		var at time.Time
		for key, value := range c.cache {
			if oldest == "" || value.at.Before(at) {
				oldest, at = key, value.at
			}
		}
		delete(c.cache, oldest)
	}
	c.cache[dir] = clipCache{at: time.Now(), data: data}
	return data, nil
}

type clipBuffer struct {
	bytes.Buffer
	limit   int
	discard bool
}

func (b *clipBuffer) Write(p []byte) (int, error) {
	n := len(p)
	left := b.limit - b.Len()
	if n > left {
		if left > 0 {
			b.Buffer.Write(p[:left])
		}
		if b.discard {
			return n, nil
		}
		return max(0, left), errors.New("preview output size limit")
	}
	return b.Buffer.Write(p)
}

func prepareLiveInput(dir, temp string) (input, seek string, err error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", "", err
	}
	type candidate struct {
		name  string
		index int
	}
	var files []candidate
	for _, entry := range entries {
		match := partPrefix.FindStringSubmatch(entry.Name())
		if len(match) != 2 || entry.Type()&os.ModeSymlink != 0 {
			continue
		}
		index, _ := strconv.Atoi(match[1])
		ext := strings.ToLower(filepath.Ext(entry.Name()))
		if entry.IsDir() || ext == ".ts" || ext == ".webm" || ext == ".mkv" {
			files = append(files, candidate{name: entry.Name(), index: index})
		}
	}
	sort.Slice(files, func(i, j int) bool { return files[i].index > files[j].index })
	for _, file := range files[:min(len(files), 2)] {
		source := filepath.Join(dir, file.name)
		info, e := os.Stat(source)
		if e != nil {
			continue
		}
		if info.IsDir() {
			data, offset, e := livePlaylistWindow(source)
			if e != nil {
				continue
			}
			input = filepath.Join(temp, "recent.m3u8")
			if e = os.WriteFile(input, data, 0600); e != nil {
				return "", "", e
			}
			return input, offset, nil
		}
		if !info.IsDir() && filepath.Ext(source) != ".ts" {
			return "", "", ErrClipUnsupported
		}
		if info.Mode().IsRegular() && info.Size() > 188*3 {
			f, e := os.Open(source)
			if e != nil {
				continue
			}
			start := max(int64(0), info.Size()-maxTailBytes)
			data, e := io.ReadAll(io.NewSectionReader(f, start, info.Size()-start))
			f.Close()
			if e != nil {
				continue
			}
			syncAt := -1
			for i := 0; i < min(1024, len(data)-376); i++ {
				if data[i] == 0x47 && data[i+188] == 0x47 && data[i+376] == 0x47 {
					syncAt = i
					break
				}
			}
			if syncAt < 0 {
				continue
			}
			input = filepath.Join(temp, "recent.ts")
			if e = os.WriteFile(input, data[syncAt:], 0600); e != nil {
				return "", "", e
			}
			return input, "", nil
		}
	}
	return "", "", ErrClipNotReady
}

type liveSegment struct {
	name, mapFile string
	duration      float64
	encrypted     bool
}

func regularLocalFile(dir, name string) (string, error) {
	if name == "" || name == "." || name == ".." || strings.ContainsAny(name, "/\\:\r\n?#") || filepath.Base(name) != name {
		return "", ErrClipNotReady
	}
	p := filepath.Join(dir, name)
	info, err := os.Lstat(p)
	if err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
		return "", ErrClipNotReady
	}
	return p, nil
}

// Rebuild a short VOD playlist naming only known local files. Never pass the
// recorded playlist's remote URIs, keys, or arbitrary tags to ffmpeg.
func livePlaylistWindow(dir string) ([]byte, string, error) {
	p, err := regularLocalFile(dir, "index.m3u8")
	if err != nil {
		return nil, "", err
	}
	f, err := os.Open(p)
	if err != nil {
		return nil, "", err
	}
	data, err := io.ReadAll(io.LimitReader(f, (8<<20)+1))
	f.Close()
	if err != nil || len(data) > 8<<20 {
		return nil, "", ErrClipNotReady
	}
	var segments []liveSegment
	currentMap := ""
	duration := float64(0)
	encrypted := false
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "#EXT-X-KEY:"):
			encrypted = !strings.Contains(line, "METHOD=NONE")
		case strings.HasPrefix(line, "#EXT-X-MAP:"):
			m := mapURI.FindStringSubmatch(line)
			if len(m) != 2 {
				return nil, "", ErrClipNotReady
			}
			currentMap = m[1]
		case strings.HasPrefix(line, "#EXTINF:"):
			duration, _ = strconv.ParseFloat(strings.TrimSuffix(strings.SplitN(strings.TrimPrefix(line, "#EXTINF:"), ",", 2)[0], ","), 64)
		case line != "" && !strings.HasPrefix(line, "#"):
			if duration <= 0 || duration > 60 {
				return nil, "", ErrClipNotReady
			}
			segments = append(segments, liveSegment{name: line, mapFile: currentMap, duration: duration, encrypted: encrypted})
			if len(segments) > 8 {
				segments = segments[1:]
			}
			duration = 0
		}
	}
	if len(segments) == 0 {
		return nil, "", ErrClipNotReady
	}
	total := float64(0)
	start := len(segments)
	for start > 0 && total < 12 {
		start--
		total += segments[start].duration
	}
	segments = segments[start:]
	var out strings.Builder
	out.WriteString("#EXTM3U\n#EXT-X-VERSION:7\n#EXT-X-TARGETDURATION:60\n#EXT-X-PLAYLIST-TYPE:VOD\n")
	lastMap := ""
	for _, segment := range segments {
		if segment.encrypted {
			return nil, "", ErrClipNotReady
		}
		name, e := regularLocalFile(dir, segment.name)
		if e != nil {
			return nil, "", e
		}
		if segment.mapFile != "" && segment.mapFile != lastMap {
			m, e := regularLocalFile(dir, segment.mapFile)
			if e != nil {
				return nil, "", e
			}
			fmt.Fprintf(&out, "#EXT-X-MAP:URI=%q\n", m)
			lastMap = segment.mapFile
		}
		fmt.Fprintf(&out, "#EXTINF:%.3f,\n%s\n", segment.duration, name)
	}
	out.WriteString("#EXT-X-ENDLIST\n")
	return []byte(out.String()), strconv.FormatFloat(max(float64(0), total-10), 'f', 3, 64), nil
}
