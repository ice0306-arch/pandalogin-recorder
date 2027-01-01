package vlconfig

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/knadh/koanf/providers/confmap"
	"github.com/knadh/koanf/v2"
	tomlv2 "github.com/pelletier/go-toml/v2"
	"github.com/vodlabs-io/recorder/internal/streamer"
)

const MaxStreamerBackupBytes = 256 << 10

type StreamerBackup struct {
	Content string `json:"content"`
	Count   int    `json:"count"`
}

type StreamerImportResult struct {
	Added      int    `json:"added"`
	Skipped    int    `json:"skipped"`
	BackupPath string `json:"backup_path,omitempty"`
}

// ExportBackup serializes only registration data: never logins, cloud identity,
// recordings, or arbitrary settings that happen to sit beside the list.
func (sf *StreamersFile) ExportBackup() (StreamerBackup, error) {
	sf.mu.Lock()
	defer sf.mu.Unlock()
	if err := sf.loadLocked(); err != nil {
		return StreamerBackup{}, err
	}
	data, err := sf.encodeLocked()
	if err != nil {
		return StreamerBackup{}, err
	}
	if len(data) > MaxStreamerBackupBytes {
		return StreamerBackup{}, errors.New("방송자 목록이 백업 파일 크기 제한(256KB)을 초과했습니다")
	}
	return StreamerBackup{Content: string(data), Count: len(sf.allIDsLocked())}, nil
}

func parseStreamerBackup(data []byte) (*StreamersFile, error) {
	if len(data) == 0 || len(data) > MaxStreamerBackupBytes {
		return nil, errors.New("1~256KB 크기의 방송자 목록 TOML 파일을 선택해 주세요")
	}
	var raw map[string]any
	if err := tomlv2.Unmarshal(data, &raw); err != nil {
		return nil, errors.New("올바른 TOML 백업 파일이 아닙니다")
	}
	for key := range raw {
		if key != "streamers" && key != "rules" && key != "tags" {
			return nil, errors.New("방송자 목록 파일만 가져올 수 있습니다. config.toml이나 로그인 파일은 선택하지 마세요")
		}
	}
	table, ok := raw["streamers"].(map[string]any)
	if !ok {
		return nil, errors.New("백업 파일에 [streamers] 등록 목록이 없습니다")
	}
	for _, value := range table {
		if _, ok := stringSliceValue(value); !ok {
			return nil, errors.New("방송자 등록 목록은 문자열 배열이어야 합니다")
		}
	}
	for _, key := range []string{"rules", "tags"} {
		if value, exists := raw[key]; exists {
			items, ok := value.([]any)
			if !ok {
				return nil, fmt.Errorf("%s 항목은 TOML 테이블 배열이어야 합니다", key)
			}
			for _, item := range items {
				if _, ok := item.(map[string]any); !ok {
					return nil, fmt.Errorf("%s 항목이 올바르지 않습니다", key)
				}
			}
		}
	}
	k := koanf.New(".")
	if err := k.Load(confmap.Provider(raw, "."), nil); err != nil {
		return nil, errors.New("백업 내용을 읽을 수 없습니다")
	}
	listed, err := loadListed(k)
	if err != nil {
		return nil, errors.New("백업의 방송자 목록이 올바르지 않습니다")
	}
	rules, err := loadRules(k)
	if err != nil {
		return nil, errors.New("백업의 방송자별 설정이 올바르지 않습니다")
	}
	return &StreamersFile{listed: listed, rules: rules, tags: loadTags(k)}, nil
}

// ImportBackup merges only new registrations. Existing recording options and
// tags remain untouched. New registrations retain their quality/storage options
// but start as monitored, recording-off entries rather than ephemeral one-shots.
// preview parses/counts only; applying makes a private recovery copy first.
func (sf *StreamersFile) ImportBackup(content string, preview bool) (StreamerImportResult, error) {
	return sf.importBackup(content, preview, true)
}

