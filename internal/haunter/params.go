package haunter

import "time"

type TimeRange struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

type PaginationParams struct {
	PageSize  int    `json:"page_size,omitempty"`
	PageToken string `json:"page_token,omitempty"`
	Timeout   int    `json:"timeout,omitempty"`
}

type QueryEventsParams struct {
	TimeRange TimeRange `json:"time_range"`
	PaginationParams
}

type ListAlertsParams struct {
	PaginationParams
}

type CorrelateEventsParams struct {
	TimeRange TimeRange `json:"time_range"`
	PaginationParams
}

type SearchFindingsParams struct {
	Query string `json:"query"`
	PaginationParams
}
