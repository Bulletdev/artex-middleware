package haunter

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Client struct {
	baseURL  string
	apiKey   string
	http     *http.Client
	logger   *slog.Logger
	breakers *BreakerRegistry
	config   Config
}

type ClientOption func(*Client)

func WithLogger(l *slog.Logger) ClientOption {
	return func(c *Client) { c.logger = l }
}

func WithHTTPClient(hc *http.Client) ClientOption {
	return func(c *Client) { c.http = hc }
}

func WithBreakerConfig(cfg BreakerConfig) ClientOption {
	return func(c *Client) { c.breakers = NewBreakerRegistry(cfg) }
}

func NewClient(cfg Config, opts ...ClientOption) *Client {
	c := &Client{
		baseURL:  strings.TrimRight(cfg.BaseURL, "/"),
		apiKey:   cfg.APIKey,
		http:     &http.Client{Timeout: cfg.Timeout},
		logger:   slog.Default(),
		breakers: NewBreakerRegistry(DefaultBreakerConfig),
		config:   cfg,
	}
	for _, o := range opts {
		o(c)
	}
	return c
}

func (c *Client) Health(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/health/live", nil)
	if err != nil {
		return err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("haunter health: HTTP %d", resp.StatusCode)
	}
	return nil
}

func (c *Client) QueryEvents(ctx context.Context, params QueryEventsParams) (*BackendResult, error) {
	return c.toolCall(ctx, "haunter_query_events", params)
}

func (c *Client) ListAlerts(ctx context.Context, params ListAlertsParams) (*BackendResult, error) {
	return c.toolCall(ctx, "haunter_list_alerts", params)
}

func (c *Client) GetIncident(ctx context.Context, incidentID string) (*BackendResult, error) {
	return c.toolCall(ctx, "haunter_get_incident", map[string]string{"incident_id": incidentID})
}

func (c *Client) CorrelateEvents(ctx context.Context, params CorrelateEventsParams) (*BackendResult, error) {
	return c.toolCall(ctx, "haunter_correlate_events", params)
}

func (c *Client) LookupIOC(ctx context.Context, indicator string) (*BackendResult, error) {
	return c.toolCall(ctx, "haunter_lookup_ioc", map[string]string{"indicator": indicator})
}

func (c *Client) AssetRisk(ctx context.Context, assetID string) (*BackendResult, error) {
	return c.toolCall(ctx, "haunter_asset_risk", map[string]string{"asset_id": assetID})
}

func (c *Client) GetTimeline(ctx context.Context, incidentID string) (*BackendResult, error) {
	return c.toolCall(ctx, "haunter_get_timeline", map[string]string{"incident_id": incidentID})
}

func (c *Client) ListDetections(ctx context.Context, params PaginationParams) (*BackendResult, error) {
	return c.toolCall(ctx, "haunter_list_detections", params)
}

func (c *Client) DetectionCoverage(ctx context.Context, params PaginationParams) (*BackendResult, error) {
	return c.toolCall(ctx, "haunter_detection_coverage", params)
}

func (c *Client) HoneypotActivity(ctx context.Context, params PaginationParams) (*BackendResult, error) {
	return c.toolCall(ctx, "haunter_honeypot_activity", params)
}

func (c *Client) SearchFindings(ctx context.Context, query string, params PaginationParams) (*BackendResult, error) {
	return c.toolCall(ctx, "haunter_search_findings", SearchFindingsParams{Query: query, PaginationParams: params})
}

func (c *Client) PurpleTeamReport(ctx context.Context, assessmentID string) (*BackendResult, error) {
	return c.toolCall(ctx, "haunter_purple_team_report", map[string]string{"assessment_id": assessmentID})
}

func (c *Client) EngineHealth(ctx context.Context) (*BackendResult, error) {
	return c.toolCall(ctx, "haunter_engine_health", nil)
}

func (c *Client) toolCall(ctx context.Context, tool string, args any) (*BackendResult, error) {
	host := hostFromURL(c.baseURL)
	group := ToolBreakerGroup(tool)

	if !c.breakers.Allow(host, group) {
		return nil, fmt.Errorf("haunter: circuit breaker open for %s:%s", host, group)
	}

	requestID := uuid.New().String()
	start := time.Now()

	var lastErr error
	for attempt := 0; attempt <= c.config.MaxRetries; attempt++ {
		if attempt > 0 {
			backoff := time.Duration(1<<uint(attempt-1)) * 500 * time.Millisecond
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff):
			}
		}

		result, err := c.doRequest(ctx, tool, args, requestID)
		if err == nil {
			c.breakers.RecordSuccess(host, group)
			result.Metadata.DurationMs = time.Since(start).Milliseconds()
			result.RequestID = requestID
			return result, nil
		}

		lastErr = err
		if !isRetryable(err) {
			break
		}
		c.logger.Warn("haunter: retrying", "tool", tool, "attempt", attempt+1, "err", err)
	}

	c.breakers.RecordFailure(host, group)
	return nil, lastErr
}

func (c *Client) doRequest(ctx context.Context, tool string, args any, requestID string) (*BackendResult, error) {
	endpoint := c.baseURL + "/api/v1/tools/" + url.PathEscape(tool)

	var body io.Reader
	if args != nil {
		data, err := json.Marshal(args)
		if err != nil {
			return nil, fmt.Errorf("haunter: marshal args: %w", err)
		}
		body = strings.NewReader(string(data))
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, body)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Request-Id", requestID)
	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("haunter: http: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 10<<20))
	if err != nil {
		return nil, fmt.Errorf("haunter: read response: %w", err)
	}

	if resp.StatusCode == http.StatusUnauthorized {
		return nil, &APIError{StatusCode: resp.StatusCode, Message: "unauthorized"}
	}
	if resp.StatusCode == http.StatusForbidden {
		return nil, &APIError{StatusCode: resp.StatusCode, Message: "forbidden"}
	}
	if resp.StatusCode == http.StatusNotFound {
		return nil, &APIError{StatusCode: resp.StatusCode, Message: "not found"}
	}
	if resp.StatusCode == http.StatusTooManyRequests {
		return nil, &APIError{StatusCode: resp.StatusCode, Message: "rate limited", Retryable: true}
	}
	if resp.StatusCode >= 500 {
		return nil, &APIError{StatusCode: resp.StatusCode, Message: string(respBody), Retryable: true}
	}
	if resp.StatusCode >= 400 {
		return nil, &APIError{StatusCode: resp.StatusCode, Message: string(respBody)}
	}

	var result BackendResult
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("haunter: decode response: %w", err)
	}
	return &result, nil
}

type APIError struct {
	StatusCode int
	Message    string
	Retryable  bool
}

func (e *APIError) Error() string {
	return fmt.Sprintf("haunter API error %d: %s", e.StatusCode, e.Message)
}

func isRetryable(err error) bool {
	if apiErr, ok := err.(*APIError); ok {
		return apiErr.Retryable
	}
	return false
}

func hostFromURL(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return rawURL
	}
	return u.Hostname()
}
