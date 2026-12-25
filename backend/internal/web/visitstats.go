package web

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/gtsteffaniak/filebrowser/backend/internal/database/visitstats"
	"github.com/gtsteffaniak/filebrowser/backend/internal/state"
	"github.com/gtsteffaniak/filebrowser/backend/internal/visitorstats"
	"github.com/gtsteffaniak/filebrowser/backend/pkg/settings"
)

const (
	visitStatsMaxExportRows = 50000
	visitStatsMaxDays       = 365
)

// visitStatusWriter captures the response status code while preserving optional interfaces
// (Flusher, Hijacker, io.ReaderFrom) used by streaming handlers.
type visitStatusWriter struct {
	http.ResponseWriter
	status      int
	wroteHeader bool
}

func (w *visitStatusWriter) WriteHeader(statusCode int) {
	if !w.wroteHeader {
		if statusCode == 0 {
			statusCode = http.StatusInternalServerError
		}
		w.status = statusCode
		w.wroteHeader = true
	}
	w.ResponseWriter.WriteHeader(statusCode)
}

func (w *visitStatusWriter) Write(b []byte) (int, error) {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(b)
}

func (w *visitStatusWriter) ReadFrom(src io.Reader) (int64, error) {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}
	if rf, ok := w.ResponseWriter.(io.ReaderFrom); ok {
		return rf.ReadFrom(src)
	}
	return io.Copy(w.ResponseWriter, src)
}

func (w *visitStatusWriter) Flush() {
	if flusher, ok := w.ResponseWriter.(http.Flusher); ok {
		if !w.wroteHeader {
			w.wroteHeader = true
			w.status = http.StatusOK
		}
		flusher.Flush()
	}
}

func (w *visitStatusWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	if hijacker, ok := w.ResponseWriter.(http.Hijacker); ok {
		return hijacker.Hijack()
	}
	return nil, nil, fmt.Errorf("underlying ResponseWriter does not support hijacking")
}

func (w *visitStatusWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

func (w *visitStatusWriter) Status() int {
	if w.status == 0 {
		return http.StatusOK
	}
	return w.status
}

func visitStatsBasePrefix() string {
	return strings.TrimSuffix(settings.Config.Http.BaseURL, "/")
}

// visitStatsHTTPMiddleware records public download-site page visits and public share downloads.
func visitStatsHTTPMiddleware(next http.Handler) http.Handler {
	if settings.Config.Stats.Disabled {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sw := &visitStatusWriter{ResponseWriter: w}
		next.ServeHTTP(sw, r)
		defer func() {
			if rec := recover(); rec != nil {
				panic(rec)
			}
		}()
		recordVisitStatFromRequest(r, sw)
	})
}

func recordVisitStatFromRequest(r *http.Request, sw *visitStatusWriter) {
	if r == nil || sw == nil || r.Method != http.MethodGet {
		return
	}
	if !state.VisitStatsEnabled() {
		return
	}
	status := sw.Status()
	path := r.URL.Path
	base := visitStatsBasePrefix()

	eventType := ""
	detail := ""
	switch {
	case status == http.StatusOK && isPublicDocumentPath(path, base) &&
		strings.HasPrefix(strings.ToLower(sw.Header().Get("Content-Type")), "text/html"):
		if !isValidPublicSharePage(path, base) {
			return
		}
		eventType = visitstats.EventVisit
	case status >= http.StatusOK && status < http.StatusMultipleChoices && isPublicDownloadPath(path, base):
		if isContinuationRange(r) {
			return
		}
		eventType = visitstats.EventDownload
		detail = downloadDetailFromQuery(r)
	default:
		return
	}

	userAgent := strings.TrimSpace(r.UserAgent())
	if visitorstats.IsBotUA(userAgent) {
		return
	}

	source, referrer := visitorstats.ResolveSource(r.URL.Query(), r.Referer(), r.Host)
	recordPath := path
	if r.URL.RawQuery != "" {
		recordPath = path + "?" + r.URL.RawQuery
	}
	if len(eventType) > 0 {
		recordPath = visitorstats.CleanText(recordPath, 500)
	}

	state.RecordVisitStat(visitstats.Record{
		EventType: eventType,
		IP:        GetRemoteIP(r),
		Source:    source,
		Referrer:  referrer,
		Path:      recordPath,
		Detail:    detail,
		UserAgent: visitorstats.CleanText(userAgent, 500),
	})
}

func isPublicDocumentPath(path, base string) bool {
	if path == base+"/" || path == base {
		return true
	}
	if strings.HasPrefix(path, base+"/public/share/") {
		return true
	}
	if strings.HasPrefix(path, base+"/share/") {
		return true
	}
	return false
}

