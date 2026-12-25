package visitstats

// Event types recorded by visitor statistics.
const (
	EventVisit    = "visit"
	EventDownload = "download"
)

// TimeLayout is the day bucket layout (server local time).
const TimeLayout = "2006-01-02"

// Record is a single visitor statistics row.
type Record struct {
	ID        int64  `json:"id,omitempty"`
	CreatedAt int64  `json:"createdAt"`
	Day       string `json:"day"`
	EventType string `json:"eventType"`
	IP        string `json:"ip"`
	Location  string `json:"location"`
	Source    string `json:"source"`
	Referrer  string `json:"referrer"`
	Path      string `json:"path"`
	Detail    string `json:"detail"`
	UserAgent string `json:"userAgent"`
}

// QueryFilter scopes visitor statistics list/export queries.
type QueryFilter struct {
	FromDay   string
	ToDay     string
	IP        string
	Source    string
	Location  string
	EventType string
	Page      int
	Limit     int
}

// ListResponse is the paginated visits API response.
type ListResponse struct {
	Items      []Record `json:"items"`
	Total      int      `json:"total"`
	Page       int      `json:"page"`
	Limit      int      `json:"limit"`
	TotalPages int      `json:"totalPages"`
}

// DailyRow aggregates one calendar day (server local time).
type DailyRow struct {
	Day       string `json:"day"`
	PV        int    `json:"pv"`
	UV        int    `json:"uv"`
	Downloads int    `json:"downloads"`
}

// Totals aggregates all recorded rows.
type Totals struct {
	PV        int `json:"pv"`
	UV        int `json:"uv"`
	Downloads int `json:"downloads"`
}

// SourceCount aggregates visits by traffic source.
type SourceCount struct {
	Source string `json:"source"`
	PV     int    `json:"pv"`
	UV     int    `json:"uv"`
}

// DownloadCount aggregates downloads by file path.
type DownloadCount struct {
	Detail string `json:"detail"`
	Count  int    `json:"count"`
}

// LocationCount aggregates visits by resolved IP location.
type LocationCount struct {
	Location string `json:"location"`
	PV       int    `json:"pv"`
	UV       int    `json:"uv"`
}

// ValidEventType reports whether s is a supported event type.
func ValidEventType(s string) bool {
	return s == EventVisit || s == EventDownload
}
