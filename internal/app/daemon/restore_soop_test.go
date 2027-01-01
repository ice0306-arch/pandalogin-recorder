package daemon

import (
	"github.com/vodlabs-io/recorder/internal/streamer"
	"github.com/vodlabs-io/recorder/internal/vlconfig"
	"os"
	"path/filepath"
	"testing"
)

func TestOriginalSOOPMigrationRunsOnceAndLeavesSourceUntouched(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "original.toml")
	target := filepath.Join(dir, "streamers.toml")
	marker := filepath.Join(dir, "soop-migration-v6.done")
	original := "[streamers]\nsoop=['original']\npandalive=['other']\n"
	if err := os.WriteFile(source, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte("[streamers]\npandalive=['mine']\n"), 0600); err != nil {
		t.Fatal(err)
	}
	sf, err := vlconfig.NewStreamersFile(target)
	if err != nil {
		t.Fatal(err)
	}
	result, err := restoreOriginalSOOP(sf, source, marker)
	if err != nil || result.Added != 1 {
		t.Fatalf("migration: %+v %v", result, err)
	}
	if len(sf.AllIDs()) != 2 {
		t.Fatalf("unexpected list: %v", sf.AllIDs())
	}
	data, _ := os.ReadFile(source)
	if string(data) != original {
		t.Fatal("original list was changed")
	}
	// A later launch must respect the user's removal.
	sf.RemoveID(streamer.StreamerRef{StreamerKey: streamer.StreamerKey{Platform: "soop", Username: "original"}})
	if err := sf.Write(); err != nil {
		t.Fatal(err)
	}
	result, err = restoreOriginalSOOP(sf, source, marker)
	if err != nil || result.Added != 0 || len(sf.AllIDs()) != 1 {
		t.Fatal("migration ran twice")
	}
}
func TestMissingOriginalSOOPListDoesNotMarkMigrationComplete(t *testing.T) {
	dir := t.TempDir()
	marker := filepath.Join(dir, "done")
	sf, err := vlconfig.NewStreamersFile(filepath.Join(dir, "streamers.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := restoreOriginalSOOP(sf, filepath.Join(dir, "missing.toml"), marker); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatal("missing source was marked migrated")
	}
}
