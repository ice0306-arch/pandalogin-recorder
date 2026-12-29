package pandalive

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/vodlabs-io/recorder/internal/streamer"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

var testKey = streamer.StreamerKey{Platform: "pandalive", Username: "test_broadcaster"}

func transport(t *testing.T, member, play string) (http.RoundTripper, *int) {
	t.Helper()
	calls := 0
	return roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.Scheme != "https" || r.URL.Host != "api.pandalive.co.kr" {
			t.Fatalf("credential request outside PandaLive: %s", r.URL.Host)
		}
		if r.Header.Get("Cookie") != "sessKey=test-session" {
			t.Fatal("stored login did not reach the platform")
		}
		if r.Method != "POST" {
			t.Fatal("expected form POST")
		}
		if err := r.ParseForm(); err != nil {
			t.Fatal(err)
		}
		if r.Form.Get("userId") != testKey.Username {
			t.Fatal("wrong broadcaster")
		}
		body := member
		if r.URL.Path == "/v1/live/play" {
			if r.Form.Get("action") != "watch" || r.Form.Get("password") != "" {
				t.Fatal("unexpected playback request")
			}
			body = play
		} else if r.URL.Path != "/v1/member/bj" {
			t.Fatal("unexpected API endpoint")
		}
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
	}), &calls
}

const memberLive = `{"result":true,"bjInfo":{"id":"test_broadcaster","nick":"Test"},"media":{"title":"Test broadcast","isAdult":true}}`

func TestAuthenticatedPlaybackAndCookieIsolation(t *testing.T) {
	tr, calls := transport(t, memberLive, `{"result":true,"PlayList":{"hls":[{"url":"https://cdn.example.test/live.m3u8?token=fixture"}]}}`)
	s, err := Check(context.Background(), tr, testKey, "sessKey=test-session")
	if err != nil {
		t.Fatal(err)
	}
	if *calls != 2 || !s.Recordable() || len(s.Streams) != 1 || s.StreamsTTL != 60 {
		t.Fatalf("unexpected playback state: %s", s.Status)
	}
	if s.Headers["Cookie"] != "" {
		t.Fatal("account cookie must not be sent to the media CDN")
	}
	if !s.LiveMetadata.Adult || s.DisplayName != "Test" {
		t.Fatal("missing broadcast metadata")
	}
}

func TestAccessDenialsRemainDenied(t *testing.T) {
	for _, tc := range []struct {
		code string
		want streamer.LiveStatus
	}{
		{"needAdult", streamer.StatusRestricted},
		{"needPassword", streamer.StatusRestricted},
		{"paidRoom", streamer.StatusRestricted},
		{"needLogin", streamer.StatusAuthRequired},
	} {
		t.Run(tc.code, func(t *testing.T) {
			tr, _ := transport(t, memberLive, `{"result":false,"errorData":{"code":"`+tc.code+`"}}`)
			s, err := Check(context.Background(), tr, testKey, "sessKey=test-session")
			if err != nil {
				t.Fatal(err)
			}
			if s.Status != tc.want || s.Recordable() || s.LiveMetadata.Extra["pandalive_reason"] != tc.code {
				t.Fatal("access denial was not preserved")
			}
		})
	}
}

func TestOfflineDoesNotRequestPlayback(t *testing.T) {
	tr, calls := transport(t, `{"result":true,"bjInfo":{"id":"test_broadcaster","nick":"Test"}}`, "")
	s, err := Check(context.Background(), tr, testKey, "sessKey=test-session")
	if err != nil || s.Status != streamer.StatusOffline || *calls != 1 {
		t.Fatalf("offline lookup: %s, %v", s.Status, err)
	}
}

func TestMalformedPlaybackIsNotReportedLive(t *testing.T) {
	for _, body := range []string{`not json`, `{"result":true}`, `{"result":true,"PlayList":{"hls":[{"url":"file:///private/test"}]}}`} {
		tr, _ := transport(t, memberLive, body)
		s, err := Check(context.Background(), tr, testKey, "sessKey=test-session")
		if err == nil || s.Recordable() {
			t.Fatal("malformed playback must fail")
		}
	}
}

func TestRedirectNeverForwardsCredentials(t *testing.T) {
	calls := 0
	tr := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		return &http.Response{StatusCode: 302, Header: http.Header{"Location": {"https://unrelated.example/"}}, Body: io.NopCloser(strings.NewReader("")), Request: r}, nil
	})
	_, err := Check(context.Background(), tr, testKey, "sessKey=test-session")
	if err == nil || calls != 1 {
		t.Fatal("a credential request followed a redirect")
	}
}
