package haunter

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func newTestServer(t *testing.T, handler http.HandlerFunc) (*httptest.Server, *Client) {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	cfg := Config{
		BaseURL:       srv.URL,
		APIKey:        "test-key",
		Timeout:       5 * time.Second,
		MaxRetries:    2,
		RatePerSecond: 100,
		RateBurst:     100,
		MaxConcurrent: 8,
	}
	client := NewClient(cfg)
	return srv, client
}

func okHandler(resultType ResultType, data any) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		d, _ := json.Marshal(data)
		result := BackendResult{
			SchemaVersion: "1.0",
			Backend:       "haunter",
			Type:          resultType,
			Data:          d,
			Metadata:      ResultMetadata{ObservedAt: time.Now().UTC()},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
	}
}

func TestQueryEvents(t *testing.T) {
	_, client := newTestServer(t, okHandler(ResultEvents, map[string]any{"events": []any{}}))
	result, err := client.QueryEvents(context.Background(), QueryEventsParams{
		TimeRange: TimeRange{Start: time.Now().Add(-time.Hour), End: time.Now()},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Type != ResultEvents {
		t.Errorf("type: got %q want %q", result.Type, ResultEvents)
	}
	if result.Backend != "haunter" {
		t.Errorf("backend: got %q want %q", result.Backend, "haunter")
	}
}

func TestListAlerts(t *testing.T) {
	_, client := newTestServer(t, okHandler(ResultAlerts, map[string]any{"alerts": []any{}}))
	result, err := client.ListAlerts(context.Background(), ListAlertsParams{})
	if err != nil {
		t.Fatal(err)
	}
	if result.Type != ResultAlerts {
		t.Errorf("type: got %q want %q", result.Type, ResultAlerts)
	}
}

func TestGetIncident(t *testing.T) {
	_, client := newTestServer(t, okHandler(ResultIncidents, map[string]any{"incident": nil}))
	result, err := client.GetIncident(context.Background(), "inc-123")
	if err != nil {
		t.Fatal(err)
	}
	if result.Type != ResultIncidents {
		t.Errorf("type: got %q want %q", result.Type, ResultIncidents)
	}
}

func TestCorrelateEvents(t *testing.T) {
	_, client := newTestServer(t, okHandler(ResultEvents, map[string]any{"correlations": []any{}}))
	result, err := client.CorrelateEvents(context.Background(), CorrelateEventsParams{
		TimeRange: TimeRange{Start: time.Now().Add(-time.Hour), End: time.Now()},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Type != ResultEvents {
		t.Errorf("type: got %q want %q", result.Type, ResultEvents)
	}
}

func TestLookupIOC(t *testing.T) {
	_, client := newTestServer(t, okHandler(ResultIOC, map[string]any{"matches": []any{}}))
	result, err := client.LookupIOC(context.Background(), "192.168.1.1")
	if err != nil {
		t.Fatal(err)
	}
	if result.Type != ResultIOC {
		t.Errorf("type: got %q want %q", result.Type, ResultIOC)
	}
}

func TestAssetRisk(t *testing.T) {
	_, client := newTestServer(t, okHandler(ResultAssets, map[string]any{"risk": "medium"}))
	result, err := client.AssetRisk(context.Background(), "asset-1")
	if err != nil {
		t.Fatal(err)
	}
	if result.Type != ResultAssets {
		t.Errorf("type: got %q want %q", result.Type, ResultAssets)
	}
}

func TestGetTimeline(t *testing.T) {
	_, client := newTestServer(t, okHandler(ResultEvents, map[string]any{"timeline": []any{}}))
	result, err := client.GetTimeline(context.Background(), "inc-1")
	if err != nil {
		t.Fatal(err)
	}
	if result.Type != ResultEvents {
		t.Errorf("type: got %q want %q", result.Type, ResultEvents)
	}
}

func TestListDetections(t *testing.T) {
	_, client := newTestServer(t, okHandler(ResultFindings, map[string]any{"detections": []any{}}))
	result, err := client.ListDetections(context.Background(), PaginationParams{PageSize: 10})
	if err != nil {
		t.Fatal(err)
	}
	if result.Type != ResultFindings {
		t.Errorf("type: got %q want %q", result.Type, ResultFindings)
	}
}

func TestDetectionCoverage(t *testing.T) {
	_, client := newTestServer(t, okHandler(ResultCoverage, map[string]any{"coverage": 0.76}))
	result, err := client.DetectionCoverage(context.Background(), PaginationParams{})
	if err != nil {
		t.Fatal(err)
	}
	if result.Type != ResultCoverage {
		t.Errorf("type: got %q want %q", result.Type, ResultCoverage)
	}
}

func TestHoneypotActivity(t *testing.T) {
	_, client := newTestServer(t, okHandler(ResultEvents, map[string]any{"events": []any{}}))
	result, err := client.HoneypotActivity(context.Background(), PaginationParams{})
	if err != nil {
		t.Fatal(err)
	}
	if result.Type != ResultEvents {
		t.Errorf("type: got %q want %q", result.Type, ResultEvents)
	}
}

func TestSearchFindings(t *testing.T) {
	_, client := newTestServer(t, okHandler(ResultFindings, map[string]any{"findings": []any{}}))
	result, err := client.SearchFindings(context.Background(), "ssrf", PaginationParams{})
	if err != nil {
		t.Fatal(err)
	}
	if result.Type != ResultFindings {
		t.Errorf("type: got %q want %q", result.Type, ResultFindings)
	}
}

func TestPurpleTeamReport(t *testing.T) {
	_, client := newTestServer(t, okHandler(ResultCoverage, map[string]any{"detected": 92, "total": 120}))
	result, err := client.PurpleTeamReport(context.Background(), "assessment-1")
	if err != nil {
		t.Fatal(err)
	}
	if result.Type != ResultCoverage {
		t.Errorf("type: got %q want %q", result.Type, ResultCoverage)
	}
}

func TestEngineHealth(t *testing.T) {
	_, client := newTestServer(t, okHandler(ResultHealth, map[string]any{"status": "ok"}))
	result, err := client.EngineHealth(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if result.Type != ResultHealth {
		t.Errorf("type: got %q want %q", result.Type, ResultHealth)
	}
}

func TestHealth(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/health/live" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.WriteHeader(200)
	}))
	defer srv.Close()
	client := NewClient(Config{BaseURL: srv.URL, Timeout: time.Second})
	if err := client.Health(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestHealthFailure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(503)
	}))
	defer srv.Close()
	client := NewClient(Config{BaseURL: srv.URL, Timeout: time.Second})
	if err := client.Health(context.Background()); err == nil {
		t.Fatal("expected error for 503")
	}
}

