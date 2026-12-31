package vlapi

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/vodlabs-io/recorder/internal/vlconfig"
)

func TestBackupAPIExportPreviewAndImport(t *testing.T) {
	s, path := newManyService(t, "[streamers]\npandalive=['mine']\n")
	s.signals.Resubscribe = make(chan struct{}, 1)
	req := jsonRequest(t, struct{}{})
	s.handleStreamerBackupExport(req)
	var exported Response[vlconfig.StreamerBackup]
	if err := json.Unmarshal(req.reply, &exported); err != nil || !exported.OK || exported.Data.Count != 1 {
		t.Fatalf("export failed: %s", req.reply)
	}
	if !strings.Contains(exported.Data.Content, "mine") {
		t.Fatal("export omitted registration")
	}
	content := "[streamers]\npandalive=['mine']\nsoop=['new']\n"
	req = jsonRequest(t, map[string]any{"content": content, "preview": true})
	s.handleStreamerBackupImport(req)
	if len(s.signals.Resubscribe) != 0 {
		t.Fatal("preview requested a subscription change")
	}
	data, _ := os.ReadFile(path)
	if strings.Contains(string(data), "new") {
		t.Fatal("preview changed the list")
	}
	req = jsonRequest(t, map[string]any{"content": content})
	s.handleStreamerBackupImport(req)
	var result Response[vlconfig.StreamerImportResult]
	if err := json.Unmarshal(req.reply, &result); err != nil || !result.OK || result.Data.Added != 1 || result.Data.Skipped != 1 {
		t.Fatalf("import failed: %s", req.reply)
	}
	if len(s.signals.Resubscribe) != 1 {
		t.Fatal("import did not refresh registration")
	}
	if _, err := os.Stat(result.Data.BackupPath); err != nil {
		t.Fatal("missing recovery copy")
	}
}

func TestBackupAPIRejectsSettingsFileWithoutChangingList(t *testing.T) {
	s, path := newManyService(t, "[streamers]\npandalive=['mine']\n")
	before, _ := os.ReadFile(path)
	req := jsonRequest(t, map[string]any{"content": "[session]\nvariant='best'\n"})
	s.handleStreamerBackupImport(req)
	var response Response[vlconfig.StreamerImportResult]
	_ = json.Unmarshal(req.reply, &response)
	after, _ := os.ReadFile(path)
	if response.OK || string(before) != string(after) {
		t.Fatal("non-registration file was imported")
	}
}