// isValidPublicSharePage rejects share URLs whose hash does not exist, so scans against
// random share hashes do not inflate visit counts.
func isValidPublicSharePage(path, base string) bool {
	if path == base+"/" || path == base {
		return true
	}
	for _, prefix := range []string{base + "/public/share/", base + "/share/"} {
		if !strings.HasPrefix(path, prefix) {
			continue
		}
		rest := strings.TrimPrefix(path, prefix)
		if idx := strings.IndexByte(rest, '/'); idx >= 0 {
			rest = rest[:idx]
		}
		if rest == "" {
			return false
		}
		_, err := state.GetShare(rest)
		return err == nil
	}
	return false
}

func isPublicDownloadPath(path, base string) bool {
	switch path {
	case base + "/public/api/resources/download",
		base + "/public/api/raw",
		base + "/public/api/share/direct":
		return true
	}
	return false
}

// isContinuationRange reports whether r is a non-initial byte-range request (e.g. resumable/chunked downloads).
func isContinuationRange(r *http.Request) bool {
	rng := strings.TrimSpace(r.Header.Get("Range"))
	if rng == "" {
		return false
	}
	return !strings.HasPrefix(rng, "bytes=0-")
}

func downloadDetailFromQuery(r *http.Request) string {
	files := r.URL.Query()["file"]
	if len(files) == 0 {
		if dl := r.URL.Query().Get("download"); dl != "" {
			return visitorstats.CleanText(dl, 500)
		}
		return "/"
	}
	cleaned := make([]string, 0, len(files))
	for _, f := range files {
		if c := visitorstats.CleanText(f, 300); c != "" {
			cleaned = append(cleaned, c)
		}
	}
	if len(cleaned) == 0 {
		return "/"
	}
	detail := strings.Join(cleaned, ", ")
	if len(cleaned) > 3 {
		detail = strings.Join(cleaned[:3], ", ") + fmt.Sprintf(" 等 %d 个文件", len(cleaned))
	}
	return visitorstats.CleanText(detail, 500)
}

// visitStatsOverviewResponse is the payload for GET /api/stats/overview.
type visitStatsOverviewResponse struct {
	Enabled       bool                       `json:"enabled"`
	RetentionDays int                        `json:"retentionDays"`
	Days          int                        `json:"days"`
	GeneratedAt   int64                      `json:"generatedAt"`
	Today         visitstats.DailyRow        `json:"today"`
	Yesterday     visitstats.DailyRow        `json:"yesterday"`
	Total         visitstats.Totals          `json:"total"`
	Daily         []visitstats.DailyRow      `json:"daily"`
	Sources       []visitstats.SourceCount   `json:"sources"`
	Locations     []visitstats.LocationCount `json:"locations"`
	TopDownloads  []visitstats.DownloadCount `json:"topDownloads"`
}

func parseVisitStatsDays(raw string) int {
	days := 30
	if raw == "" {
		return days
	}
	if _, err := fmt.Sscanf(raw, "%d", &days); err != nil {
		return 30
	}
	if days < 1 {
		days = 1
	}
	if days > visitStatsMaxDays {
		days = visitStatsMaxDays
	}
	return days
}

func validDayString(day string) bool {
	if day == "" {
		return true
	}
	_, err := time.ParseInLocation(visitstats.TimeLayout, day, time.Local)
	return err == nil
}

func visitStatsOverviewHandler(w http.ResponseWriter, r *http.Request, d *Context) (int, error) {
	days := parseVisitStatsDays(r.URL.Query().Get("days"))
	now := time.Now().Local()
	today := now.Format(visitstats.TimeLayout)
	yesterday := now.AddDate(0, 0, -1).Format(visitstats.TimeLayout)
	startDay := now.AddDate(0, 0, -(days - 1)).Format(visitstats.TimeLayout)

	rows, err := state.VisitStatsDaily(startDay, today)
	if err != nil {
		return http.StatusInternalServerError, err
	}
	byDay := make(map[string]visitstats.DailyRow, len(rows))
	for _, row := range rows {
		byDay[row.Day] = row
	}

	daily := make([]visitstats.DailyRow, 0, days)
	for i := days - 1; i >= 0; i-- {
		day := now.AddDate(0, 0, -i).Format(visitstats.TimeLayout)
		row, ok := byDay[day]
		if !ok {
			row = visitstats.DailyRow{Day: day}
		}
		daily = append(daily, row)
	}

	todayRow := visitstats.DailyRow{Day: today}
	if row, ok := byDay[today]; ok {
		todayRow = row
	}
	yesterdayRow := byDay[yesterday]
	if yesterdayRow.Day == "" {
		yesterdayRow = visitstats.DailyRow{Day: yesterday}
	}

	totals, err := state.VisitStatsTotals()
	if err != nil {
		return http.StatusInternalServerError, err
	}
	sources, err := state.VisitStatsSourceCounts(startDay, today, 10)
	if err != nil {
		return http.StatusInternalServerError, err
	}
	topDownloads, err := state.VisitStatsDownloadCounts(startDay, today, 10)
	if err != nil {
		return http.StatusInternalServerError, err
	}
	locations, err := state.VisitStatsLocationCounts(startDay, today, 10)
	if err != nil {
		return http.StatusInternalServerError, err
	}

	return RenderJSON(w, r, visitStatsOverviewResponse{
		Enabled:       state.VisitStatsEnabled(),
		RetentionDays: settings.Config.Stats.RetentionDays,
		Days:          days,
		GeneratedAt:   now.Unix(),
		Today:         todayRow,
		Yesterday:     yesterdayRow,
		Total:         totals,
		Daily:         daily,
		Sources:       sources,
		Locations:     locations,
		TopDownloads:  topDownloads,
	})
}

