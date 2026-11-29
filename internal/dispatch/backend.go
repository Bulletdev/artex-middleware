package dispatch

import (
	"context"
	"encoding/json"
)

// Backend is the generic interface for any tool-execution backend.
// AnarCry subprocess is the first implementation; future backends
// (REST APIs, other scanners) implement the same contract.
type Backend interface {
	Name() string
	Dispatch(ctx context.Context, tool string, args json.RawMessage) (*Result, error)
	Available() bool
	Version() string
	DiscoverTools() []Tool
	BreakerGroup(tool string) string
	CacheKey(tool string, args json.RawMessage) (cacheKey, negativeKey, targetHost string)
}

// Tool describes an MCP tool exposed by a backend.
type Tool struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	InputSchema json.RawMessage `json:"inputSchema"`
}

type Result struct {
	Findings     []NormalizedFinding `json:"findings"`
	ScannedCount int                 `json:"scanned_endpoints"`
	DurationMs   int64               `json:"duration_ms"`
}

type NormalizedFinding struct {
	Title          string  `json:"title"`
	Severity       string  `json:"severity"`
	Endpoint       string  `json:"endpoint"`
	Evidence       string  `json:"evidence"`
	Impact         string  `json:"impact"`
	Reproduction   string  `json:"reproduction"`
	Recommendation string  `json:"recommendation"`
	CWE            string  `json:"cwe"`
	CVSSScore      float64 `json:"cvss_score"`
	CVSSVector     string  `json:"cvss_vector"`
}
