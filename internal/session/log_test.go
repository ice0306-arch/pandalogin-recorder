package session

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/vodlabs-io/recorder/internal/stream"
)

func TestSessionLogOnlyRecordsStreamHost(t *testing.T) {
	w := &worker{}
	w.output.BaseOutDir = t.TempDir()
	if err := w.openLog(); err != nil {
		t.Fatal(err)
	}
	const raw = "https://USER_MARKER@cdn.example.test/PATH_MARKER?x=QUERY_MARKER#FRAGMENT_MARKER"
	variants := stream.List{{QualityID: "720p", URL: raw}}
	w.selectedStream = &variants[0]
	w.logStreamVariants(variants)
	w.logger.Warn("playlist failed", "error", errors.New("GET "+raw+" failed"))
	w.closeLog()
	if w.selectedStream.URL != raw {
		t.Fatal("logging changed the playback URL")
	}
	data, err := os.ReadFile(filepath.Join(w.output.BaseOutDir, sessionLogName))
	if err != nil {
		t.Fatal(err)
	}
	line := string(data)
	for _, want := range []string{"Stream variant", "host=cdn.example.test", "quality=720p", "selected=true", "playlist failed"} {
		if !strings.Contains(line, want) {
			t.Errorf("missing %q in session log", want)
		}
	}
	for _, unwanted := range []string{"_MARKER", "stream_url", "://", "?x="} {
		if strings.Contains(line, unwanted) {
			t.Errorf("unexpected %q in session log", unwanted)
		}
	}
}
