package haunter

import (
	"testing"
	"time"
)

func TestBreakerStartsClosed(t *testing.T) {
	b := newBreaker(DefaultBreakerConfig)
	if b.State() != BreakerClosed {
		t.Fatalf("expected closed, got %s", b.State())
	}
	if !b.Allow() {
		t.Fatal("closed breaker should allow")
	}
}

func TestBreakerOpensAfterThreshold(t *testing.T) {
	cfg := BreakerConfig{FailureThreshold: 2, FailureWindow: time.Minute, Cooldown: time.Hour}
	b := newBreaker(cfg)

	b.RecordFailure()
	if b.State() != BreakerClosed {
		t.Fatal("should still be closed after 1 failure")
	}

	b.RecordFailure()
	if b.State() != BreakerOpen {
		t.Fatalf("expected open after 2 failures, got %s", b.State())
	}
	if b.Allow() {
		t.Fatal("open breaker should not allow")
	}
}

func TestBreakerTransitionsToHalfOpen(t *testing.T) {
	cfg := BreakerConfig{FailureThreshold: 1, FailureWindow: time.Minute, Cooldown: 10 * time.Millisecond}
	b := newBreaker(cfg)

	b.RecordFailure()
	if b.State() != BreakerOpen {
		t.Fatal("expected open")
	}

	time.Sleep(15 * time.Millisecond)
	if b.State() != BreakerHalfOpen {
		t.Fatalf("expected half_open after cooldown, got %s", b.State())
	}
	if !b.Allow() {
		t.Fatal("half-open breaker should allow one probe")
	}
}

func TestBreakerResetsOnSuccess(t *testing.T) {
	cfg := BreakerConfig{FailureThreshold: 1, FailureWindow: time.Minute, Cooldown: 10 * time.Millisecond}
	b := newBreaker(cfg)

	b.RecordFailure()
	time.Sleep(15 * time.Millisecond)
	b.Allow()
	b.RecordSuccess()

	if b.State() != BreakerClosed {
		t.Fatalf("expected closed after success, got %s", b.State())
	}
}

func TestBreakerReopensOnHalfOpenFailure(t *testing.T) {
	cfg := BreakerConfig{FailureThreshold: 1, FailureWindow: time.Minute, Cooldown: 10 * time.Millisecond}
	b := newBreaker(cfg)

	b.RecordFailure()
	time.Sleep(15 * time.Millisecond)
	b.Allow()
	b.RecordFailure()

	if b.State() != BreakerOpen {
		t.Fatalf("expected open after half-open failure, got %s", b.State())
	}
}

func TestBreakerRegistryIsolation(t *testing.T) {
	reg := NewBreakerRegistry(BreakerConfig{FailureThreshold: 1, FailureWindow: time.Minute, Cooldown: time.Hour})

	reg.RecordFailure("host-a", GroupEvents)
	if reg.State("host-a", GroupEvents) != BreakerOpen {
		t.Fatal("host-a:events should be open")
	}
	if reg.State("host-a", GroupAlerts) != BreakerClosed {
		t.Fatal("host-a:alerts should be closed")
	}
	if reg.State("host-b", GroupEvents) != BreakerClosed {
		t.Fatal("host-b:events should be closed")
	}
}

func TestBreakerOldFailuresExpire(t *testing.T) {
	cfg := BreakerConfig{FailureThreshold: 3, FailureWindow: 20 * time.Millisecond, Cooldown: time.Hour}
	b := newBreaker(cfg)

	b.RecordFailure()
	b.RecordFailure()
	time.Sleep(25 * time.Millisecond)
	b.RecordFailure()

	if b.State() != BreakerClosed {
		t.Fatal("old failures should have expired, breaker should be closed")
	}
}

func TestBreakerStateString(t *testing.T) {
	cases := []struct {
		state BreakerState
		want  string
	}{
		{BreakerClosed, "closed"},
		{BreakerOpen, "open"},
		{BreakerHalfOpen, "half_open"},
		{BreakerState(99), "unknown"},
	}
	for _, tc := range cases {
		if got := tc.state.String(); got != tc.want {
			t.Errorf("State(%d).String() = %q, want %q", tc.state, got, tc.want)
		}
	}
}
