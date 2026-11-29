package dispatch

import "encoding/json"

type NormalizeResult struct {
	Tool         string              `json:"tool"`
	Target       string              `json:"target"`
	Findings     []NormalizedFinding `json:"findings"`
	ScannedCount int                 `json:"scanned_endpoints"`
	DurationMs   int64               `json:"duration_ms"`
	FromCache    bool                `json:"from_cache"`
}

func Normalize(tool, target string, result *Result, fromCache bool) *NormalizeResult {
	findings := result.Findings
	if findings == nil {
		findings = []NormalizedFinding{}
	}
	return &NormalizeResult{
		Tool:         tool,
		Target:       target,
		Findings:     findings,
		ScannedCount: result.ScannedCount,
		DurationMs:   result.DurationMs,
		FromCache:    fromCache,
	}
}

func (nr *NormalizeResult) MarshalContentText() (string, error) {
	data, err := json.Marshal(nr)
	if err != nil {
		return "", err
	}
	return string(data), nil
}
