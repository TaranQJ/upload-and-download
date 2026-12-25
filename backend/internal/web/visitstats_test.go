package web

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gtsteffaniak/filebrowser/backend/internal/database/users"
	"github.com/gtsteffaniak/filebrowser/backend/pkg/settings"
)

func TestPublicHomeRedirectTarget(t *testing.T) {
	origHash := settings.Config.Frontend.PublicShareHash
	origBase := settings.Config.Http.BaseURL
	defer func() {
		settings.Config.Frontend.PublicShareHash = origHash
		settings.Config.Http.BaseURL = origBase
	}()
	settings.Config.Frontend.PublicShareHash = "abc123"
	settings.Config.Http.BaseURL = "/"

	anon := &Context{User: &users.User{FrontendUser: users.FrontendUser{Username: "anonymous"}}}
	admin := &Context{User: &users.User{FrontendUser: users.FrontendUser{Username: "admin"}}}

	req := httptest.NewRequest(http.MethodGet, "http://download.example.com/?from=tutorial", nil)
	target, ok := publicHomeRedirectTarget(req, anon)
	if !ok || target != "/public/share/abc123?from=tutorial" {
		t.Fatalf("target = %q, ok = %v", target, ok)
	}

	adminTarget, adminOK := publicHomeRedirectTarget(req, admin)
	if !adminOK || adminTarget != "/public/share/abc123?from=tutorial" {
		t.Fatalf("admin homepage redirect = %q, ok = %v", adminTarget, adminOK)
	}

	other := httptest.NewRequest(http.MethodGet, "http://download.example.com/public/share/abc123", nil)
	if _, ok := publicHomeRedirectTarget(other, anon); ok {
		t.Fatal("non-homepage path must not be redirected")
	}

	settings.Config.Frontend.PublicShareHash = ""
	if _, ok := publicHomeRedirectTarget(req, anon); ok {
		t.Fatal("empty public share hash must not redirect")
	}
}

func TestPublicHomeRedirectWithBaseURL(t *testing.T) {
	origHash := settings.Config.Frontend.PublicShareHash
	origBase := settings.Config.Http.BaseURL
	defer func() {
		settings.Config.Frontend.PublicShareHash = origHash
		settings.Config.Http.BaseURL = origBase
	}()
	settings.Config.Frontend.PublicShareHash = "abc123"
	settings.Config.Http.BaseURL = "/pan/"
	anon := &Context{User: &users.User{FrontendUser: users.FrontendUser{Username: "anonymous"}}}

	req := httptest.NewRequest(http.MethodGet, "http://download.example.com/pan/", nil)
	target, ok := publicHomeRedirectTarget(req, anon)
	if !ok || target != "/pan/public/share/abc123" {
		t.Fatalf("target = %q, ok = %v", target, ok)
	}
}

func TestVisitStatsPathClassification(t *testing.T) {
	if !isPublicDocumentPath("/", "") {
		t.Fatal("root must be a public document path")
	}
	if !isPublicDocumentPath("/public/share/abc123", "") {
		t.Fatal("public share root must be a public document path")
	}
	if isPublicDocumentPath("/login", "") || isPublicDocumentPath("/files/", "") || isPublicDocumentPath("/api/resources", "") {
		t.Fatal("admin/API paths must not be counted as public page visits")
	}
	if !isPublicDownloadPath("/public/api/resources/download", "") {
		t.Fatal("public download must be counted")
	}
	if !isPublicDownloadPath("/pan/public/api/resources/download", "/pan") {
		t.Fatal("public download with baseURL must be counted")
	}
	if isPublicDownloadPath("/api/resources/download", "") {
		t.Fatal("authenticated download must not be counted as public download")
	}
	if !isPublicDownloadPath("/public/api/raw", "") {
		t.Fatal("public raw download must be counted")
	}
	if isValidPublicSharePage("/public/share/does-not-exist", "") {
		t.Fatal("invalid share hash page must not be counted as a visit")
	}
	if !isValidPublicSharePage("/", "") {
		t.Fatal("homepage must remain a valid public page")
	}

	first := httptest.NewRequest(http.MethodGet, "http://x/", nil)
	first.Header.Set("Range", "bytes=0-1023")
	if isContinuationRange(first) {
		t.Fatal("initial range request must be recorded")
	}
	next := httptest.NewRequest(http.MethodGet, "http://x/", nil)
	next.Header.Set("Range", "bytes=1024-2047")
	if !isContinuationRange(next) {
		t.Fatal("continuation range request must be skipped")
	}
}

func TestDownloadDetailFromQuery(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "http://x/public/api/resources/download?file=/a.apk", nil)
	if got := downloadDetailFromQuery(req); got != "/a.apk" {
		t.Fatalf("detail = %q", got)
	}
	req = httptest.NewRequest(http.MethodGet, "http://x/public/api/resources/download?file=/a&file=/b&file=/c&file=/d", nil)
	if got := downloadDetailFromQuery(req); got != "/a, /b, /c 等 4 个文件" {
		t.Fatalf("multi detail = %q", got)
	}
	req = httptest.NewRequest(http.MethodGet, "http://x/public/api/resources/download?hash=abc", nil)
	if got := downloadDetailFromQuery(req); got != "/" {
		t.Fatalf("default detail = %q", got)
	}
}

func TestVisitStatusWriterCapturesStatus(t *testing.T) {
	rec := httptest.NewRecorder()
	sw := &visitStatusWriter{ResponseWriter: rec}
	if sw.Status() != http.StatusOK {
		t.Fatalf("default status = %d", sw.Status())
	}
	sw.WriteHeader(http.StatusFound)
	sw.Write([]byte("x"))
	if sw.Status() != http.StatusFound {
		t.Fatalf("captured status = %d, want 302", sw.Status())
	}
	if rec.Code != http.StatusFound {
		t.Fatalf("underlying status = %d, want 302", rec.Code)
	}
}

func TestVisitStatsFilterValidation(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "http://x/api/stats/visits?from=2026-12-01&to=2026-12-16&type=visit&ip=1.2.3.4", nil)
	filter, _, err := visitStatsFilterFromRequest(req)
	if err != nil {
		t.Fatalf("filter: %v", err)
	}
	if filter.FromDay != "2026-12-01" || filter.EventType != "visit" || filter.IP != "1.2.3.4" {
		t.Fatalf("filter = %+v", filter)
	}

	req = httptest.NewRequest(http.MethodGet, "http://x/api/stats/visits?from=bad-date", nil)
	if _, _, err := visitStatsFilterFromRequest(req); err == nil {
		t.Fatal("expected invalid date error")
	}
	req = httptest.NewRequest(http.MethodGet, "http://x/api/stats/visits?type=delete", nil)
	if _, _, err := visitStatsFilterFromRequest(req); err == nil {
		t.Fatal("expected invalid type error")
	}

	req = httptest.NewRequest(http.MethodGet, "http://x/api/stats/visits?from=2026-12-16&to=2026-12-01", nil)
	filter, _, err = visitStatsFilterFromRequest(req)
	if err != nil || filter.FromDay != "2026-12-01" || filter.ToDay != "2026-12-16" {
		t.Fatalf("range swap failed: %+v %v", filter, err)
	}
}
