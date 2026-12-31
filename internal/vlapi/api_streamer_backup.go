package vlapi

import (
	"encoding/json"

	"github.com/nats-io/nats.go/micro"
)

// Backup endpoints contain only registered streamer settings. Filesystem paths
// are never accepted from the webview and credentials are never exported.
func (s *Service) handleStreamerBackupExport(req micro.Request) {
	s.tagsMu.Lock()
	defer s.tagsMu.Unlock()
	result, err := s.streamersFile.ExportBackup()
	if err != nil {
		respond(req, fail(errInternal, err.Error()))
		return
	}
	respond(req, OK(result))
}

func (s *Service) handleStreamerBackupImport(req micro.Request) {
	var payload struct {
		Content string `json:"content"`
		Preview bool   `json:"preview"`
	}
	if err := json.Unmarshal(req.Data(), &payload); err != nil {
		respond(req, fail(errInvalidArg, "백업 요청을 읽을 수 없습니다"))
		return
	}
	s.tagsMu.Lock()
	result, err := s.streamersFile.ImportBackup(payload.Content, payload.Preview)
	s.tagsMu.Unlock()
	if err != nil {
		respond(req, fail(errInvalidArg, err.Error()))
		return
	}
	if !payload.Preview && result.Added > 0 {
		s.publishTagsLogged()
		s.resubscribe()
	}
	respond(req, OK(result))
}
