package visitorstats

import (
	"net"
	"net/url"
	"strings"
	"unicode/utf8"
)

const (
	// SourceDirect is used when a visitor has no query source and no external referrer.
	SourceDirect = "直接访问"
	// SourceInternal is used when the referrer points back at this site.
	SourceInternal = "站内访问"
)

var sourceQueryKeys = []string{"from", "utm_source", "ref", "src"}

// CleanText trims control characters/whitespace and caps the value to maxRunes runes.
func CleanText(s string, maxRunes int) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r < 0x20 || r == 0x7f {
			if r == '\t' || r == '\n' || r == '\r' {
				b.WriteByte(' ')
			}
			continue
		}
		b.WriteRune(r)
	}
	out := strings.Join(strings.Fields(b.String()), " ")
	if maxRunes > 0 && utf8.RuneCountInString(out) > maxRunes {
		runes := []rune(out)
		out = string(runes[:maxRunes])
	}
	return out
}

func normalizeHost(host string) string {
	host = strings.TrimSpace(strings.ToLower(host))
	if host == "" {
		return ""
	}
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	host = strings.Trim(host, "[]")
	host = strings.TrimSuffix(host, ".")
	return host
}

// SourceLabel normalizes an explicit source value (e.g. ?from=example.com or a full URL) to a short label.
func SourceLabel(raw string) string {
	raw = CleanText(raw, 200)
	if raw == "" {
		return ""
	}
	if strings.Contains(raw, "://") {
		if u, err := url.Parse(raw); err == nil && u.Hostname() != "" {
			return CleanText(strings.ToLower(u.Hostname()), 80)
		}
	}
	return CleanText(raw, 80)
}

// ResolveSource determines the traffic source for a request.
// Explicit query parameters (?from=, ?utm_source=, ?ref=, ?src=) take priority,
// then the Referer host; same-site referrers are labelled 站内访问, empty ones 直接访问.
func ResolveSource(query url.Values, refererHeader, requestHost string) (source string, referrer string) {
	referrer = CleanText(refererHeader, 500)

	for _, key := range sourceQueryKeys {
		if v := query.Get(key); strings.TrimSpace(v) != "" {
			if label := SourceLabel(v); label != "" {
				return label, referrer
			}
		}
	}

	if referrer == "" {
		return SourceDirect, ""
	}
	u, err := url.Parse(referrer)
	if err != nil || u.Hostname() == "" {
		return SourceDirect, referrer
	}
	host := normalizeHost(u.Hostname())
	if host == "" {
		return SourceDirect, referrer
	}
	if reqHost := normalizeHost(requestHost); reqHost != "" && host == reqHost {
		return SourceInternal, referrer
	}
	return host, referrer
}

var botUAMarkers = []string{
	"bot", "spider", "crawler", "slurp", "bingpreview",
	"facebookexternalhit", "yandex", "bytespider", "petalbot",
	"semrush", "ahrefs", "mj12bot", "dotbot", "python-requests",
	"go-http-client",
}

// IsBotUA reports whether the user agent looks like a search engine bot or automated client.
// Automated traffic is excluded from visitor statistics so daily counts reflect real visitors.
func IsBotUA(userAgent string) bool {
	ua := strings.ToLower(strings.TrimSpace(userAgent))
	if ua == "" {
		return false
	}
	for _, marker := range botUAMarkers {
		if strings.Contains(ua, marker) {
			return true
		}
	}
	return false
}
