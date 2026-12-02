package haunter

type ToolDefinition struct {
	Name           string         `json:"name"`
	Description    string         `json:"description"`
	InputSchema    map[string]any `json:"inputSchema"`
	ResultType     ResultType     `json:"result_type"`
	BreakerGroup   BreakerGroup   `json:"breaker_group"`
	RequiredParams []string       `json:"required_params,omitempty"`
}

func HaunterTools() []ToolDefinition {
	return []ToolDefinition{
		{
			Name:        "haunter_query_events",
			Description: "Query normalized security events from Haunter's telemetry pipeline by time range.",
			InputSchema: obj(map[string]any{
				"time_range": obj(map[string]any{
					"start": str("ISO8601 start time"),
					"end":   str("ISO8601 end time"),
				}, "start", "end"),
				"page_size":  intp("Results per page (max 100)"),
				"page_token": str("Pagination cursor from previous response"),
				"timeout":    intp("Query timeout in seconds"),
			}, "time_range"),
			ResultType:     ResultEvents,
			BreakerGroup:   GroupEvents,
			RequiredParams: []string{"time_range"},
		},
		{
			Name:        "haunter_list_alerts",
			Description: "Retrieve active security alerts with severity, confidence, matched rule version and evidence references.",
			InputSchema: obj(map[string]any{
				"page_size":  intp("Results per page (max 100)"),
				"page_token": str("Pagination cursor"),
				"timeout":    intp("Query timeout in seconds"),
			}),
			ResultType:   ResultAlerts,
			BreakerGroup: GroupAlerts,
		},
		{
			Name:        "haunter_get_incident",
			Description: "Retrieve full incident details including contributing alerts, timeline, assignee and disposition.",
			InputSchema: obj(map[string]any{
				"incident_id": str("Incident identifier"),
			}, "incident_id"),
			ResultType:     ResultIncidents,
			BreakerGroup:   GroupIncidents,
			RequiredParams: []string{"incident_id"},
		},
		{
			Name:        "haunter_correlate_events",
			Description: "Query historical event correlations across entity keys within a bounded time window.",
			InputSchema: obj(map[string]any{
				"time_range": obj(map[string]any{
					"start": str("ISO8601 start time"),
					"end":   str("ISO8601 end time"),
				}, "start", "end"),
				"page_size":  intp("Results per page"),
				"page_token": str("Pagination cursor"),
				"timeout":    intp("Query timeout in seconds"),
			}, "time_range"),
			ResultType:     ResultEvents,
			BreakerGroup:   GroupCorrelation,
			RequiredParams: []string{"time_range"},
		},
		{
			Name:        "haunter_lookup_ioc",
			Description: "Search indicators of compromise (IP, domain, hash) against Haunter's threat intelligence store.",
			InputSchema: obj(map[string]any{
				"indicator":  str("IP address, domain or file hash to look up"),
				"page_size":  intp("Results per page"),
				"page_token": str("Pagination cursor"),
			}, "indicator"),
			ResultType:     ResultIOC,
			BreakerGroup:   GroupIOC,
			RequiredParams: []string{"indicator"},
		},
		{
			Name:        "haunter_asset_risk",
			Description: "Retrieve an asset's risk assessment including severity, confidence, criticality and exposure context.",
			InputSchema: obj(map[string]any{
				"asset_id": str("Asset identifier"),
			}, "asset_id"),
			ResultType:     ResultAssets,
			BreakerGroup:   GroupAssets,
			RequiredParams: []string{"asset_id"},
		},
		{
			Name:        "haunter_get_timeline",
			Description: "Retrieve the full event timeline for an incident, ordered chronologically.",
			InputSchema: obj(map[string]any{
				"incident_id": str("Incident identifier"),
				"page_size":   intp("Events per page"),
				"page_token":  str("Pagination cursor"),
			}, "incident_id"),
			ResultType:     ResultEvents,
			BreakerGroup:   GroupIncidents,
			RequiredParams: []string{"incident_id"},
		},
		{
			Name:        "haunter_list_detections",
			Description: "Retrieve triggered detection rules with match details, severity and confidence.",
			InputSchema: obj(map[string]any{
				"page_size":  intp("Results per page"),
				"page_token": str("Pagination cursor"),
				"timeout":    intp("Query timeout in seconds"),
			}),
			ResultType:   ResultFindings,
			BreakerGroup: GroupDetections,
		},
		{
			Name:        "haunter_detection_coverage",
			Description: "Evaluate detection coverage against MITRE ATT&CK techniques with gap analysis.",
			InputSchema: obj(map[string]any{
				"page_size":  intp("Results per page"),
				"page_token": str("Pagination cursor"),
			}),
			ResultType:   ResultCoverage,
			BreakerGroup: GroupCoverage,
		},
		{
			Name:        "haunter_honeypot_activity",
			Description: "Retrieve deception telemetry from low-interaction honeypots and canary tokens.",
			InputSchema: obj(map[string]any{
				"page_size":  intp("Results per page"),
				"page_token": str("Pagination cursor"),
			}),
			ResultType:   ResultEvents,
			BreakerGroup: GroupDeception,
		},
		{
			Name:        "haunter_search_findings",
			Description: "Query imported scanner findings (OhmZ, AnarCry) with text search across titles, endpoints and evidence.",
			InputSchema: obj(map[string]any{
				"query":      str("Search query across finding fields"),
				"page_size":  intp("Results per page"),
				"page_token": str("Pagination cursor"),
			}, "query"),
			ResultType:     ResultFindings,
			BreakerGroup:   GroupFindings,
			RequiredParams: []string{"query"},
		},
		{
			Name:        "haunter_purple_team_report",
			Description: "Retrieve defensive detection coverage report for an authorized security assessment.",
			InputSchema: obj(map[string]any{
				"assessment_id": str("Assessment identifier linking the purple team exercise"),
			}, "assessment_id"),
			ResultType:     ResultCoverage,
			BreakerGroup:   GroupCoverage,
			RequiredParams: []string{"assessment_id"},
		},
		{
			Name:        "haunter_engine_health",
			Description: "Retrieve Haunter engine health: pipeline status, queue depth, source health, processing lag and error rates.",
			InputSchema: obj(map[string]any{}),
			ResultType:   ResultHealth,
			BreakerGroup: GroupHealth,
		},
	}
}

func obj(props map[string]any, required ...string) map[string]any {
	m := map[string]any{"type": "object", "properties": props}
	if len(required) > 0 {
		m["required"] = required
	}
	return m
}

func str(desc string) map[string]any {
	return map[string]any{"type": "string", "description": desc}
}

func intp(desc string) map[string]any {
	return map[string]any{"type": "integer", "description": desc}
}