func visitStatsFilterFromRequest(r *http.Request) (visitstats.QueryFilter, string, error) {
	q := r.URL.Query()
	filter := visitstats.QueryFilter{
		FromDay:   strings.TrimSpace(q.Get("from")),
		ToDay:     strings.TrimSpace(q.Get("to")),
		IP:        visitorstats.CleanText(q.Get("ip"), 100),
		Source:    visitorstats.CleanText(q.Get("source"), 100),
		Location:  visitorstats.CleanText(q.Get("location"), 100),
		EventType: strings.TrimSpace(q.Get("type")),
	}
	if !validDayString(filter.FromDay) || !validDayString(filter.ToDay) {
		return filter, "", fmt.Errorf("invalid date format, expected YYYY-MM-DD")
	}
	if filter.FromDay != "" && filter.ToDay != "" && filter.FromDay > filter.ToDay {
		filter.FromDay, filter.ToDay = filter.ToDay, filter.FromDay
	}
	if filter.EventType != "" && !visitstats.ValidEventType(filter.EventType) {
		return filter, "", fmt.Errorf("invalid type %q", filter.EventType)
	}
	return filter, filter.EventType, nil
}

func visitStatsListHandler(w http.ResponseWriter, r *http.Request, d *Context) (int, error) {
	filter, _, err := visitStatsFilterFromRequest(r)
	if err != nil {
		return http.StatusBadRequest, err
	}
	filter.Limit = 50
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if _, scanErr := fmt.Sscanf(raw, "%d", &filter.Limit); scanErr != nil {
			filter.Limit = 50
		}
	}
	if filter.Limit < 1 {
		filter.Limit = 50
	}
	if filter.Limit > 200 {
		filter.Limit = 200
	}
	filter.Page = 1
	if raw := r.URL.Query().Get("page"); raw != "" {
		if _, scanErr := fmt.Sscanf(raw, "%d", &filter.Page); scanErr != nil {
			filter.Page = 1
		}
	}
	if filter.Page < 1 {
		filter.Page = 1
	}

	items, total, err := state.ListVisitStats(filter)
	if err != nil {
		return http.StatusInternalServerError, err
	}
	totalPages := (total + filter.Limit - 1) / filter.Limit
	if totalPages == 0 {
		totalPages = 1
	}
	return RenderJSON(w, r, visitstats.ListResponse{
		Items:      items,
		Total:      total,
		Page:       filter.Page,
		Limit:      filter.Limit,
		TotalPages: totalPages,
	})
}

func visitStatsExportHandler(w http.ResponseWriter, r *http.Request, d *Context) (int, error) {
	filter, _, err := visitStatsFilterFromRequest(r)
	if err != nil {
		return http.StatusBadRequest, err
	}
	filter.Page = 1
	filter.Limit = 500

	filename := fmt.Sprintf("visit-stats-%s.csv", time.Now().Local().Format("20060102-150405"))
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	_, _ = w.Write([]byte{0xEF, 0xBB, 0xBF})

	cw := csv.NewWriter(w)
	_ = cw.Write([]string{"访问时间", "类型", "IP", "位置", "来源", "来源页面", "访问路径", "下载文件", "User-Agent"})
	exported := 0
	for {
		items, total, err := state.ListVisitStats(filter)
		if err != nil {
			return http.StatusInternalServerError, err
		}
		if len(items) == 0 {
			break
		}
		for _, item := range items {
			if exported >= visitStatsMaxExportRows {
				cw.Flush()
				return 0, nil
			}
			eventLabel := "访问"
			if item.EventType == visitstats.EventDownload {
				eventLabel = "下载"
			}
			created := time.Unix(item.CreatedAt, 0).Local().Format("2006-01-02 15:04:05")
			_ = cw.Write([]string{
				created,
				eventLabel,
				item.IP,
				item.Location,
				item.Source,
				item.Referrer,
				item.Path,
				item.Detail,
				item.UserAgent,
			})
			exported++
		}
		if filter.Page*filter.Limit >= total {
			break
		}
		filter.Page++
	}
	cw.Flush()
	return 0, nil
}
