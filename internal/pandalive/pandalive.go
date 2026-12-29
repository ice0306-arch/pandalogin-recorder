// Package pandalive resolves a broadcast using the user's local PandaLive
// session. Credentials are sent only to a fixed first-party HTTPS endpoint.
package pandalive

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/tidwall/gjson"
	"github.com/vodlabs-io/recorder/internal/stream"
	"github.com/vodlabs-io/recorder/internal/streamer"
	"github.com/vodlabs-io/recorder/internal/useragent"
)

const apiOrigin = "https://api.pandalive.co.kr"

var safeID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,100}$`)
var safeCode = regexp.MustCompile(`^[A-Za-z0-9_-]{1,80}$`)

// Check uses the same member/bj and live/play requests as the site's player.
// It does not visit media URLs, change age flags, or suppress access denials.
func Check(ctx context.Context, transport http.RoundTripper, key streamer.StreamerKey, cookie string) (streamer.StreamerState, error) {
	state := streamer.StreamerState{StreamerRef: streamer.StreamerRef{StreamerKey: key}, Status: streamer.StatusUnknown}
	state.LiveMetadata.Platform = "pandalive"
	if key.Platform != "pandalive" || !safeID.MatchString(key.Username) {
		return state, errors.New("invalid PandaLive account identifier")
	}
	if strings.ContainsAny(cookie, "\r\n") {
		return state, errors.New("invalid PandaLive session header")
	}
	client := &http.Client{
		Transport: transport,
		Timeout:   15 * time.Second,
		// A redirect must never forward the account to another host.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	member, err := post(ctx, client, "/v1/member/bj", cookie, url.Values{
		"userId": {key.Username}, "info": {"media fanGrade"},
	})
	if err != nil {
		return state, err
	}
	if code := denialCode(member); code != "" {
		return denied(state, code), nil
	}
	if !gjson.GetBytes(member, "bjInfo.id").Exists() {
		return state, errors.New("PandaLive member response did not identify the broadcaster")
	}
	state.DisplayName = gjson.GetBytes(member, "bjInfo.nick").String()
	state.LiveMetadata.DisplayName = state.DisplayName
	state.LiveMetadata.PlatformUserID = gjson.GetBytes(member, "bjInfo.id").String()
	media := gjson.GetBytes(member, "media")
	if !media.Exists() || media.Type == gjson.Null {
		state.Status = streamer.StatusOffline
		return state, nil
	}
	state.LiveMetadata.Title = media.Get("title").String()
	state.LiveMetadata.Adult = media.Get("isAdult").Bool()
	play, err := post(ctx, client, "/v1/live/play", cookie, url.Values{
		"action": {"watch"}, "userId": {key.Username}, "password": {""}, "shareLinkType": {""},
	})
	if err != nil {
		return state, err
	}
	if code := denialCode(play); code != "" {
		return denied(state, code), nil
	}
	seen := map[string]bool{}
	for _, item := range gjson.GetBytes(play, "PlayList.hls").Array() {
		raw := item.Get("url").String()
		u, err := url.Parse(raw)
		if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || seen[raw] {
			continue
		}
		seen[raw] = true
		quality := item.Get("name").String()
		if quality == "" {
			quality = "source"
		}
		state.Streams = append(state.Streams, stream.Stream{URL: raw, QualityID: quality, Format: stream.FormatHLS})
	}
	if len(state.Streams) == 0 {
		// Missing playback data is a schema/transport problem, never permission
		// to mark an inaccessible broadcast live.
		return state, errors.New("PandaLive returned no playable HTTPS HLS stream")
	}
	state.Status = streamer.StatusLive
	state.StreamsTTL = 60
	// The signed media URLs authorize the CDN. Do not copy the account Cookie
	// into recorder headers or into shared streamer metadata.
	state.Headers = map[string]string{"Origin": "https://www.pandalive.co.kr", "Referer": "https://www.pandalive.co.kr/"}
	return state, nil
}

func post(ctx context.Context, client *http.Client, path, cookie string, values url.Values) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, apiOrigin+path, strings.NewReader(values.Encode()))
	if err != nil {
		return nil, errors.New("could not create PandaLive request")
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Origin", "https://www.pandalive.co.kr")
	req.Header.Set("Referer", "https://www.pandalive.co.kr/")
	req.Header.Set("User-Agent", useragent.Fallback)
	if cookie != "" {
		req.Header.Set("Cookie", cookie)
	}
	resp, err := client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, errors.New("PandaLive request failed; check the connection or proxy")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("PandaLive API returned HTTP %d", resp.StatusCode)
	}
	const maxBody = 2 << 20
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil || len(body) > maxBody || !json.Valid(body) {
		return nil, errors.New("invalid PandaLive API response")
	}
	return body, nil
}

func denialCode(body []byte) string {
	code := gjson.GetBytes(body, "errorData.code").String()
	if code == "" && gjson.GetBytes(body, "result").Exists() && !gjson.GetBytes(body, "result").Bool() {
		code = "requestDenied"
	}
	if code != "" && !safeCode.MatchString(code) {
		return "requestDenied"
	}
	return code
}

func denied(state streamer.StreamerState, code string) streamer.StreamerState {
	state.Status = streamer.StatusRestricted
	switch strings.ToLower(code) {
	case "needlogin", "loginrequired", "notlogin", "invalidsession", "sessionexpired":
		state.Status = streamer.StatusAuthRequired
	}
	state.LiveMetadata.Extra = map[string]string{"pandalive_reason": code}
	return state
}
