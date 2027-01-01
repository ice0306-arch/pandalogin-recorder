package webui

import (
	"bytes"
	"context"
	"errors"
	"github.com/vodlabs-io/recorder/internal/streamer"
	"net/http"
	"time"
)

var ErrLivePreviewUnsupported = errors.New("live preview format unsupported")

type LivePreviewer interface {
	ActiveRecordingPreview(context.Context, streamer.StreamerKey) ([]byte, error)
}

func (m *media) handleLivePreview(w http.ResponseWriter, r *http.Request) {
	provider, ok := m.files.(LivePreviewer)
	if !ok {
		http.NotFound(w, r)
		return
	}
	key := streamer.StreamerKey{Platform: r.URL.Query().Get("platform"), Username: r.URL.Query().Get("username")}
	if !key.Valid() {
		writeStatus(w, http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 18*time.Second)
	defer cancel()
	data, err := provider.ActiveRecordingPreview(ctx, key)
	if err != nil {
		if errors.Is(err, ErrLivePreviewUnsupported) {
			writeStatus(w, http.StatusUnsupportedMediaType)
		} else if errors.Is(err, ErrNotFound) {
			http.NotFound(w, r)
		} else {
			w.Header().Set("Retry-After", "5")
			writeStatus(w, http.StatusServiceUnavailable)
		}
		return
	}
	w.Header().Set("Content-Type", "video/mp4")
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; sandbox")
	http.ServeContent(w, r, "recording-preview.mp4", time.Time{}, bytes.NewReader(data))
}
