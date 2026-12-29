package cloud

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/vodlabs-io/recorder/internal/platformauth"
	"github.com/vodlabs-io/recorder/internal/streamer"
)

type pandaDirectTransport func(*http.Request) (*http.Response, error)

func (f pandaDirectTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// The cloud's adapter must not be asked to spend a PandaLive login: it may
// return restricted without ever asking this daemon to attach its cookies.
func TestPandaLiveAuthenticatedCheckUsesFirstPartyAPI(t *testing.T) {
	c := newSweepTestClient(t, 0, &platformauth.Session{Platform: "pandalive", Cookies: []platformauth.Cookie{{Name: "sessKey", Value: "fixture", Domain: "pandalive.co.kr"}}})
	calls := 0
	c.httpClient = &http.Client{Transport: pandaDirectTransport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.Host != "api.pandalive.co.kr" || r.Header.Get("Cookie") != "sessKey=fixture" {
			t.Fatal("did not authenticate directly with PandaLive")
		}
		body := `{"result":true,"bjInfo":{"id":"test","nick":"Test"},"media":{}}`
		if r.URL.Path == "/v1/live/play" {
			body = `{"result":true,"PlayList":{"hls":[{"url":"https://cdn.example.test/live.m3u8"}]}}`
		}
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
	})}
	id := streamer.StreamerRef{StreamerKey: streamer.StreamerKey{Platform: "pandalive", Username: "test"}}
	for _, resign := range []bool{false, true} {
		s, err := c.fetchSingleStatus(context.Background(), id, true, resign)
		if err != nil || !s.Recordable() {
			t.Fatalf("direct check failed: %v", err)
		}
	}
	if calls != 4 {
		t.Fatalf("checks and re-signs made %d requests, want 4", calls)
	}
}
