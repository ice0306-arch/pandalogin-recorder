// Package logsafe strips playback credentials at log and report boundaries.
package logsafe

import (
	"log/slog"
	"net/url"
	"regexp"
	"strings"
)

const removed = "[removed]"

// Host never falls back to the original input, even for malformed or relative
// playlist references. Userinfo, paths and fragments can all carry grants.
func Host(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" {
		return removed
	}
	return u.Hostname()
}

const credentialName = `(?:[\w-]*(?:token|signature|password|secret|api[_-]?key)|(?:[\w-]*[_-])?(?:sig|sign|sesskey|authorization|cookies?|authTicket|jwt|query|seed))`

var (
	// Also cover custom stream schemes, protocol-relative URLs and JSON escapes.
	address       = regexp.MustCompile(`(?i)(?:[a-z][a-z0-9+.-]*:)?(?:\\?/){2}[^\s"<>]+`)
	query         = regexp.MustCompile(`\?[^\s"<>]+`)
	credentialKey = regexp.MustCompile(`(?i)\b` + credentialName + `$`)
	credential    = regexp.MustCompile(`(?i)\b` + credentialName + `["']?[ \t]*[:=][^\r\n]*|\bbearer[ \t]+\S+`)
	jwt           = regexp.MustCompile(`eyJ[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]*`)
)

// Text handles embedded URLs in network errors, messages and old log tails.
// Drop the rest of a credential-bearing line: headers can contain spaces.
func Text(s string) string {
	if strings.Contains(s, "/") {
		s = address.ReplaceAllString(s, removed)
	}
	if strings.Contains(s, "?") {
		s = query.ReplaceAllString(s, removed)
	}
	if strings.Contains(s, "eyJ") {
		s = jwt.ReplaceAllString(s, removed)
	}
	if strings.ContainsAny(s, ":= \t") {
		s = credential.ReplaceAllString(s, removed)
	}
	return s
}

// ReplaceAttr runs on messages, resolved LogValuers, nested fields and With
// attributes before the text handler quotes or escapes them.
func ReplaceAttr(_ []string, a slog.Attr) slog.Attr {
	key := strings.ToLower(a.Key)
	switch {
	case key == "url", key == "uri", strings.HasSuffix(key, "_url"), strings.HasSuffix(key, "_uri"):
		return slog.String(key[:len(key)-3]+"host", Host(a.Value.String()))
	case credentialKey.MatchString(key):
		return slog.String(a.Key, removed)
	}
	switch a.Value.Kind() {
	case slog.KindString, slog.KindAny:
		a.Value = slog.StringValue(Text(a.Value.String()))
	}
	return a
}