func TestAuthenticationHeader(t *testing.T) {
	var gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		okHandler(ResultHealth, nil)(w, r)
	}))
	defer srv.Close()
	client := NewClient(Config{BaseURL: srv.URL, APIKey: "secret-token", Timeout: time.Second})
	client.EngineHealth(context.Background())
	if gotAuth != "Bearer secret-token" {
		t.Errorf("Authorization: got %q want %q", gotAuth, "Bearer secret-token")
	}
}

func TestRequestIDHeader(t *testing.T) {
	var gotID string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotID = r.Header.Get("X-Request-Id")
		okHandler(ResultHealth, nil)(w, r)
	}))
	defer srv.Close()
	client := NewClient(Config{BaseURL: srv.URL, Timeout: time.Second})
	client.EngineHealth(context.Background())
	if gotID == "" {
		t.Error("expected X-Request-Id header")
	}
}

func TestError401(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(401)
	}))
	defer srv.Close()
	client := NewClient(Config{BaseURL: srv.URL, Timeout: time.Second, MaxRetries: 0})
	_, err := client.EngineHealth(context.Background())
	if err == nil {
		t.Fatal("expected error")
	}
	apiErr, ok := err.(*APIError)
	if !ok {
		t.Fatalf("expected APIError, got %T", err)
	}
	if apiErr.StatusCode != 401 {
		t.Errorf("status: got %d want 401", apiErr.StatusCode)
	}
	if apiErr.Retryable {
		t.Error("401 should not be retryable")
	}
}

