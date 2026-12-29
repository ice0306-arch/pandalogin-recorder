package cloud

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/nats-io/nkeys"
	"github.com/vodlabs-io/recorder/internal/streamer"
	"github.com/vodlabs-io/recorder/internal/vlstate"
)

func TestRequestedSubscriptionsExcludesUnregisteredSoop(t *testing.T) {
	panda := ref("pandalive", "mine")
	soop := ref("soop", "not_registered")
	got := requestedSubscriptions(streamer.StreamerRefs{panda}, streamer.StreamerRefs{soop, panda, panda})
	if len(got) != 1 || got[0] != panda {
		t.Fatalf("accepted unrelated or duplicate subscriptions: %v", got)
	}
	legacy := streamer.StreamerRef{URL: "https://play.sooplive.com/requested"}
	resolved := ref("soop", "requested")
	resolved.URL = legacy.URL
	got = requestedSubscriptions(streamer.StreamerRefs{legacy}, streamer.StreamerRefs{soop, resolved})
	if len(got) != 1 || got[0] != resolved {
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
