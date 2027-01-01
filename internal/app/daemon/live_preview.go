package daemon

import (
	"context"
	"errors"
	"github.com/vodlabs-io/recorder/internal/ffmpeg"
	"github.com/vodlabs-io/recorder/internal/preview"
	"github.com/vodlabs-io/recorder/internal/streamer"
	"github.com/vodlabs-io/recorder/internal/webui"
)

func (a *App) ActiveRecordingPreview(ctx context.Context, key streamer.StreamerKey) ([]byte, error) {
	dir := a.sessionReg.ActiveRecordingDir(key)
	if dir == "" {
		return nil, webui.ErrNotFound
	}
	a.liveClipOnce.Do(func() { a.liveClip = preview.NewLiveClipper(ffmpeg.Path, a.log.With("component", "live-preview")) })
	data, err := a.liveClip.Clip(ctx, dir)
	if errors.Is(err, preview.ErrClipUnsupported) {
		return nil, webui.ErrLivePreviewUnsupported
	}
	return data, err
}
