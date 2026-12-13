package getendpoints

// EndpointResult mirrors Python EndpointResult JSON shape.
type EndpointResult struct {
	Method               string             `json:"method"`
	PathTemplate         string             `json:"path_template"`
	PathResolved         string             `json:"path_resolved"`
	Auth                 bool               `json:"auth"`
	Iterations           int                `json:"iterations"`
	StatusMode           int                `json:"status_mode"`
	StatusCounts         map[string]int     `json:"status_counts"`
	LatencyMSAvg         *float64           `json:"latency_ms_avg"`
	LatencyMSP50         *float64           `json:"latency_ms_p50"`
	LatencyMSP95         *float64           `json:"latency_ms_p95"`
	BodyBytesAvg         *float64           `json:"body_bytes_avg"`
	Errors               int                `json:"errors"`
	Skipped              bool               `json:"skipped"`
	SkipReason           *string            `json:"skip_reason"`
	ContainerMemMiBAvg   *float64           `json:"container_mem_mib_avg"`
}

// Meta mirrors Python payload meta.
type Meta struct {
	Status                   string   `json:"status"`
	BenchmarkProfile         string   `json:"benchmark_profile"`
	ProfileSlug              string   `json:"profile_slug"`
	UserID                   string   `json:"user_id"`
	Username                 string   `json:"username"`
	IterationsDefault        int      `json:"iterations_default"`
	Transport                string   `json:"transport"`
	BaseURL                  string   `json:"base_url"`
	TimestampUTC             string   `json:"timestamp_utc"`
	EndpointCount            int      `json:"endpoint_count"`
	EndpointsRecorded        int      `json:"endpoints_recorded"`
	EndpointsTested          int      `json:"endpoints_tested"`
	ContainerMemMiBOverallAvg *float64 `json:"container_mem_mib_overall_avg"`
}

// Payload is the incremental JSON report file.
type Payload struct {
	Meta    Meta             `json:"meta"`
	Results []EndpointResult `json:"results"`
}