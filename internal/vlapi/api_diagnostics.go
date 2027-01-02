package vlapi

import (
	"context"
	"encoding/json"
	"github.com/nats-io/nats.go/micro"
	"github.com/vodlabs-io/recorder/internal/errreport"
	"github.com/vodlabs-io/recorder/internal/version"
	"github.com/vodlabs-io/recorder/internal/vlconfig"
	"github.com/vodlabs-io/recorder/internal/vllog"
	"github.com/vodlabs-io/recorder/internal/vlstate"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

var diagnosticSecret = regexp.MustCompile(`(?i)cookie|authticket|sesskey|authorization|password|secret|jwt|credential|signature|token|api.?key|nkey|seed|\baid\b`)
var diagnosticCount = regexp.MustCompile(`cookie_count="?([0-9]+)"?`)
var diagnosticURL = regexp.MustCompile(`(?i)(?:https?|wss?|nats|rtmps?)://[^\s"'<>]+`)

func scrubDiagnosticLog(text string) string {
	var out strings.Builder
	home, _ := os.UserHomeDir()
	for _, line := range strings.Split(text, "\n") {
		line = diagnosticCount.ReplaceAllString(line, "saved_session_items=$1")
		if diagnosticSecret.MatchString(line) {
			out.WriteString("[sensitive log line removed]\n")
			continue
		}
		line = errreport.ScrubString(line)
		line = diagnosticURL.ReplaceAllString(line, "[URL removed]")
		if home != "" {
			line = strings.ReplaceAll(line, home, "~")
		}
		out.WriteString(line)
		out.WriteByte('\n')
	}
	return out.String()
}

// This local-only endpoint writes nothing and sends nothing externally.
// It exports a whitelist of status fields and bounded, scrubbed log tails.
func (s *Service) handleLocalDiagnostics(req micro.Request) {
	type entry struct {
		StoppedByUser bool   `json:"stopped_by_user,omitempty"`
		Platform      string `json:"platform"`
		Username      string `json:"username"`
		Record        bool   `json:"record"`
		Monitor       bool   `json:"monitor"`
		Status        string `json:"status"`
		Activity      string `json:"activity"`
	}
	type account struct {
		Platform string `json:"platform"`
		Stored   bool   `json:"stored"`
		Healthy  bool   `json:"healthy"`
	}
	type logFile struct {
		Name string `json:"name"`
		Text string `json:"text"`
	}
	report := struct {
		GeneratedAt      string    `json:"generated_at"`
		Version          string    `json:"version"`
		Commit           string    `json:"commit"`
		OS               string    `json:"os"`
		Arch             string    `json:"arch"`
		PersonalRevision int       `json:"personal_revision"`
		Accounts         []account `json:"accounts"`
		Streamers        []entry   `json:"streamers"`
		Logs             []logFile `json:"logs"`
		Notice           string    `json:"notice"`
	}{GeneratedAt: time.Now().UTC().Format(time.RFC3339), Version: version.Version, Commit: version.Commit, OS: runtime.GOOS, Arch: runtime.GOARCH, PersonalRevision: 10, Notice: "Recent log tails only; credential-bearing lines and URLs removed. This file remains local until you share it."}
	for _, platform := range []string{"soop", "pandalive"} {
		a := account{Platform: platform}
		if s.cookies != nil {
			sess, ok := s.cookies.Get(platform)
			a.Stored = ok
			a.Healthy = ok && sess.Healthy
		}
		report.Accounts = append(report.Accounts, a)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if s.streamersFile != nil {
		for i, id := range s.streamersFile.AllIDs() {
			if i >= 500 {
				break
			}
			o := s.streamersFile.OptionsFor(id)
			e := entry{Platform: id.Platform, Username: id.Username, Record: o.Record, Monitor: o.Monitor}
			if s.kv != nil {
				if doc, err := vlstate.GetStreamerDoc(ctx, s.kv, id.StreamerKey); err == nil {
					e.Status = string(doc.Status)
					e.Activity = doc.Activity
					e.StoppedByUser = doc.StoppedByUser
				}
			}
			report.Streamers = append(report.Streamers, e)
		}
	}
	dirs := []string{vlconfig.DefaultCacheFilePath("logs")}
	for _, cfg := range []vlconfig.LoggerConfig{s.appConfig.Daemon.Logger, s.appConfig.Cloud.Logger, s.appConfig.Scraper.Logger, s.appConfig.Session.Logger, s.appConfig.Processing.Logger} {
		if cfg.Directory != "" {
			dirs = append(dirs, cfg.Directory)
		} else {
			dirs = append(dirs, filepath.Dir(vllog.FilePath(cfg)))
		}
	}
	budget := 192 << 10
	for _, file := range errreport.LogTails(dirs...) {
		if budget <= 0 {
			break
		}
		data := file.Data
		limit := min(32<<10, budget)
		if len(data) > limit {
			data = data[len(data)-limit:]
			i := strings.IndexByte(string(data), '\n')
			if i < 0 {
				continue
			}
			data = data[i+1:]
		}
		text := scrubDiagnosticLog(string(data))
		budget -= len(text)
		report.Logs = append(report.Logs, logFile{Name: file.Name, Text: text})
	}
	data, err := json.MarshalIndent(report, "", "  ")
	// Keep the nested JSON string below the local NATS payload ceiling.
	for err == nil && len(data) > 256<<10 && len(report.Logs) > 0 {
		report.Logs = report.Logs[:len(report.Logs)-1]
		data, err = json.MarshalIndent(report, "", "  ")
	}

	if err != nil {
		respond(req, fail(errInternal, "진단 파일을 만들지 못했습니다"))
		return
	}
	respond(req, OK(struct {
		Content string `json:"content"`
	}{Content: string(data)}))
}
