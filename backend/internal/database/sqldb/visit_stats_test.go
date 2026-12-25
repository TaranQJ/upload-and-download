package sqldb

import (
	"path/filepath"
	"testing"

	"github.com/gtsteffaniak/filebrowser/backend/internal/database/visitstats"
)

func TestVisitStatsStoreQueries(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "visitstats.db")
	store, _, err := NewSQLStore(dbPath)
	if err != nil {
		t.Fatalf("NewSQLStore: %v", err)
	}
	defer store.Close()

	records := []visitstats.Record{
		{CreatedAt: 100, Day: "2026-12-14", EventType: visitstats.EventVisit, IP: "1.1.1.1", Location: "中国 江苏省 南京市", Source: "tutorial.example.com", Referrer: "https://tutorial.example.com/", Path: "/public/share/abc"},
		{CreatedAt: 101, Day: "2026-12-14", EventType: visitstats.EventVisit, IP: "1.1.1.1", Location: "中国 江苏省 南京市", Source: "tutorial.example.com", Referrer: "https://tutorial.example.com/", Path: "/public/share/abc"},
		{CreatedAt: 102, Day: "2026-12-14", EventType: visitstats.EventDownload, IP: "1.1.1.2", Location: "中国 广东省 深圳市", Source: "tutorial.example.com", Detail: "/软件下载/a.apk"},
		{CreatedAt: 200, Day: "2026-12-15", EventType: visitstats.EventVisit, IP: "2.2.2.2", Location: "中国 北京市", Source: "直接访问", Path: "/"},
		{CreatedAt: 201, Day: "2026-12-15", EventType: visitstats.EventDownload, IP: "2.2.2.2", Location: "中国 北京市", Source: "直接访问", Detail: "/软件下载/a.apk"},
	}
	if err := store.BulkInsertVisitStats(records); err != nil {
		t.Fatalf("BulkInsertVisitStats: %v", err)
	}

	daily, err := store.VisitStatsDaily("2026-12-14", "2026-12-15")
	if err != nil {
		t.Fatalf("VisitStatsDaily: %v", err)
	}
	if len(daily) != 2 {
		t.Fatalf("daily rows = %d, want 2", len(daily))
	}
	if daily[0].Day != "2026-12-14" || daily[0].PV != 2 || daily[0].UV != 1 || daily[0].Downloads != 1 {
		t.Fatalf("day1 = %+v", daily[0])
	}
	if daily[1].Day != "2026-12-15" || daily[1].PV != 1 || daily[1].UV != 1 || daily[1].Downloads != 1 {
		t.Fatalf("day2 = %+v", daily[1])
	}

	totals, err := store.VisitStatsTotals()
	if err != nil {
		t.Fatalf("VisitStatsTotals: %v", err)
	}
	if totals.PV != 3 || totals.UV != 2 || totals.Downloads != 2 {
		t.Fatalf("totals = %+v", totals)
	}

	sources, err := store.VisitStatsSourceCounts("2026-12-14", "2026-12-15", 10)
	if err != nil {
		t.Fatalf("VisitStatsSourceCounts: %v", err)
	}
	if len(sources) == 0 || sources[0].Source != "tutorial.example.com" || sources[0].PV != 2 || sources[0].UV != 1 {
		t.Fatalf("sources = %+v", sources)
	}

	downloads, err := store.VisitStatsDownloadCounts("2026-12-14", "2026-12-15", 10)
	if err != nil {
		t.Fatalf("VisitStatsDownloadCounts: %v", err)
	}
	if len(downloads) != 1 || downloads[0].Detail != "/软件下载/a.apk" || downloads[0].Count != 2 {
		t.Fatalf("downloads = %+v", downloads)
	}

	locations, err := store.VisitStatsLocationCounts("2026-12-14", "2026-12-15", 10)
	if err != nil {
		t.Fatalf("VisitStatsLocationCounts: %v", err)
	}
	if len(locations) < 2 {
		t.Fatalf("locations = %+v", locations)
	}
	foundNanjing := false
	for _, loc := range locations {
		if loc.Location == "中国 江苏省 南京市" && loc.PV == 2 && loc.UV == 1 {
			foundNanjing = true
		}
	}
	if !foundNanjing {
		t.Fatalf("expected location 中国 江苏省 南京市 pv=2 uv=1 in %+v", locations)
	}

	filter := visitstats.QueryFilter{FromDay: "2026-12-14", ToDay: "2026-12-15", IP: "1.1.1", EventType: visitstats.EventVisit, Page: 1, Limit: 10}
	total, err := store.CountVisitStats(filter)
	if err != nil || total != 2 {
		t.Fatalf("CountVisitStats = %d, %v; want 2", total, err)
	}
	list, err := store.ListVisitStats(filter)
	if err != nil || len(list) != 2 {
		t.Fatalf("ListVisitStats len = %d, %v; want 2", len(list), err)
	}
	if list[0].ID <= list[1].ID {
		t.Fatalf("expected newest first, got ids %d, %d", list[0].ID, list[1].ID)
	}

	n, err := store.PurgeVisitStatsBefore("2026-12-15")
	if err != nil || n != 3 {
		t.Fatalf("PurgeVisitStatsBefore = %d, %v; want 3", n, err)
	}
	totals, _ = store.VisitStatsTotals()
	if totals.PV != 1 || totals.Downloads != 1 {
		t.Fatalf("totals after purge = %+v", totals)
	}
}
