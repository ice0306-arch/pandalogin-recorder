package preview

import (
	"context"
	"encoding/json"

	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLiveClipIsTenSecondVideoOnlyAndUsesRecordedLocalFiles(t *testing.T) {
	binary := testFFmpeg(t)
	generator, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("full ffmpeg fixture generator unavailable")
	}

	for _, kind := range []string{"ts", "hls", "hls_fmp4"} {
		t.Run(kind, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "recording with spaces")
			if err := os.MkdirAll(dir, 0700); err != nil {
				t.Fatal(err)
			}
			target := filepath.Join(dir, "pt1_source.ts")
			args := []string{"-hide_banner", "-loglevel", "error", "-f", "lavfi", "-i", "testsrc2=size=320x180:rate=10", "-f", "lavfi", "-i", "anullsrc=channel_layout=mono:sample_rate=48000", "-t", "14", "-c:v", "libx264", "-preset", "ultrafast", "-g", "20", "-pix_fmt", "yuv420p", "-c:a", "aac", "-threads", "1"}
			if strings.HasPrefix(kind, "hls") {
				part := filepath.Join(dir, "pt1_source")
				os.MkdirAll(part, 0700)
				target = filepath.Join(part, "index.m3u8")
				args = append(args, "-f", "hls", "-hls_time", "2", "-hls_list_size", "0")
				if kind == "hls_fmp4" {
					args = append(args, "-hls_segment_type", "fmp4")
				}
			}
			args = append(args, "-y", target)
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			if out, err := exec.CommandContext(ctx, generator, args...).CombinedOutput(); err != nil {
				t.Fatalf("synthetic fixture: %v %s", err, out)
			}
			clipper := NewLiveClipper(func() (string, error) { return binary, nil }, slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelDebug})))
			clip, err := clipper.Clip(ctx, dir)
			if err != nil {
				t.Fatal(err)
			}
			out := filepath.Join(t.TempDir(), "preview.mp4")
			os.WriteFile(out, clip, 0600)
			probe, err := exec.LookPath("ffprobe")
			if err != nil {
				t.Fatal("full ffprobe unavailable")
			}
			if _, err := os.Stat(probe); err != nil {
				t.Fatal("ffprobe fixture companion missing")
			}
			raw, err := exec.CommandContext(ctx, probe, "-v", "error", "-show_streams", "-show_format", "-of", "json", out).Output()
			if err != nil {
				t.Fatal(err)
			}
			var info struct {
				Streams []struct {
					CodecType string `json:"codec_type"`
				}
				Format struct {
					Duration string `json:"duration"`
				}
			}
			if err := json.Unmarshal(raw, &info); err != nil {
				t.Fatal(err)
			}
			if len(info.Streams) != 1 || info.Streams[0].CodecType != "video" {
				t.Fatalf("preview must contain no audio: %s", raw)
			}
			if !strings.HasPrefix(info.Format.Duration, "10.") {
				t.Fatalf("expected approximately 10 seconds, got %s", info.Format.Duration)
			}
			cached, err := clipper.Clip(ctx, dir)
			if err != nil || len(cached) != len(clip) {
				t.Fatal("preview cache unavailable")
			}
		})
	}
}
func TestLivePlaylistRefusesRemotePathsKeysAndSymlinks(t *testing.T) {
	for _, entry := range []string{"https://cdn.example.test/segment.ts", "../outside.ts", "file:///tmp/secret.ts"} {
		dir := t.TempDir()
		os.WriteFile(filepath.Join(dir, "index.m3u8"), []byte("#EXTM3U\n#EXTINF:2,\n"+entry+"\n"), 0600)
		if _, _, err := livePlaylistWindow(dir); err == nil {
			t.Fatal("nonlocal playlist accepted")
		}
	}
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "s.ts"), []byte("fixture"), 0600)
	for _, prefix := range []string{`#EXT-X-KEY:METHOD=AES-128,URI="https://example.test/key"`, `#EXT-X-MAP:URI="../init.mp4"`} {
		os.WriteFile(filepath.Join(dir, "index.m3u8"), []byte("#EXTM3U\n"+prefix+"\n#EXTINF:2,\ns.ts\n"), 0600)
		if _, _, err := livePlaylistWindow(dir); err == nil {
			t.Fatal("external dependency accepted")
		}
	}
	if err := os.Symlink(filepath.Join(dir, "s.ts"), filepath.Join(dir, "linked.ts")); err == nil {
		if _, err := regularLocalFile(dir, "linked.ts"); err == nil {
			t.Fatal("symlink accepted")
		}
	}
}
func TestCancelledLiveClipDoesNotStartEncoder(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	c := NewLiveClipper(func() (string, error) { t.Fatal("cancelled request reached encoder"); return "", nil }, nil)
	_, err := c.Clip(ctx, t.TempDir())
	if err == nil {
		t.Fatal("cancellation ignored")
	}
}

var _ io.Writer = (*clipBuffer)(nil)