// ImportSOOPBackup restores only SOOP registrations, preserving their saved
// recording options. Existing local registrations always win.
func (sf *StreamersFile) ImportSOOPBackup(content string) (StreamerImportResult, error) {
	incoming, err := parseStreamerBackup([]byte(content))
	if err != nil {
		return StreamerImportResult{}, err
	}
	filtered := &StreamersFile{tags: incoming.tags}
	for _, id := range incoming.AllIDs() {
		if id.Platform == "soop" {
			filtered.listed = append(filtered.listed, id)
		}
	}
	for _, r := range incoming.rules {
		rule := streamerRule{RuleOptions: r.RuleOptions}
		for _, id := range r.ids() {
			if id.Platform == "soop" {
				_ = rule.addID(id)
			}
		}
		if !rule.isEmpty() {
			filtered.rules = append(filtered.rules, rule)
		}
	}
	data, err := filtered.encodeLocked()
	if err != nil {
		return StreamerImportResult{}, err
	}
	return sf.importBackup(string(data), false, false)
}

func (sf *StreamersFile) importBackup(content string, preview, pauseNew bool) (StreamerImportResult, error) {
	incoming, err := parseStreamerBackup([]byte(content))
	if err != nil {
		return StreamerImportResult{}, err
	}
	ids := incoming.AllIDs()
	sf.mu.Lock()
	defer sf.mu.Unlock()
	if err := sf.loadLocked(); err != nil {
		return StreamerImportResult{}, err
	}
	known := make(map[string]bool)
	for _, id := range sf.allIDsLocked() {
		known[id.String()] = true
	}
	var added streamer.StreamerRefs
	result := StreamerImportResult{}
	for _, id := range ids {
		if known[id.String()] {
			result.Skipped++
			continue
		}
		known[id.String()] = true
		added = append(added, id)
		result.Added++
	}
	if preview || len(added) == 0 {
		return result, nil
	}
	merged := &StreamersFile{listed: append(slices.Clone(sf.listed), added...), rules: slices.Clone(sf.rules)}
	for _, t := range sf.tags {
		copy := tag{name: t.name, color: t.color, usernames: map[string][]string{}, uRLs: slices.Clone(t.uRLs)}
		for p, names := range t.usernames {
			copy.usernames[p] = slices.Clone(names)
		}
		merged.tags = append(merged.tags, copy)
	}
	for _, r := range incoming.rules {
		filtered := streamerRule{RuleOptions: r.RuleOptions}
		for _, id := range r.ids() {
			if added.Contains(id) {
				_ = filtered.addID(id)
			}
		}
		if !filtered.isEmpty() {
			merged.rules = append(merged.rules, filtered)
		}
	}
	for _, t := range incoming.tags {
		filtered := tag{name: t.name, color: t.color, usernames: map[string][]string{}}
		for _, key := range t.members() {
			if added.Contains(streamer.StreamerRef{StreamerKey: key}) {
				filtered.add(key)
			}
		}
		if filtered.count() == 0 {
			continue
		}
		if index := indexTag(merged.tags, filtered.name); index >= 0 {
			merged.tags[index].merge(filtered)
		} else {
			merged.tags = append(merged.tags, filtered)
		}
	}
	sortTags(merged.tags)
	record, monitor := false, true
	paused := streamerRule{RuleOptions: RuleOptions{Monitor: &monitor}}
	if pauseNew {
		paused.Record = &record
	}
	for _, id := range added {
		_ = paused.addID(id)
	}
	merged.rules = append(merged.rules, paused)
	data, err := merged.encodeLocked()
	if err != nil {
		return StreamerImportResult{}, err
	}
	if len(data) > MaxStreamerBackupBytes {
		return StreamerImportResult{}, errors.New("병합된 목록이 256KB를 초과합니다")
	}
	before, err := os.ReadFile(sf.path)
	if err != nil {
		return StreamerImportResult{}, err
	}
	backup, err := os.CreateTemp(filepath.Dir(sf.path), "streamers.before-import-*.toml")
	if err != nil {
		return StreamerImportResult{}, errors.New("변경 전 목록을 백업할 수 없어 가져오기를 중단했습니다")
	}
	result.BackupPath = backup.Name()
	_, writeErr := backup.Write(before)
	if writeErr == nil {
		writeErr = backup.Sync()
	}
	closeErr := backup.Close()
	if writeErr != nil || closeErr != nil {
		return StreamerImportResult{}, errors.New("변경 전 목록의 백업 저장에 실패했습니다")
	}
	if err := writeFileAtomic(sf.path, data, 0600); err != nil {
		return StreamerImportResult{}, err
	}
	sf.listed, sf.rules, sf.tags = merged.listed, merged.rules, merged.tags
	sf.lastWrittenHash = sha256.Sum256(data)
	return result, nil
}
