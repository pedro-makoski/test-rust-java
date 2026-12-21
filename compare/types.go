package compare

import "time"

type RAMSample struct {
	ElapsedMs int64   `json:"elapsedMs"`
	MemoryMB  float64 `json:"memoryMB"`
}

type RouteMetrics struct {
	Name          string      `json:"name"`
	Slug          string      `json:"slug"`
	Method        string      `json:"method"`
	Path          string      `json:"path"`
	TotalRequests int         `json:"totalRequests"`
	Concurrency   int         `json:"concurrency"`
	SuccessCount  int         `json:"successCount"`
	ErrorCount    int         `json:"errorCount"`
	SuccessRate   float64     `json:"successRate"`
	DurationMs    float64     `json:"durationMs"`
	ThroughputRPS float64     `json:"throughputRps"`
	MinLatencyMs  float64     `json:"minLatencyMs"`
	MaxLatencyMs  float64     `json:"maxLatencyMs"`
	AvgLatencyMs  float64     `json:"avgLatencyMs"`
	P50LatencyMs  float64     `json:"p50LatencyMs"`
	P95LatencyMs  float64     `json:"p95LatencyMs"`
	P99LatencyMs  float64     `json:"p99LatencyMs"`
	AvgRAMMB      float64     `json:"avgRamMB"`
	PeakRAMMB     float64     `json:"peakRamMB"`
	RAMSamples    []RAMSample `json:"ramSamples"`
}

type LanguageResult struct {
	Language                string         `json:"language"`
	ContainerName           string         `json:"containerName"`
	StartedAt               time.Time      `json:"startedAt"`
	FinishedAt              time.Time      `json:"finishedAt"`
	Routes                  []RouteMetrics `json:"routes"`
	OverallAvgLatencyMs     float64        `json:"overallAvgLatencyMs"`
	OverallP50LatencyMs     float64        `json:"overallP50LatencyMs"`
	OverallP95LatencyMs     float64        `json:"overallP95LatencyMs"`
	OverallP99LatencyMs     float64        `json:"overallP99LatencyMs"`
	OverallAvgThroughputRPS float64        `json:"overallAvgThroughputRps"`
	OverallAvgRAMMB         float64        `json:"overallAvgRamMB"`
	OverallPeakRAMMB        float64        `json:"overallPeakRamMB"`
	OverallSuccessRate      float64        `json:"overallSuccessRate"`
	TimelineRAMSamples      []RAMSample    `json:"timelineRamSamples"`
}

type LOCStats struct {
	Language     string `json:"language"`
	RootDir      string `json:"rootDir"`
	Extension    string `json:"extension"`
	FileCount    int    `json:"fileCount"`
	TotalLines   int    `json:"totalLines"`
	CodeLines    int    `json:"codeLines"`
	BlankLines   int    `json:"blankLines"`
	CommentLines int    `json:"commentLines"`
}

type HostInfo struct {
	OS            string `json:"os"`
	Arch          string `json:"arch"`
	NumCPU        int    `json:"numCpu"`
	GoVersion     string `json:"goVersion"`
	DockerVersion string `json:"dockerVersion"`
}

type BenchmarkReport struct {
	GeneratedAt       time.Time      `json:"generatedAt"`
	Concurrency       int            `json:"concurrency"`
	RequestsPerRoute  int            `json:"requestsPerRoute"`
	BcryptConcurrency int            `json:"bcryptConcurrency"`
	BcryptRequests    int            `json:"bcryptRequests"`
	HostInfo          HostInfo       `json:"hostInfo"`
	Java              LanguageResult `json:"java"`
	Rust              LanguageResult `json:"rust"`
	JavaLOC           LOCStats       `json:"javaLoc"`
	RustLOC           LOCStats       `json:"rustLoc"`
}
