package cloud

import (
	"context"

	"github.com/vodlabs-io/recorder/internal/streamer"
)

// requestedSubscriptions rejects unrelated entries in a server response before
// they can become this profile's subscriptions or visible streamer documents.
// A legacy URL may be resolved to a key, but must carry the URL we asked about.
func requestedSubscriptions(requested, returned streamer.StreamerRefs) streamer.StreamerRefs {
	var accepted streamer.StreamerRefs
	for _, got := range returned {
		if !got.StreamerKey.Valid() {
			continue
		}
		wanted := requested.Contains(got)
		if !wanted && got.URL != "" {
			for _, req := range requested {
				if req.URL != "" && req.URL == got.URL {
					wanted = true
					break
				}
			}
		}
		if wanted && !accepted.Contains(got) {
			accepted = append(accepted, got)
		}
	}
	return accepted
}

// handleCloudStatusUpdate is the boundary for server-pushed state. The local
// registration list is authoritative even if another running recorder shares
// this machine's cloud identity, or an old notification arrives after removal.
func (c *Client) handleCloudStatusUpdate(ctx context.Context, state streamer.StreamerState) {
	if !c.acceptsCloudStatus(state.StreamerRef) {
		return
	}
	c.handleStatusUpdate(ctx, state)
}

func (c *Client) acceptsCloudStatus(id streamer.StreamerRef) bool {
	// A recording that was already active still needs its end-of-stream
	// updates while removal or a replacement subscription is pending.
	return c.recording(id.StreamerKey) || (c.IsSubscribed(id) && !c.isDropped(id))
}