func TestError403(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(403)
	}))
	defer srv.Close()
	client := NewClient(Config{BaseURL: srv.URL, Timeout: time.Second, MaxRetries: 0})
	_, err := client.EngineHealth(context.Background())
	apiErr := err.(*APIError)
	if apiErr.StatusCode != 403 {
		t.Errorf("status: got %d want 403", apiErr.StatusCode)
	}
}

func TestError404(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(404)
	}))
	defer srv.Close()
	client := NewClient(Config{BaseURL: srv.URL, Timeout: time.Second, MaxRetries: 0})
	_, err := client.EngineHealth(context.Background())
	apiErr := err.(*APIError)
	if apiErr.StatusCode != 404 || apiErr.Retryable {
		t.Errorf("unexpected: status=%d retryable=%v", apiErr.StatusCode, apiErr.Retryable)
	}
}

func TestError429Retryable(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.WriteHeader(429)
	}))
	defer srv.Close()
	client := NewClient(Config{BaseURL: srv.URL, Timeout: 5 * time.Second, MaxRetries: 2})
	_, err := client.EngineHealth(context.Background())
	if err == nil {
		t.Fatal("expected error")
	}
	got := atomic.LoadInt32(&calls)
	if got != 3 { // 1 initial + 2 retries
		t.Errorf("expected 3 calls, got %d", got)
	}
}

func TestError500Retryable(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&calls, 1)
		if n <= 2 {
			w.WriteHeader(500)
			return
		}
		okHandler(ResultHealth, nil)(w, r)
	}))
	defer srv.Close()
	client := NewClient(Config{BaseURL: srv.URL, Timeout: 5 * time.Second, MaxRetries: 2})
	result, err := client.EngineHealth(context.Background())
	if err != nil {
		t.Fatalf("expected success after retries, got: %v", err)
	}
	if result.Type != ResultHealth {
		t.Errorf("type: got %q want %q", result.Type, ResultHealth)
	}
}

func TestError400NotRetryable(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.WriteHeader(400)
		w.Write([]byte("bad request"))
	}))
	defer srv.Close()
	client := NewClient(Config{BaseURL: srv.URL, Timeout: time.Second, MaxRetries: 2})
	_, err := client.EngineHealth(context.Background())
	if err == nil {
		t.Fatal("expected error")
	}
	if got := atomic.LoadInt32(&calls); got != 1 {
		t.Errorf("400 should not retry, got %d calls", got)
	}
}

func TestCircuitBreakerTripsOnRepeatedFailure(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.WriteHeader(503)
	}))
	defer srv.Close()
	cfg := Config{BaseURL: srv.URL, Timeout: time.Second, MaxRetries: 0}
	client := NewClient(cfg, WithBreakerConfig(BreakerConfig{
		FailureThreshold: 2, FailureWindow: time.Minute, Cooldown: time.Hour,
	}))

	client.EngineHealth(context.Background())
	client.EngineHealth(context.Background())

	_, err := client.EngineHealth(context.Background())
	if err == nil {
		t.Fatal("expected circuit breaker error")
	}
	if !strings.Contains(err.Error(), "circuit breaker open") {
		t.Errorf("expected circuit breaker message, got: %v", err)
	}
}

func TestTimeoutContext(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(500 * time.Millisecond)
		okHandler(ResultHealth, nil)(w, r)
	}))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	client := NewClient(Config{BaseURL: srv.URL, Timeout: 5 * time.Second, MaxRetries: 0})
	_, err := client.EngineHealth(ctx)
	if err == nil {
		t.Fatal("expected timeout error")
	}
}

func TestToolCallEndpoint(t *testing.T) {
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		okHandler(ResultHealth, nil)(w, r)
	}))
	defer srv.Close()
	client := NewClient(Config{BaseURL: srv.URL, Timeout: time.Second})
	client.EngineHealth(context.Background())
	if gotPath != "/api/v1/tools/haunter_engine_health" {
		t.Errorf("path: got %q", gotPath)
	}
}
