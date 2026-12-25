package visitorstats

import (
	"sync"
	"time"

	"github.com/gtsteffaniak/filebrowser/backend/internal/database/visitstats"
	"github.com/gtsteffaniak/go-logger/logger"
)

// Store persists buffered visitor statistics rows.
type Store interface {
	BulkInsertVisitStats(records []visitstats.Record) error
	PurgeVisitStatsBefore(cutoffDay string) (int64, error)
}

// Config configures the visitor statistics recorder.
type Config struct {
	Disabled             bool
	RetentionDays        int
	FlushIntervalSeconds int
	MaxBufferSize        int
	GeoIPDbPath          string
}

// Recorder buffers visitor statistics records and flushes them to SQLite in batches.
// Location lookup runs on the background flush goroutine so requests are never delayed.
type Recorder struct {
	store Store
	geo   *GeoResolver

	mu     sync.Mutex
	buffer []visitstats.Record

	flushCh chan struct{}
	stopCh  chan struct{}
	doneCh  chan struct{}

	maxBuffer     int
	flushInterval time.Duration
	retentionDays int
	enabled       bool
	stopped       bool
}

var (
	globalRecorder *Recorder
	globalMu       sync.RWMutex
)

// Initialize starts the global visitor statistics recorder.
func Initialize(store Store, cfg Config) {
	globalMu.Lock()
	defer globalMu.Unlock()

	if globalRecorder != nil {
		globalRecorder.Stop()
	}
	if store == nil {
		return
	}

	maxBuffer := cfg.MaxBufferSize
	if maxBuffer <= 0 {
		maxBuffer = 5000
	}
	flushSeconds := cfg.FlushIntervalSeconds
	if flushSeconds <= 0 {
		flushSeconds = 5
	}
	retentionDays := cfg.RetentionDays
	if retentionDays < 0 {
		retentionDays = 0
	}

	var geo *GeoResolver
	if !cfg.Disabled {
		resolver, err := NewGeoResolver(cfg.GeoIPDbPath)
		if err != nil {
			logger.Warningf("visitor stats: geoip database unavailable, locations will be empty: %v", err)
		} else {
			geo = resolver
		}
	}

	r := &Recorder{
		store:         store,
		geo:           geo,
		buffer:        make([]visitstats.Record, 0, 256),
		flushCh:       make(chan struct{}, 1),
		stopCh:        make(chan struct{}),
		doneCh:        make(chan struct{}),
		maxBuffer:     maxBuffer,
		flushInterval: time.Duration(flushSeconds) * time.Second,
		retentionDays: retentionDays,
		enabled:       !cfg.Disabled,
	}
	globalRecorder = r
	go r.loop()

	if !r.enabled {
		return
	}
	logger.Infof("visitor statistics enabled (retention: %d days)", retentionDays)
	if n, err := r.purgeExpired(); err != nil {
		logger.Warningf("visitor stats retention purge on startup failed: %v", err)
	} else if n > 0 {
		logger.Infof("visitor stats retention purge removed %d rows on startup", n)
	}
}

// Record appends a visitor statistics record to the buffer (non-blocking).
func Record(record visitstats.Record) {
	globalMu.RLock()
	r := globalRecorder
	globalMu.RUnlock()
	if r == nil || !r.enabled {
		return
	}
	if !visitstats.ValidEventType(record.EventType) {
		return
	}
	if record.CreatedAt == 0 {
		record.CreatedAt = time.Now().Unix()
	}
	if record.Day == "" {
		record.Day = time.Unix(record.CreatedAt, 0).Local().Format(visitstats.TimeLayout)
	}

	r.mu.Lock()
	if r.stopped {
		r.mu.Unlock()
		return
	}
	r.buffer = append(r.buffer, record)
	shouldFlush := len(r.buffer) >= r.maxBuffer
	r.mu.Unlock()

	if shouldFlush {
		r.signalFlush()
	}
}

// Enabled reports whether the global recorder is active.
func Enabled() bool {
	globalMu.RLock()
	r := globalRecorder
	globalMu.RUnlock()
	return r != nil && r.enabled
}

// Stop flushes pending records and stops the background loop.
func Stop() {
	globalMu.Lock()
	r := globalRecorder
	globalRecorder = nil
	globalMu.Unlock()
	if r != nil {
		r.Stop()
	}
}

// Stop flushes and shuts down this recorder instance.
func (r *Recorder) Stop() {
	close(r.stopCh)
	<-r.doneCh
	r.mu.Lock()
	r.stopped = true
	r.mu.Unlock()
	r.flush()
}

func (r *Recorder) loop() {
	defer close(r.doneCh)
	ticker := time.NewTicker(r.flushInterval)
	defer ticker.Stop()

	var purgeTicker *time.Ticker
	var purgeC <-chan time.Time
	if r.retentionDays > 0 {
		purgeTicker = time.NewTicker(6 * time.Hour)
		defer purgeTicker.Stop()
		purgeC = purgeTicker.C
	}

	for {
		select {
		case <-r.stopCh:
			return
		case <-ticker.C:
			r.flush()
		case <-r.flushCh:
			r.flush()
		case <-purgeC:
			if r.enabled {
				if n, err := r.purgeExpired(); err != nil {
					logger.Warningf("visitor stats retention purge failed: %v", err)
				} else if n > 0 {
					logger.Debugf("visitor stats retention purge removed %d rows", n)
				}
			}
		}
	}
}

func (r *Recorder) signalFlush() {
	select {
	case r.flushCh <- struct{}{}:
	default:
	}
}

func (r *Recorder) flush() {
	r.mu.Lock()
	if len(r.buffer) == 0 {
		r.mu.Unlock()
		return
	}
	batch := r.buffer
	r.buffer = make([]visitstats.Record, 0, 256)
	r.mu.Unlock()

	for i := range batch {
		if batch[i].Location == "" && r.geo != nil {
			batch[i].Location = r.geo.Lookup(batch[i].IP)
		}
	}

	if err := r.store.BulkInsertVisitStats(batch); err != nil {
		logger.Errorf("visitor stats flush failed (%d entries): %v", len(batch), err)
		time.Sleep(100 * time.Millisecond)
		if retryErr := r.store.BulkInsertVisitStats(batch); retryErr == nil {
			return
		}
		r.mu.Lock()
		combined := append(batch, r.buffer...)
		if len(combined) > r.maxBuffer {
			combined = combined[len(combined)-r.maxBuffer:]
		}
		r.buffer = combined
		r.mu.Unlock()
	}
}

func (r *Recorder) purgeExpired() (int64, error) {
	if r.retentionDays <= 0 {
		return 0, nil
	}
	cutoff := time.Now().Local().AddDate(0, 0, -r.retentionDays).Format(visitstats.TimeLayout)
	return r.store.PurgeVisitStatsBefore(cutoff)
}
