package session

import (
	"context"
	"github.com/vodlabs-io/recorder/internal/recording"
	"github.com/vodlabs-io/recorder/internal/streamer"
	"github.com/vodlabs-io/recorder/internal/vlconfig"
	"github.com/vodlabs-io/recorder/internal/vlstate"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func manualRegistry(t *testing.T) (*Registry, *worker, context.Context) {
	r, _ := resumeRegistry(t)
	path := filepath.Join(t.TempDir(), "streamers.toml")
	os.WriteFile(path, []byte("[streamers]\ntwitch=['alice']\n"), 0600)
	var err error
	r.streamersFile, err = vlconfig.NewStreamersFile(path)
	if err != nil {
		t.Fatal(err)
	}
	r.store.Reconcile(context.Background(), []vlstate.DocSeed{{ID: streamer.StreamerRef{StreamerKey: resumeKey}, Opts: vlstate.DocOptions{Record: true, Monitor: true}}})
	w := &worker{SessionID: "manual-session", strKey: resumeKey, resume: r.resume, resumeWindow: time.Minute}
	w.output.Parts = []recording.Part{{Path: "fixture"}}
	str := liveState(time.Now().Add(-time.Hour).Unix())
	w.str.Store(&str)
	ctx, cancel := context.WithCancel(context.Background())
	w.setCancel(cancel)
	t.Cleanup(cancel)
	dir := t.TempDir()
	w.pubOutDir.Store(&dir)
	r.workers[resumeKey] = w
	return r, w, ctx
}
func TestStopCurrentPreservesAutoRecordAndBlocksSameBroadcastUntilResume(t *testing.T) {
	r, w, workerCtx := manualRegistry(t)
	ctx := context.Background()
	if err := r.StopCurrent(ctx, resumeKey); err != nil {
		t.Fatal(err)
	}
	select {
	case <-workerCtx.Done():
	default:
		t.Fatal("recording was not cancelled")
	}
	if w.stopReason() != stopUserFinished || w.resumable() {
		t.Fatal("manual stop must finish rather than become resumable")
	}
	if !r.streamersFile.OptionsFor(streamer.StreamerRef{StreamerKey: resumeKey}).Record {
		t.Fatal("automatic recording was switched off")
	}
	doc, err := vlstate.GetStreamerDoc(ctx, r.kv, resumeKey)
	if err != nil || !doc.StoppedByUser {
		t.Fatal("manual stop did not reach the UI doc")
	}
	r.mu.Lock()
	delete(r.workers, resumeKey)
	r.mu.Unlock()
	if err := r.dispatch(ctx, *w.str.Load()); err != nil {
		t.Fatal(err)
	}
	if r.IsRecording(resumeKey) {
		t.Fatal("same broadcast restarted immediately")
	}
	// A new registry process sees the persisted hold too.
	replacement := &Registry{kv: r.kv, store: r.store}
	if held, err := replacement.heldForBroadcast(ctx, *w.str.Load()); err != nil || !held {
		t.Fatal("hold was lost across restart")
	}
	if err := r.ResumeCurrent(ctx, resumeKey); err != nil {
		t.Fatal(err)
	}
	if held, err := r.heldForBroadcast(ctx, *w.str.Load()); err != nil || held {
		t.Fatal("resume failed to release the hold")
	}
}
func TestManualHoldSurvivesRestrictedButReleasesForOfflineOrNewBroadcast(t *testing.T) {
	for _, next := range []string{"offline", "new"} {
		t.Run(next, func(t *testing.T) {
			r, w, _ := manualRegistry(t)
			ctx := context.Background()
			if err := r.StopCurrent(ctx, resumeKey); err != nil {
				t.Fatal(err)
			}
			str := *w.str.Load()
			for _, status := range []streamer.LiveStatus{streamer.StatusRestricted, streamer.StatusUnknown, streamer.StatusPaused} {
				str.Status = status
				if held, err := r.heldForBroadcast(ctx, str); err != nil || !held {
					t.Fatal("temporary state incorrectly restarted recording")
				}
			}
			if next == "offline" {
				str.Status = streamer.StatusOffline
			} else {
				str.Status = streamer.StatusLive
				str.LastLiveStart = time.Now().Add(time.Second).Unix()
			}
			if held, err := r.heldForBroadcast(ctx, str); err != nil || held {
				t.Fatal("next broadcast did not release hold")
			}
		})
	}
}
func TestResumeWaitsForCurrentWorkerAndPreviewOnlyNamesActiveDirectory(t *testing.T) {
	r, w, _ := manualRegistry(t)
	if r.ActiveRecordingDir(resumeKey) != w.OutDir() {
		t.Fatal("active directory not found")
	}
	if r.ActiveRecordingDir(streamer.StreamerKey{Platform: "soop", Username: "not_recording"}) != "" {
		t.Fatal("untracked directory exposed")
	}
	if err := r.ResumeCurrent(context.Background(), resumeKey); err == nil {
		t.Fatal("resume allowed two workers for the same streamer")
	}
}
