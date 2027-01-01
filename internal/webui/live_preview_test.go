package webui

import (
	"context"
	"github.com/vodlabs-io/recorder/internal/streamer"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

type liveFixture struct{ calls int }

func (f *liveFixture) OpenVODFile(context.Context, string, string) (*os.File, error) {
	return nil, ErrNotFound
}
func (f *liveFixture) ActiveRecordingPreview(_ context.Context, key streamer.StreamerKey) ([]byte, error) {
	f.calls++
	if key.Platform != "soop" || key.Username != "fixture" {
		return nil, ErrNotFound
	}
	return []byte("synthetic-video-only-mp4"), nil
}
func TestLivePreviewUsesIdentityAndMediaGate(t *testing.T) {
	fixture := &liveFixture{}
	mux := http.NewServeMux()
	newMedia(fixture, nil).routes(mux, func(h http.HandlerFunc) http.HandlerFunc { return h })
	server := httptest.NewServer(localGate("/private", mux))
	defer server.Close()
	for _, path := range []string{"/api/recording/preview.mp4?platform=soop&username=fixture", "/private/api/recording/preview.mp4?platform=soop&username=fixture"} {
		resp, err := http.Get(server.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		data, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if strings.HasPrefix(path, "/private") {
			if resp.StatusCode != 200 || string(data) != "synthetic-video-only-mp4" || resp.Header.Get("Cache-Control") != "private, no-store" {
				t.Fatal("preview response incorrect")
			}
		} else if resp.StatusCode != 404 {
			t.Fatal("media gate bypassed")
		}
	}
	if fixture.calls != 1 {
		t.Fatal("unauthenticated request reached recording preview")
	}
}
