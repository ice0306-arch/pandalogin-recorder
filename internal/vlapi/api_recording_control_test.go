package vlapi

import (
	"context"
	"encoding/json"
	"github.com/vodlabs-io/recorder/internal/streamer"
	"testing"
)

func TestManualRecordingControlsKeepPersistentRulesUntouched(t *testing.T) {
	s, _ := newManyService(t, "[streamers]\nsoop=['fixture']\n")
	s.streamersFile.Load()
	calls := []string{}
	s.streamerFuncs.StopCurrent = func(_ context.Context, key streamer.StreamerKey) error {
		calls = append(calls, "stop:"+key.Username)
		return nil
	}
	s.streamerFuncs.ResumeCurrent = func(_ context.Context, key streamer.StreamerKey) error {
		calls = append(calls, "resume:"+key.Username)
		return nil
	}
	for _, resume := range []bool{false, true} {
		req := jsonRequest(t, map[string]string{"platform": "soop", "username": "fixture"})
		s.handleRecordingControl(req, resume)
		var out Response[string]
		if err := json.Unmarshal(req.reply, &out); err != nil || !out.OK {
			t.Fatalf("control failed: %s", req.reply)
		}
	}
	if len(calls) != 2 || calls[0] != "stop:fixture" || calls[1] != "resume:fixture" {
		t.Fatal("wrong recording control callbacks")
	}
	if !s.streamersFile.OptionsFor(streamer.StreamerRef{StreamerKey: streamer.StreamerKey{Platform: "soop", Username: "fixture"}}).Record {
		t.Fatal("control rewrote record=false")
	}
}
