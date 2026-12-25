package sqldb

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/gtsteffaniak/filebrowser/backend/internal/database/visitstats"
	"github.com/gtsteffaniak/filebrowser/backend/internal/utils"
)

// BulkInsertVisitStats inserts visitor statistics rows in a single transaction.
func (s *SQLStore) BulkInsertVisitStats(records []visitstats.Record) error {
	if len(records) == 0 {
		return nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin visit stats transaction: %w", err)
	}
	stmt, err := tx.Prepare(`INSERT INTO visit_stats (
		created_at, day, event_type, ip, location, source, referrer, path, detail, user_agent
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("prepare visit stats insert: %w", err)
	}
	defer stmt.Close()

	for _, rec := range records {
		_, err = stmt.Exec(
			rec.CreatedAt,
			rec.Day,
			rec.EventType,
			rec.IP,
			rec.Location,
			rec.Source,
			rec.Referrer,
			rec.Path,
			rec.Detail,
			rec.UserAgent,
		)
		if err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("insert visit stats row: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit visit stats transaction: %w", err)
	}
	return nil
}

func escapeLike(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `%`, `\%`)
	s = strings.ReplaceAll(s, `_`, `\_`)
	return s
}

func buildVisitStatsWhere(filter visitstats.QueryFilter) (string, []interface{}) {
	clauses := make([]string, 0, 6)
	args := make([]interface{}, 0, 6)
	if filter.FromDay != "" {
		clauses = append(clauses, "day >= ?")
		args = append(args, filter.FromDay)
	}
	if filter.ToDay != "" {
		clauses = append(clauses, "day <= ?")
		args = append(args, filter.ToDay)
	}
	if filter.EventType != "" {
		clauses = append(clauses, "event_type = ?")
		args = append(args, filter.EventType)
	}
	if filter.IP != "" {
		clauses = append(clauses, `ip LIKE ? ESCAPE '\'`)
		args = append(args, "%"+escapeLike(filter.IP)+"%")
	}
	if filter.Source != "" {
		clauses = append(clauses, `source LIKE ? ESCAPE '\'`)
		args = append(args, "%"+escapeLike(filter.Source)+"%")
	}
	if filter.Location != "" {
		clauses = append(clauses, `location LIKE ? ESCAPE '\'`)
		args = append(args, "%"+escapeLike(filter.Location)+"%")
	}
	if len(clauses) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(clauses, " AND "), args
}

// CountVisitStats returns the number of rows matching filter.
func (s *SQLStore) CountVisitStats(filter visitstats.QueryFilter) (int, error) {
	where, args := buildVisitStatsWhere(filter)
	var count int
	if err := s.db.QueryRow("SELECT COUNT(*) FROM visit_stats"+where, args...).Scan(&count); err != nil {
		return 0, fmt.Errorf("count visit stats: %w", err)
	}
	return count, nil
}

// ListVisitStats returns paginated rows newest first.
func (s *SQLStore) ListVisitStats(filter visitstats.QueryFilter) ([]visitstats.Record, error) {
	where, args := buildVisitStatsWhere(filter)
	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > 1000 {
		limit = 1000
	}
	page := filter.Page
	if page < 1 {
		page = 1
	}
	offset := (page - 1) * limit

	query := `SELECT id, created_at, day, event_type, ip, location, source, referrer, path, detail, user_agent
		FROM visit_stats` + where + ` ORDER BY created_at DESC, id DESC LIMIT ? OFFSET ?`
	args = append(args, limit, offset)
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("list visit stats: %w", err)
	}
	defer rows.Close()

	items := make([]visitstats.Record, 0)
	for rows.Next() {
		var rec visitstats.Record
		var location, source, referrer, path, detail, userAgent sql.NullString
		if err := rows.Scan(
			&rec.ID, &rec.CreatedAt, &rec.Day, &rec.EventType, &rec.IP,
			&location, &source, &referrer, &path, &detail, &userAgent,
		); err != nil {
			return nil, fmt.Errorf("scan visit stats row: %w", err)
		}
		rec.Location = location.String
		rec.Source = source.String
		rec.Referrer = referrer.String
		rec.Path = path.String
		rec.Detail = detail.String
		rec.UserAgent = userAgent.String
		items = append(items, rec)
	}
	return utils.NonNilSlice(items), rows.Err()
}

