package visitorstats

import (
	"sync"
	"testing"
	"time"

	"github.com/gtsteffaniak/filebrowser/backend/internal/database/visitstats"
)

type fakeStore struct {
	mu      sync.Mutex
	records []visitstats.Record
	purged  []string
}

func (f *fakeStore) BulkInsertVisitStats(records []visitstats.Record) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.records = append(f.records, records...)
	return nil
}

func (f *fakeStore) PurgeVisitStatsBefore(cutoffDay string) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.purged = append(f.purged, cutoffDay)
	return 0, nil
}

func (f *fakeStore) snapshot() []visitstats.Record {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]visitstats.Record(nil), f.records...)
}

func TestRecorderFlushEnrichesLocation(t *testing.T) {
	store := &fakeStore{}
	Initialize(store, Config{FlushIntervalSeconds: 1, MaxBufferSize: 100, RetentionDays: 30})
	defer Stop()

	if !Enabled() {
		t.Fatal("expected recorder to be enabled")
	}
	Record(visitstats.Record{
		EventType: visitstats.EventVisit,
		IP:        "114.114.114.114",
		Source:    "tutorial.example.com",
		Path:      "/public/share/abc",
	})
	Record(visitstats.Record{
		EventType: visitstats.EventDownload,
		IP:        "192.168.1.5",
		Detail:    "/软件下载/demo.apk",
	})
	Stop()

	records := store.snapshot()
	if len(records) != 2 {
		t.Fatalf("flushed %d records, want 2", len(records))
	}
	for _, rec := range records {
		if rec.CreatedAt == 0 || rec.Day == "" {
			t.Fatalf("record missing timestamp/day: %+v", rec)
		}
		if rec.Location == "" {
			t.Fatalf("record location not resolved: %+v", rec)
		}
	}
	if records[1].Location != "内网" {
		t.Fatalf("private ip location = %q, want 内网", records[1].Location)
	}
}

func TestRecorderSkipsInvalidEventType(t *testing.T) {
	store := &fakeStore{}
	Initialize(store, Config{FlushIntervalSeconds: 1, MaxBufferSize: 100})
	Record(visitstats.Record{EventType: "bogus", IP: "127.0.0.1"})
	Stop()
	if len(store.snapshot()) != 0 {
		t.Fatal("invalid event type must not be recorded")
	}
}

func TestRecorderDisabled(t *testing.T) {
	store := &fakeStore{}
	Initialize(store, Config{Disabled: true})
	defer Stop()
	if Enabled() {
		t.Fatal("expected recorder to be disabled")
	}
	Record(visitstats.Record{EventType: visitstats.EventVisit, IP: "127.0.0.1"})
	Stop()
	if len(store.snapshot()) != 0 {
		t.Fatal("disabled recorder must not record")
	}
}

func TestRecorderPurgeUsesRetentionCutoff(t *testing.T) {
	store := &fakeStore{}
	r := &Recorder{store: store, retentionDays: 30}
	if _, err := r.purgeExpired(); err != nil {
		t.Fatalf("purgeExpired: %v", err)
	}
	wantCutoff := time.Now().Local().AddDate(0, 0, -30).Format(visitstats.TimeLayout)
	if len(store.purged) != 1 || store.purged[0] != wantCutoff {
		t.Fatalf("purged = %v, want [%s]", store.purged, wantCutoff)
	}
	r.retentionDays = 0
	before := len(store.purged)
	if _, err := r.purgeExpired(); err != nil {
		t.Fatalf("purgeExpired zero: %v", err)
	}
	if len(store.purged) != before {
		t.Fatal("retention 0 must not purge")
	}
}
