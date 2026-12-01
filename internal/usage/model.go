package usage

// Record is one validated daily observation. Unknown metrics stay null.
type Record struct {
	Date     string   `json:"date"`
	Service  string   `json:"service"`
	Region   string   `json:"region"`
	Requests int64    `json:"requests"`
	Errors   int64    `json:"errors"`
	P95MS    *float64 `json:"p95_ms"`
	CostUSD  *float64 `json:"cost_usd"`
}

type DateRange struct {
	From string `json:"from"`
	To   string `json:"to"`
}

type Catalog struct {
	Services  []string  `json:"services"`
	Regions   []string  `json:"regions"`
	DateRange DateRange `json:"date_range"`
}

type Filters struct {
	Service string `json:"service,omitempty"`
	Region  string `json:"region,omitempty"`
	From    string `json:"from,omitempty"`
	To      string `json:"to,omitempty"`
	Q       string `json:"q,omitempty"`
}

// Metrics includes the observation counts available for each metric in this selection.
// AvgDailyP95MS is an arithmetic mean of reported daily p95s, not a period p95.
type Metrics struct {
	Records       int      `json:"records"`
	Requests      int64    `json:"requests"`
	Errors        int64    `json:"errors"`
	ErrorRatePct  *float64 `json:"error_rate_pct"`
	CostUSD       *float64 `json:"cost_usd"`
	CostSamples   int      `json:"cost_samples"`
	AvgDailyP95MS *float64 `json:"avg_daily_p95_ms"`
	P95Samples    int      `json:"p95_samples"`
}

type DailyMetrics struct {
	Date string `json:"date"`
	Metrics
}

type ServiceMetrics struct {
	Service string   `json:"service"`
	Regions []string `json:"regions"`
	Metrics
}

type QualitySummary struct {
	SourceRows             int `json:"source_rows"`
	AcceptedRows           int `json:"accepted_rows"`
	DuplicateRows          int `json:"duplicate_rows"`
	ConflictingRows        int `json:"conflicting_rows"`
	InvalidRows            int `json:"invalid_rows"`
	NormalizedServiceNames int `json:"normalized_service_names"`
	MissingCostRows        int `json:"missing_cost_rows"`
	MissingLatencyRows     int `json:"missing_latency_rows"`
	MissingServiceDays     int `json:"missing_service_days"`
}

type Issue struct {
	Code    string `json:"code"`
	Row     int    `json:"row,omitempty"` // One-based index in the source JSON array.
	Date    string `json:"date,omitempty"`
	Service string `json:"service,omitempty"`
	Region  string `json:"region,omitempty"`
	Field   string `json:"field,omitempty"`
	Message string `json:"message"`
}

type QualityReport struct {
	QualitySummary
	Issues []Issue `json:"issues"`
}

type Insight struct {
	Service        string    `json:"service"`
	Metric         string    `json:"metric"`
	PreviousValue  float64   `json:"previous_value"`
	CurrentValue   float64   `json:"current_value"`
	ChangePct      *float64  `json:"change_pct"`
	ChangePP       *float64  `json:"change_pp,omitempty"`
	PreviousPeriod DateRange `json:"previous_period"`
	CurrentPeriod  DateRange `json:"current_period"`
	Message        string    `json:"message"`
}

type Dashboard struct {
	Filters     Filters          `json:"filters"`
	Summary     Metrics          `json:"summary"`
	Daily       []DailyMetrics   `json:"daily"`
	Services    []ServiceMetrics `json:"services"`
	Insights    []Insight        `json:"insights"`
	DataQuality QualitySummary   `json:"data_quality"` // Always dataset-wide.
}

type UsageResponse struct {
	Filters Filters  `json:"filters"`
	Count   int      `json:"count"`
	Data    []Record `json:"data"`
}
