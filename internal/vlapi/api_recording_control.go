package vlapi

import (
	"context"
	"github.com/nats-io/nats.go/micro"
	"time"
)

func (s *Service) handleStopCurrent(req micro.Request)   { s.handleRecordingControl(req, false) }
func (s *Service) handleResumeCurrent(req micro.Request) { s.handleRecordingControl(req, true) }
func (s *Service) handleRecordingControl(req micro.Request, resume bool) {
	id, ok := parseStreamerID(req)
	if !ok {
		return
	}
	if !id.StreamerKey.Valid() {
		respond(req, fail(errInvalidArg, "platform and username are required"))
		return
	}
	operation := s.streamerFuncs.StopCurrent
	if resume {
		operation = s.streamerFuncs.ResumeCurrent
	}
	if operation == nil {
		respond(req, fail(errUnavailable, "녹화 제어를 지원하지 않는 엔진입니다"))
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := operation(ctx, id.StreamerKey); err != nil {
		respond(req, fail(errInvalidArg, err.Error()))
		return
	}
	respond(req, OK("ok"))
}
