package vlconfig

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/vodlabs-io/recorder/internal/streamer"
)

func backupFile(t *testing.T, content string) (*StreamersFile, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "streamers.toml")
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	sf, err := NewStreamersFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return sf, path
}

func TestBackupExportRoundTripIncludesRulesAndTags(t *testing.T) {
	source, sourcePath := backupFile(t, `[streamers]
pandalive = ["mine"]
[[rules]]
pandalive = ["mine"]
variant = "540p"
split_size = "1GB"
[[tags]]
name = "즐겨찾기"
color = "blue"
pandalive = ["mine"]
`)
	before, _ := os.ReadFile(sourcePath)
	backup, err := source.ExportBackup()
	if err != nil || backup.Count != 1 {
		t.Fatalf("export: %+v, %v", backup, err)
	}
	current, _ := os.ReadFile(sourcePath)
	if string(current) != string(before) {
		t.Fatal("export modified the source file")
	}
	dest, _ := backupFile(t, "[streamers]\n")
	result, err := dest.ImportBackup(backup.Content, false)
	if err != nil || result.Added != 1 {
		t.Fatalf("import: %+v, %v", result, err)
	}
	id := streamer.StreamerRef{StreamerKey: streamer.StreamerKey{Platform: "pandalive", Username: "mine"}}
	opts := dest.OptionsFor(id)
	if opts.Variant != "540p" || opts.SplitSize != "1GB" || opts.Record || !opts.Monitor {
		t.Fatalf("options were not safely restored: %+v", opts)
	}
	if tags := dest.TagsFor(id.StreamerKey); len(tags) != 1 || tags[0] != "즐겨찾기" {
		t.Fatalf("tags lost: %v", tags)
	}
}

func TestBackupPreviewAndMergeKeepExistingAndSaveRecoveryCopy(t *testing.T) {
	initial := "[streamers]\npandalive = ['mine']\n[[rules]]\npandalive = ['mine']\nvariant = '1080p'\nrecord = true\n"
	sf, path := backupFile(t, initial)
	imported := "[streamers]\npandalive = ['mine', 'new']\nsoop = ['channel']\n[[rules]]\npandalive = ['mine', 'new']\nvariant = '540p'\nrecord = true\n"
	preview, err := sf.ImportBackup(imported, true)
	if err != nil || preview.Added != 2 || preview.Skipped != 1 || preview.BackupPath != "" {
		t.Fatalf("preview: %+v, %v", preview, err)
	}
	data, _ := os.ReadFile(path)
	if string(data) != initial {
		t.Fatal("preview changed the saved list")
	}
	files, _ := filepath.Glob(filepath.Join(filepath.Dir(path), "streamers.before-import-*.toml"))
	if len(files) != 0 {
		t.Fatal("preview created a recovery file")
	}
	result, err := sf.ImportBackup(imported, false)
	if err != nil || result.Added != 2 || result.Skipped != 1 {
		t.Fatalf("merge: %+v, %v", result, err)
	}
	old, err := os.ReadFile(result.BackupPath)
	if err != nil || string(old) != initial {
		t.Fatal("recovery copy did not preserve the exact prior bytes")
	}
	if info, _ := os.Stat(result.BackupPath); info.Mode().Perm() != 0600 {
		t.Fatal("recovery backup is not private")
	}
	mine := streamer.StreamerRef{StreamerKey: streamer.StreamerKey{Platform: "pandalive", Username: "mine"}}
	if opts := sf.OptionsFor(mine); opts.Variant != "1080p" || !opts.Record {
		t.Fatal("existing settings changed")
	}
	data, _ = os.ReadFile(path)
	again, err := sf.ImportBackup(imported, false)
	after, _ := os.ReadFile(path)
	if err != nil || again.Added != 0 || again.Skipped != 3 || string(after) != string(data) {
		t.Fatal("repeated import was not idempotent")
	}
}

func TestBadBackupNeverMutatesCurrentFile(t *testing.T) {
	sf, path := backupFile(t, "[streamers]\nsoop=['keep']\n")
	before, _ := os.ReadFile(path)
	for _, bad := range []string{"", "not [toml", "[session]\nvariant='best'", "[streamers]\nsoop=123", "[streamers]\nrules=[]\n[tags]\nname='bad'", strings.Repeat("x", MaxStreamerBackupBytes+1)} {
		if _, err := sf.ImportBackup(bad, false); err == nil {
			t.Fatalf("accepted invalid backup: %.30s", bad)
		}
		after, _ := os.ReadFile(path)
		if string(after) != string(before) {
			t.Fatal("invalid backup changed the current list")
		}
	}
}

func TestRecoveryBackupFailureDoesNotChangeList(t *testing.T) {
	if os.Geteuid() == 0 || runtime.GOOS == "windows" {
		t.Skip("requires POSIX directory permissions and a non-root user")
	}
	sf, path := backupFile(t, "[streamers]\nsoop=['keep']\n")
	// The existing file is readable, but its directory cannot accept a backup.
	if err := os.Chmod(filepath.Dir(path), 0500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(filepath.Dir(path), 0700) })
	_, err := sf.ImportBackup("[streamers]\npandalive=['new']\n", false)
	if err == nil {
		t.Fatal("import proceeded without a recovery copy")
	}
	data, _ := os.ReadFile(path)
	if !strings.Contains(string(data), "keep") || strings.Contains(string(data), "new") {
		t.Fatal("failed import changed the file")
	}
}

func TestSOOPRestorePreservesOriginalOptionsAndExistingPanda(t *testing.T) {
	sf, _ := backupFile(t, "[streamers]\npandalive=['mine']\nsoop=['existing']\n[[rules]]\nsoop=['existing']\nrecord=false\n")
	result, err := sf.ImportSOOPBackup(`[streamers]
soop=['existing','live','off']
pandalive=['unwanted']
[[rules]]
soop=['live']
record=true
variant='540p'
[[rules]]
soop=['off']
record=false
[[tags]]
name='SOOP 목록'
soop=['live']
`)
	if err != nil || result.Added != 2 || result.Skipped != 1 {
		t.Fatalf("restore: %+v %v", result, err)
	}
	id := func(p, n string) streamer.StreamerRef {
		return streamer.StreamerRef{StreamerKey: streamer.StreamerKey{Platform: p, Username: n}}
	}
	if !sf.AllIDs().Contains(id("pandalive", "mine")) || sf.AllIDs().Contains(id("pandalive", "unwanted")) {
		t.Fatal("Panda registrations changed")
	}
	live := sf.OptionsFor(id("soop", "live"))
	off := sf.OptionsFor(id("soop", "off"))
	existing := sf.OptionsFor(id("soop", "existing"))
	if !live.Record || !live.Monitor || live.Variant != "540p" || off.Record || existing.Record {
		t.Fatalf("options changed: %+v %+v %+v", live, off, existing)
	}
	if len(sf.TagsFor(id("soop", "live").StreamerKey)) != 1 {
		t.Fatal("SOOP tag lost")
	}
	if _, err := os.Stat(result.BackupPath); err != nil {
		t.Fatal("missing recovery copy")
	}
}
