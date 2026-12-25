package visitorstats

import (
	"net/url"
	"strings"
	"testing"
)

func TestResolveSource(t *testing.T) {
	tests := []struct {
		name       string
		query      string
		referer    string
		host       string
		wantSource string
	}{
		{
			name:       "no referrer is direct",
			host:       "download.example.com",
			wantSource: SourceDirect,
		},
		{
			name:       "external referrer uses host",
			referer:    "https://Tutorial.Example.com/guide/1?x=1",
			host:       "download.example.com",
			wantSource: "tutorial.example.com",
		},
		{
			name:       "same host referrer is internal",
			referer:    "https://download.example.com/public/share/abc",
			host:       "download.example.com:8080",
			wantSource: SourceInternal,
		},
		{
			name:       "from query wins over referer",
			query:      "from=教程网站",
			referer:    "https://tutorial.example.com/guide",
			host:       "download.example.com",
			wantSource: "教程网站",
		},
		{
			name:       "utm_source is supported",
			query:      "utm_source=tutorial-site",
			host:       "download.example.com",
			wantSource: "tutorial-site",
		},
		{
			name:       "url as from value is reduced to host",
			query:      "from=" + url.QueryEscape("https://www.tutorial.example.com/a/b"),
			host:       "download.example.com",
			wantSource: "www.tutorial.example.com",
		},
		{
			name:       "invalid referer falls back to direct",
			referer:    "not a url",
			host:       "download.example.com",
			wantSource: SourceDirect,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			q := url.Values{}
			if tc.query != "" {
				parsed, err := url.ParseQuery(tc.query)
				if err != nil {
					t.Fatalf("parse query: %v", err)
				}
				q = parsed
			}
			source, _ := ResolveSource(q, tc.referer, tc.host)
			if source != tc.wantSource {
				t.Fatalf("ResolveSource() = %q, want %q", source, tc.wantSource)
			}
		})
	}
}

func TestResolveSourceKeepsReferrer(t *testing.T) {
	_, referrer := ResolveSource(url.Values{}, "https://tutorial.example.com/a?b=1", "download.example.com")
	if referrer != "https://tutorial.example.com/a?b=1" {
		t.Fatalf("referrer = %q", referrer)
	}
}

func TestCleanText(t *testing.T) {
	if got := CleanText("  hello\n\tworld  ", 50); got != "hello world" {
		t.Fatalf("CleanText = %q", got)
	}
	long := strings.Repeat("a", 30)
	if got := CleanText(long, 10); len([]rune(got)) != 10 {
		t.Fatalf("CleanText length = %d", len([]rune(got)))
	}
}

func TestIsBotUA(t *testing.T) {
	if !IsBotUA("Mozilla/5.0 (compatible; Baiduspider/2.0; +http://www.baidu.com/search/spider.html)") {
		t.Fatal("expected Baiduspider to be detected as bot")
	}
	if !IsBotUA("Googlebot/2.1") {
		t.Fatal("expected Googlebot to be detected as bot")
	}
	browser := "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"
	if IsBotUA(browser) {
		t.Fatal("browser UA must not be detected as bot")
	}
	if IsBotUA("curl/8.5.0") {
		t.Fatal("curl UA must not be detected as bot")
	}
}
