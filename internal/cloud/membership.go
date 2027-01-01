package cloud

import (
	"context"
	"fmt"
	tomlv2 "github.com/pelletier/go-toml/v2"

	"github.com/vodlabs-io/recorder/internal/streamer"
)

// requestedSubscriptions also restores SOOP subscriptions belonging to the
// existing cloud identity, which this personal app now manages alongside PandaLive.
// A legacy URL may be resolved to a key, but must carry the URL we asked about.
func requestedSubscriptions(requested, returned streamer.StreamerRefs) streamer.StreamerRefs {
	var accepted streamer.StreamerRefs
	for _, got := range returned {
		if !got.StreamerKey.Valid() {
			continue
		}
		wanted := requested.Contains(got) || got.Platform == "soop"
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

// recoverSOOPSubscriptions persists returned SOOP registrations before their
// view documents are created. A locally removed entry stays removed.
func (c *Client) recoverSOOPSubscriptions(requested, returned streamer.StreamerRefs) (streamer.StreamerRefs, error) {
	accepted := requestedSubscriptions(requested, returned)
	kept := make(streamer.StreamerRefs, 0, len(accepted))
	var names []string
	for _, id := range accepted {
		if c.isDropped(id) {
			continue
		}
		kept = append(kept, id)
		if id.Platform == "soop" && !requested.Contains(id) {
			names = append(names, id.Username)
		}
	}
	if len(names) > 0 {
		data, err := tomlv2.Marshal(map[string]any{"streamers": map[string]any{"soop": names}})
		if err != nil {
			return nil, err
		}
		if _, err := c.streamersFile.ImportSOOPBackup(string(data)); err != nil {
			return nil, fmt.Errorf("restore SOOP registrations: %w", err)
		}
	}
	return kept, nil
}
