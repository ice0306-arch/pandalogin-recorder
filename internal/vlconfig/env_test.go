package vlconfig

import "testing"

func TestEnvConfig(t *testing.T) {
	t.Setenv("VLREC_DAEMON_PORT", " 14222 ")
	t.Setenv("VLREC_LOG_MODE", "")
	got := EnvConfig()
	if got["daemon.port"] != "14222" {
		t.Errorf("daemon.port = %v, want 14222", got["daemon.port"])
	}
	if _, ok := got["logger.mode"]; ok {
		t.Error("an empty variable became a config value")
	}
}

func TestEnvConfigLists(t *testing.T) {
	t.Setenv("VLREC_WEB_TRUSTED_PROXIES", " 10.0.0.0/8, ,172.16.0.0/12")
	got, ok := EnvConfig()["web.trusted_proxies"].([]string)
	if !ok || len(got) != 2 || got[0] != "10.0.0.0/8" || got[1] != "172.16.0.0/12" {
		t.Errorf("web.trusted_proxies = %#v", EnvConfig()["web.trusted_proxies"])
	}
}

func TestPersonalFileLoggerEnvironment(t *testing.T) {
	for name, key := range map[string]string{"VLREC_LOG_MODE": "logger.mode", "VLREC_CLOUD_LOG_MODE": "cloud.logger.mode", "VLREC_DAEMON_LOG_MODE": "daemon.logger.mode", "VLREC_SESSION_LOG_MODE": "session.logger.mode", "VLREC_SCRAPER_LOG_MODE": "scraper.logger.mode"} {
		t.Setenv(name, "file")
		if got := EnvConfig()[key]; got != "file" {
			t.Fatalf("%s did not enable file logging: %v", name, got)
		}
	}
}
