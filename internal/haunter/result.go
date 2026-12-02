package haunter

import (
	"encoding/json"
	"time"
)

type ResultType string

const (
	ResultFindings  ResultType = "findings"
	ResultEvents    ResultType = "events"
	ResultAlerts    ResultType = "alerts"
	ResultIncidents ResultType = "incidents"
	ResultCoverage  ResultType = "coverage"
	ResultAssets    ResultType = "assets"
	ResultHealth    ResultType = "health"
	ResultIOC       ResultType = "ioc"
)

var validResultTypes = map[ResultType]bool{
	ResultFindings: true, ResultEvents: true, ResultAlerts: true,
	ResultIncidents: true, ResultCoverage: true, ResultAssets: true,
	ResultHealth: true, ResultIOC: true,
}

func (r ResultType) Valid() bool { return validResultTypes[r] }

type BackendResult struct {
	SchemaVersion string          `json:"schema_version"`
	Backend       string          `json:"backend"`
	Type          ResultType      `json:"type"`
	RequestID     string          `json:"request_id"`
	Data          json.RawMessage `json:"data"`
	Metadata      ResultMetadata  `json:"metadata"`
}

type ResultMetadata struct {
	DurationMs int64     `json:"duration_ms"`
	FromCache  bool      `json:"from_cache"`
	ObservedAt time.Time `json:"observed_at"`
	NextCursor string    `json:"next_cursor,omitempty"`
}
