package vlapi

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalDiagnosticsExportsStatusAndScrubbedLogsWithoutCredentials(t *testing.T) {
	s, _ := newManyService(t, "[streamers]\nsoop=['fixture_channel']\n")
	if err := s.streamersFile.Load(); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	s.appConfig.Cloud.Logger.Directory = dir
	log := "msg=authenticated-check platform=soop cookie_count=3\nplatform=soop status=restricted streamer=fixture_channel\nCookie=AuthTicket=private-cookie\nAuthorization=Bearer private-auth\nurl=https://cdn.example.test/path/private-token?aid=secret-grant\npassword=private-password\nreason=playback_result_-6\n"
	log += "stream_url=HTTPS://example.test/PATH_MARKER#FRAGMENT_MARKER\n" +
		"error=part.ts?x=QUERY_MARKER\nsig=VALUE_MARKER\n" +
		"message=Bearer HEADER_MARKER\n"
	if err := os.WriteFile(filepath.Join(dir, "cloud.log"), []byte(log), 0600); err != nil {
		t.Fatal(err)
	}
	req := jsonRequest(t, struct{}{})
	s.handleLocalDiagnostics(req)
	var response Response[struct {
		Content string `json:"content"`
	}]
	if err := json.Unmarshal(req.reply, &response); err != nil || !response.OK {
		t.Fatalf("export: %s %v", req.reply, err)
	}
	var report map[string]any
	if err := json.Unmarshal([]byte(response.Data.Content), &report); err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"_MARKER", "private-cookie", "private-auth", "private-token", "private-password", "secret-grant"} {
		if strings.Contains(response.Data.Content, secret) {
			t.Fatalf("secret leaked: %s", secret)
		}
	}
	for _, expected := range []string{"fixture_channel", "status=restricted", "playback_result_-6", "personal_revision", "saved_session_items=3"} {
		if !strings.Contains(response.Data.Content, expected) {
			t.Fatalf("missing diagnostic %s", expected)
		}
	}
	if len(req.reply) > 1<<20 {
		t.Fatal("report exceeds NATS payload limit")
	}
}
