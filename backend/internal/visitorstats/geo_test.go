package visitorstats

import (
	"strings"
	"testing"
)

func TestGeoResolverEmbedded(t *testing.T) {
	resolver, err := NewGeoResolver("")
	if err != nil {
		t.Fatalf("NewGeoResolver(embedded): %v", err)
	}
	cases := []struct {
		ip   string
		want string
	}{
		{"127.0.0.1", "本机"},
		{"::1", "本机"},
		{"192.168.1.10", "内网"},
		{"10.0.0.5", "内网"},
		{"172.16.3.4", "内网"},
	}
	for _, tc := range cases {
		if got := resolver.Lookup(tc.ip); got != tc.want {
			t.Fatalf("Lookup(%q) = %q, want %q", tc.ip, got, tc.want)
		}
	}

	location := resolver.Lookup("114.114.114.114")
	if location == "" {
		t.Fatal("expected a location for 114.114.114.114")
	}
	if strings.Contains(location, "|") || strings.Contains(location, " 0") {
		t.Fatalf("unexpected location format: %q", location)
	}
	t.Logf("114.114.114.114 => %q", location)

	if got := resolver.Lookup("not-an-ip"); got != "" {
		t.Fatalf("invalid ip lookup = %q, want empty", got)
	}
	if got := resolver.Lookup(""); got != "" {
		t.Fatalf("empty ip lookup = %q, want empty", got)
	}
}

func TestGeoResolverFromFileMissing(t *testing.T) {
	if _, err := NewGeoResolver("does-not-exist-ip2region.xdb"); err == nil {
		t.Fatal("expected error for missing geoip file")
	}
}

func TestFormatRegion(t *testing.T) {
	got := FormatRegion("中国|0|江苏省|南京市|电信")
	if got != "中国 江苏省 南京市 电信" {
		t.Fatalf("FormatRegion = %q", got)
	}
	if got := FormatRegion("0|0|0|0|0"); got != "" {
		t.Fatalf("FormatRegion empty = %q", got)
	}
}

func TestParseClientIP(t *testing.T) {
	if addr, ok := parseClientIP("::ffff:192.168.1.2"); !ok || !addr.Is4() {
		t.Fatalf("mapped ipv4 parse failed: %v %v", addr, ok)
	}
	if _, ok := parseClientIP("[::1]:8080"); !ok {
		t.Fatal("expected bracketed ipv6 with port to parse")
	}
}