// VisitStatsDaily returns per-day PV/UV/download aggregates between two local days (inclusive).
func (s *SQLStore) VisitStatsDaily(fromDay, toDay string) ([]visitstats.DailyRow, error) {
	query := `SELECT day,
		COALESCE(SUM(CASE WHEN event_type = 'visit' THEN 1 ELSE 0 END), 0) AS pv,
		COUNT(DISTINCT CASE WHEN event_type = 'visit' AND ip <> '' THEN ip END) AS uv,
		COALESCE(SUM(CASE WHEN event_type = 'download' THEN 1 ELSE 0 END), 0) AS downloads
		FROM visit_stats WHERE day >= ? AND day <= ? GROUP BY day ORDER BY day ASC`
	rows, err := s.db.Query(query, fromDay, toDay)
	if err != nil {
		return nil, fmt.Errorf("visit stats daily: %w", err)
	}
	defer rows.Close()
	items := make([]visitstats.DailyRow, 0)
	for rows.Next() {
		var row visitstats.DailyRow
		if err := rows.Scan(&row.Day, &row.PV, &row.UV, &row.Downloads); err != nil {
			return nil, fmt.Errorf("scan visit stats daily row: %w", err)
		}
		items = append(items, row)
	}
	return items, rows.Err()
}

// VisitStatsTotals returns all-time PV/UV/download totals.
func (s *SQLStore) VisitStatsTotals() (visitstats.Totals, error) {
	var totals visitstats.Totals
	query := `SELECT
		COALESCE(SUM(CASE WHEN event_type = 'visit' THEN 1 ELSE 0 END), 0),
		COUNT(DISTINCT CASE WHEN event_type = 'visit' AND ip <> '' THEN ip END),
		COALESCE(SUM(CASE WHEN event_type = 'download' THEN 1 ELSE 0 END), 0)
		FROM visit_stats`
	if err := s.db.QueryRow(query).Scan(&totals.PV, &totals.UV, &totals.Downloads); err != nil {
		return totals, fmt.Errorf("visit stats totals: %w", err)
	}
	return totals, nil
}

// VisitStatsSourceCounts returns top traffic sources by visits in a day range.
func (s *SQLStore) VisitStatsSourceCounts(fromDay, toDay string, limit int) ([]visitstats.SourceCount, error) {
	if limit <= 0 {
		limit = 10
	}
	query := `SELECT source, COUNT(*) AS pv, COUNT(DISTINCT ip) AS uv
		FROM visit_stats
		WHERE event_type = 'visit' AND day >= ? AND day <= ?
		GROUP BY source ORDER BY pv DESC, source ASC LIMIT ?`
	rows, err := s.db.Query(query, fromDay, toDay, limit)
	if err != nil {
		return nil, fmt.Errorf("visit stats sources: %w", err)
	}
	defer rows.Close()
	items := make([]visitstats.SourceCount, 0)
	for rows.Next() {
		var item visitstats.SourceCount
		if err := rows.Scan(&item.Source, &item.PV, &item.UV); err != nil {
			return nil, fmt.Errorf("scan visit stats source row: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// VisitStatsLocationCounts returns top visitor locations by visits in a day range.
func (s *SQLStore) VisitStatsLocationCounts(fromDay, toDay string, limit int) ([]visitstats.LocationCount, error) {
	if limit <= 0 {
		limit = 10
	}
	query := `SELECT location, COUNT(*) AS pv, COUNT(DISTINCT ip) AS uv
		FROM visit_stats
		WHERE event_type = 'visit' AND day >= ? AND day <= ?
		GROUP BY location ORDER BY pv DESC, location ASC LIMIT ?`
	rows, err := s.db.Query(query, fromDay, toDay, limit)
	if err != nil {
		return nil, fmt.Errorf("visit stats locations: %w", err)
	}
	defer rows.Close()
	items := make([]visitstats.LocationCount, 0)
	for rows.Next() {
		var item visitstats.LocationCount
		if err := rows.Scan(&item.Location, &item.PV, &item.UV); err != nil {
			return nil, fmt.Errorf("scan visit stats location row: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// VisitStatsDownloadCounts returns the most downloaded files in a day range.
func (s *SQLStore) VisitStatsDownloadCounts(fromDay, toDay string, limit int) ([]visitstats.DownloadCount, error) {
	if limit <= 0 {
		limit = 10
	}
	query := `SELECT detail, COUNT(*) AS cnt
		FROM visit_stats
		WHERE event_type = 'download' AND day >= ? AND day <= ?
		GROUP BY detail ORDER BY cnt DESC, detail ASC LIMIT ?`
	rows, err := s.db.Query(query, fromDay, toDay, limit)
	if err != nil {
		return nil, fmt.Errorf("visit stats downloads: %w", err)
	}
	defer rows.Close()
	items := make([]visitstats.DownloadCount, 0)
	for rows.Next() {
		var item visitstats.DownloadCount
		if err := rows.Scan(&item.Detail, &item.Count); err != nil {
			return nil, fmt.Errorf("scan visit stats download row: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// PurgeVisitStatsBefore deletes rows whose day is earlier than cutoffDay.
func (s *SQLStore) PurgeVisitStatsBefore(cutoffDay string) (int64, error) {
	res, err := s.db.Exec("DELETE FROM visit_stats WHERE day < ?", cutoffDay)
	if err != nil {
		return 0, fmt.Errorf("purge visit stats: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, nil
	}
	return n, nil
}
