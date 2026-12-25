package state

import (
	"fmt"

	visitstatsdb "github.com/gtsteffaniak/filebrowser/backend/internal/database/visitstats"
	"github.com/gtsteffaniak/filebrowser/backend/internal/visitorstats"
	"github.com/gtsteffaniak/filebrowser/backend/pkg/settings"
)

// InitVisitStats starts the visitor statistics recorder using the SQL store.
func InitVisitStats(cfg settings.VisitStatsConfig) {
	if sqlDb == nil {
		return
	}
	visitorstats.Initialize(sqlDb, visitorstats.Config{
		Disabled:             cfg.Disabled,
		RetentionDays:        cfg.RetentionDays,
		FlushIntervalSeconds: cfg.FlushIntervalSeconds,
		MaxBufferSize:        cfg.MaxBufferSize,
		GeoIPDbPath:          cfg.GeoIPDbPath,
	})
}

// StopVisitStats flushes pending visitor statistics and stops the recorder.
func StopVisitStats() {
	visitorstats.Stop()
}

// RecordVisitStat appends a visitor statistics record to the buffer.
func RecordVisitStat(record visitstatsdb.Record) {
	visitorstats.Record(record)
}

// VisitStatsEnabled reports whether visitor statistics recording is active.
func VisitStatsEnabled() bool {
	return visitorstats.Enabled()
}

// ListVisitStats returns paginated visitor statistics rows and the total count.
func ListVisitStats(filter visitstatsdb.QueryFilter) ([]visitstatsdb.Record, int, error) {
	if sqlDb == nil {
		return nil, 0, fmt.Errorf("sql store not initialized")
	}
	total, err := sqlDb.CountVisitStats(filter)
	if err != nil {
		return nil, 0, err
	}
	items, err := sqlDb.ListVisitStats(filter)
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

// VisitStatsDaily returns per-day visitor aggregates between two local days (inclusive).
func VisitStatsDaily(fromDay, toDay string) ([]visitstatsdb.DailyRow, error) {
	if sqlDb == nil {
		return nil, fmt.Errorf("sql store not initialized")
	}
	return sqlDb.VisitStatsDaily(fromDay, toDay)
}

// VisitStatsTotals returns all-time visitor statistics totals.
func VisitStatsTotals() (visitstatsdb.Totals, error) {
	if sqlDb == nil {
		return visitstatsdb.Totals{}, fmt.Errorf("sql store not initialized")
	}
	return sqlDb.VisitStatsTotals()
}

// VisitStatsSourceCounts returns top traffic sources by visits in a day range.
func VisitStatsSourceCounts(fromDay, toDay string, limit int) ([]visitstatsdb.SourceCount, error) {
	if sqlDb == nil {
		return nil, fmt.Errorf("sql store not initialized")
	}
	return sqlDb.VisitStatsSourceCounts(fromDay, toDay, limit)
}

// VisitStatsLocationCounts returns top visitor locations by visits in a day range.
func VisitStatsLocationCounts(fromDay, toDay string, limit int) ([]visitstatsdb.LocationCount, error) {
	if sqlDb == nil {
		return nil, fmt.Errorf("sql store not initialized")
	}
	return sqlDb.VisitStatsLocationCounts(fromDay, toDay, limit)
}

// VisitStatsDownloadCounts returns the most downloaded files in a day range.
func VisitStatsDownloadCounts(fromDay, toDay string, limit int) ([]visitstatsdb.DownloadCount, error) {
	if sqlDb == nil {
		return nil, fmt.Errorf("sql store not initialized")
	}
	return sqlDb.VisitStatsDownloadCounts(fromDay, toDay, limit)
}
