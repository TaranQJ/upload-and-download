package visitorstats

import (
	_ "embed"
	"fmt"
	"net"
	"net/netip"
	"os"
	"strings"
	"sync"

	"github.com/lionsoul2014/ip2region/binding/golang/xdb"
)

// ip2region v4 xdb is Apache-2.0 licensed (https://github.com/lionsoul2014/ip2region).
// It is embedded so location lookup works offline without an external API.
//
//go:embed ip2region_v4.xdb
var embeddedGeoDB []byte

// GeoResolver maps client IPs to a human readable location using the offline ip2region database.
type GeoResolver struct {
	mu       sync.Mutex
	searcher *xdb.Searcher
}

// NewGeoResolver loads the ip2region v4 database from dbPath, or uses the embedded database when dbPath is empty.
func NewGeoResolver(dbPath string) (*GeoResolver, error) {
	var data []byte
	if dbPath != "" {
		b, err := os.ReadFile(dbPath)
		if err != nil {
			return nil, fmt.Errorf("read geoip database %q: %w", dbPath, err)
		}
		data = b
	} else {
		data = embeddedGeoDB
	}
	searcher, err := xdb.NewWithBuffer(xdb.IPv4, data)
	if err != nil {
		return nil, fmt.Errorf("open geoip database: %w", err)
	}
	return &GeoResolver{searcher: searcher}, nil
}

// Lookup returns a display location for ip. Private/loopback addresses are labelled in Chinese.
func (g *GeoResolver) Lookup(ip string) string {
	addr, ok := parseClientIP(ip)
	if !ok {
		return ""
	}
	if addr.IsLoopback() {
		return "本机"
	}
	if addr.IsPrivate() || addr.IsLinkLocalUnicast() || addr.IsUnspecified() {
		return "内网"
	}
	if !addr.Is4() {
		// The embedded database covers IPv4 only.
		return ""
	}
	if g == nil || g.searcher == nil {
		return ""
	}
	g.mu.Lock()
	region, err := g.searcher.Search(addr.AsSlice())
	g.mu.Unlock()
	if err != nil || region == "" {
		return ""
	}
	return FormatRegion(region)
}

func parseClientIP(ip string) (netip.Addr, bool) {
	ip = strings.TrimSpace(ip)
	if ip == "" {
		return netip.Addr{}, false
	}
	if host, _, err := net.SplitHostPort(ip); err == nil {
		ip = host
	}
	ip = strings.Trim(ip, "[]")
	if idx := strings.IndexByte(ip, '%'); idx >= 0 {
		ip = ip[:idx]
	}
	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return netip.Addr{}, false
	}
	return addr.Unmap(), true
}

// FormatRegion converts an ip2region result such as "中国|0|江苏省|南京市|电信" into "中国 江苏省 南京市 电信".
func FormatRegion(region string) string {
	parts := strings.Split(region, "|")
	out := make([]string, 0, len(parts))
	seen := make(map[string]bool, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" || p == "0" || seen[p] {
			continue
		}
		// The v4 database appends an ISO country code (e.g. "CN") — omit it for display.
		if len(p) == 2 && p[0] >= 'A' && p[0] <= 'Z' && p[1] >= 'A' && p[1] <= 'Z' {
			continue
		}
		seen[p] = true
		out = append(out, p)
	}
	return strings.Join(out, " ")
}
