package cloud

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/nats-io/nkeys"
	"github.com/vodlabs-io/recorder/internal/streamer"
	"github.com/vodlabs-io/recorder/internal/vlconfig"
	"github.com/vodlabs-io/recorder/internal/vlstate"
)

func TestRequestedSubscriptionsRestoresSoopAlongsidePanda(t *testing.T) {
	panda := ref("pandalive", "mine")
	soop := ref("soop", "not_registered")
	got := requestedSubscriptions(streamer.StreamerRefs{panda}, streamer.StreamerRefs{soop, panda, panda})
	if len(got) != 2 || got[0] != soop || got[1] != panda {
		t.Fatalf("accepted unrelated or duplicate subscriptions: %v", got)
	}
	legacy := streamer.StreamerRef{URL: "https://play.sooplive.com/requested"}
	resolved := ref("soop", "requested")
	resolved.URL = legacy.URL
	got = requestedSubscriptions(streamer.StreamerRefs{legacy}, streamer.StreamerRefs{soop, resolved})
	if len(got) != 2 || got[0] != soop || got[1] != resolved {
		t.Fatalf("legacy URL resolution lost: %v", got)
	}
}

func TestCloudUpdatesCannotCreateUnregisteredBroadcasterRows(t *testing.T) {
	c, _ := diffClient(t, "[streamers]\npandalive = ['mine']\n")
	_, kv := newTestKV(t)
	c.kv, c.store = kv, vlstate.NewStore(kv)
	panda := ref("pandalive", "mine")
	soop := ref("soop", "not_registered")
	c.subscriptions.Store(streamer.StreamerRefs{panda})
	for _, status := range []streamer.LiveStatus{streamer.StatusLive, streamer.StatusOffline, streamer.StatusRestricted, streamer.StatusUnknown} {
		c.handleCloudStatusUpdate(context.Background(), streamer.StreamerState{StreamerRef: soop, Status: status})
	}
	if len(c.StatusReqPriCh)+len(c.statusReqCh)+len(c.StreamerCh) != 0 {
		t.Fatal("unregistered SOOP update entered a recording/status queue")
	}
	if _, err := vlstate.GetStreamerDoc(context.Background(), kv, soop.StreamerKey); err == nil {
		t.Fatal("unregistered SOOP row was created")
	}
	// A registered broadcaster must still receive its normal processing.
	c.handleCloudStatusUpdate(context.Background(), streamer.StreamerState{StreamerRef: panda, Status: streamer.StatusUnknown})
	if len(c.statusReqCh) != 1 {
		t.Fatal("registered broadcaster update was dropped")
	}
	// A removed broadcaster must not reappear while resubscription is pending.
	c.droppedIDs.Store(streamer.StreamerRefs{panda})
	c.handleCloudStatusUpdate(context.Background(), streamer.StreamerState{StreamerRef: panda, Status: streamer.StatusLive})
	if len(c.StatusReqPriCh) != 0 {
		t.Fatal("removed broadcaster was requeued")
	}
}

func TestInitialSnapshotIgnoresBroadcastersOutsideThisProfile(t *testing.T) {
	panda := ref("pandalive", "mine")
	soop := ref("soop", "not_registered")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(streamersResponse{Streamers: streamer.List{
			{StreamerRef: soop, Status: streamer.StatusOffline},
			{StreamerRef: panda, Status: streamer.StatusUnknown},
		}})
	}))
	defer srv.Close()
	prev := apiBaseURL
	apiBaseURL = srv.URL
	defer func() { apiBaseURL = prev }()
	c, _ := diffClient(t, "[streamers]\npandalive = ['mine']\n")
	_, kv := newTestKV(t)
	c.kv, c.store = kv, vlstate.NewStore(kv)
	c.httpClient = srv.Client()
	kp, _ := nkeys.CreateUser()
	seed, _ := kp.Seed()
	c.nkeySeed = string(seed)
	c.subscriptions.Store(streamer.StreamerRefs{panda})
	if err := c.InitStatus(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(c.StreamerCh) != 0 || len(c.statusReqCh) != 1 {
		t.Fatal("initial snapshot included an unregistered broadcaster")
	}
	if _, err := vlstate.GetStreamerDoc(context.Background(), kv, soop.StreamerKey); err == nil {
		t.Fatal("initial snapshot created an unregistered SOOP row")
	}
}

func TestRecoveredSOOPIsSavedAndReceivesStatus(t *testing.T) {
	c, path := diffClient(t, "[streamers]\npandalive=['mine']\n")
	_, kv := newTestKV(t)
	c.kv, c.store = kv, vlstate.NewStore(kv)
	panda, soop, other := ref("pandalive", "mine"), ref("soop", "original"), ref("twitch", "unrequested")
	got, err := c.recoverSOOPSubscriptions(streamer.StreamerRefs{panda}, streamer.StreamerRefs{soop, panda, other, soop})
	if err != nil || len(got) != 2 {
		t.Fatalf("recovery: %v %v", got, err)
	}
	c.subscriptions.Store(got)
	c.handleCloudStatusUpdate(context.Background(), streamer.StreamerState{StreamerRef: soop, Status: streamer.StatusUnknown})
	if len(c.statusReqCh) != 1 {
		t.Fatal("restored SOOP status was still hidden")
	}
	sf, err := vlconfig.NewStreamersFile(path)
	if err != nil || !sf.AllIDs().Contains(soop) || !sf.AllIDs().Contains(panda) || sf.AllIDs().Contains(other) {
		t.Fatalf("registrations not preserved: %v", err)
	}
	opts := sf.OptionsFor(soop)
	if !opts.Record || !opts.Monitor {
		t.Fatalf("restored SOOP cannot be managed normally: %+v", opts)
	}
	c.droppedIDs.Store(streamer.StreamerRefs{soop})
	got, err = c.recoverSOOPSubscriptions(streamer.StreamerRefs{panda}, streamer.StreamerRefs{soop, panda})
	if err != nil || len(got) != 1 || got[0] != panda {
		t.Fatal("a deliberately removed SOOP was restored")
	}
}
