package haunter

import (
	"encoding/json"
	"testing"
	"time"
)

func TestResultTypesValid(t *testing.T) {
	valid := []ResultType{
		ResultFindings, ResultEvents, ResultAlerts, ResultIncidents,
		ResultCoverage, ResultAssets, ResultHealth, ResultIOC,
	}
	for _, rt := range valid {
		if !rt.Valid() {
			t.Errorf("expected %q to be valid", rt)
		}
	}
	if ResultType("unknown").Valid() {
		t.Error("expected unknown to be invalid")
	}
}

func roundTripResult(t *testing.T, original BackendResult) BackendResult {
	t.Helper()
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var decoded BackendResult
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	return decoded
}

func TestBackendResultRoundTrip(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	original := BackendResult{
		SchemaVersion: "1.0",
		Backend:       "haunter",
		Type:          ResultEvents,
		RequestID:     "req-123",
		Data:          json.RawMessage(`{"events":[]}`),
		Metadata: ResultMetadata{
			DurationMs: 42,
			FromCache:  true,
			ObservedAt: now,
			NextCursor: "cursor-abc",
		},
	}
	decoded := roundTripResult(t, original)

	t.Run("top-level fields", func(t *testing.T) {
		if decoded.SchemaVersion != original.SchemaVersion {
			t.Errorf("schema_version: got %q want %q", decoded.SchemaVersion, original.SchemaVersion)
		}
		if decoded.Backend != original.Backend {
			t.Errorf("backend: got %q want %q", decoded.Backend, original.Backend)
		}
		if decoded.Type != original.Type {
			t.Errorf("type: got %q want %q", decoded.Type, original.Type)
		}
		if decoded.RequestID != original.RequestID {
			t.Errorf("request_id: got %q want %q", decoded.RequestID, original.RequestID)
		}
		if string(decoded.Data) != string(original.Data) {
			t.Errorf("data: got %q want %q", decoded.Data, original.Data)
		}
	})

	t.Run("metadata fields", func(t *testing.T) {
		if decoded.Metadata.DurationMs != 42 {
			t.Errorf("duration_ms: got %d want 42", decoded.Metadata.DurationMs)
		}
		if !decoded.Metadata.FromCache {
			t.Error("from_cache: expected true")
		}
		if !decoded.Metadata.ObservedAt.Equal(now) {
			t.Errorf("observed_at: got %v want %v", decoded.Metadata.ObservedAt, now)
		}
		if decoded.Metadata.NextCursor != "cursor-abc" {
			t.Errorf("next_cursor: got %q want %q", decoded.Metadata.NextCursor, "cursor-abc")
		}
	})
}

func TestBackendResultOmitsEmptyCursor(t *testing.T) {
	r := BackendResult{
		Metadata: ResultMetadata{ObservedAt: time.Now()},
	}
	data, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	json.Unmarshal(data, &m)
	meta := m["metadata"].(map[string]any)
	if _, ok := meta["next_cursor"]; ok {
		t.Error("expected next_cursor to be omitted when empty")
	}
}
