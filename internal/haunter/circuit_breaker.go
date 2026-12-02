package haunter

import (
	"fmt"
	"sync"
	"time"
)

type BreakerState int

const (
	BreakerClosed BreakerState = iota
	BreakerOpen
	BreakerHalfOpen
)

func (s BreakerState) String() string {
	switch s {
	case BreakerClosed:
		return "closed"
	case BreakerOpen:
		return "open"
	case BreakerHalfOpen:
		return "half_open"
	default:
		return "unknown"
	}
}

type BreakerConfig struct {
	FailureThreshold int
	FailureWindow    time.Duration
	Cooldown         time.Duration
}

var DefaultBreakerConfig = BreakerConfig{
	FailureThreshold: 3,
	FailureWindow:    60 * time.Second,
	Cooldown:         30 * time.Second,
}

type breaker struct {
	mu        sync.Mutex
	state     BreakerState
	failures  []time.Time
	openedAt  time.Time
	config    BreakerConfig
}

func newBreaker(cfg BreakerConfig) *breaker {
	return &breaker{state: BreakerClosed, config: cfg}
}

func (b *breaker) Allow() bool {
	b.mu.Lock()
	defer b.mu.Unlock()

	now := time.Now()
	switch b.state {
	case BreakerClosed:
		return true
	case BreakerOpen:
		if now.Sub(b.openedAt) >= b.config.Cooldown {
			b.state = BreakerHalfOpen
			return true
		}
		return false
	case BreakerHalfOpen:
		return true
	}
	return false
}

func (b *breaker) RecordSuccess() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.state = BreakerClosed
	b.failures = b.failures[:0]
}

func (b *breaker) RecordFailure() {
	b.mu.Lock()
	defer b.mu.Unlock()

	now := time.Now()
	if b.state == BreakerHalfOpen {
		b.state = BreakerOpen
		b.openedAt = now
		return
	}

	cutoff := now.Add(-b.config.FailureWindow)
	recent := b.failures[:0]
	for _, t := range b.failures {
		if t.After(cutoff) {
			recent = append(recent, t)
		}
	}
	recent = append(recent, now)
	b.failures = recent

	if len(b.failures) >= b.config.FailureThreshold {
		b.state = BreakerOpen
		b.openedAt = now
	}
}

func (b *breaker) State() BreakerState {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.state == BreakerOpen && time.Since(b.openedAt) >= b.config.Cooldown {
		b.state = BreakerHalfOpen
	}
	return b.state
}

type BreakerGroup string

const (
	GroupEvents      BreakerGroup = "events"
	GroupAlerts      BreakerGroup = "alerts"
	GroupIncidents   BreakerGroup = "incidents"
	GroupCorrelation BreakerGroup = "correlation"
	GroupIOC         BreakerGroup = "ioc"
	GroupAssets      BreakerGroup = "assets"
	GroupDetections  BreakerGroup = "detections"
	GroupCoverage    BreakerGroup = "coverage"
	GroupDeception   BreakerGroup = "deception"
	GroupFindings    BreakerGroup = "findings"
	GroupHealth      BreakerGroup = "health"
)

var toolBreakerGroup = map[string]BreakerGroup{
	"haunter_query_events":       GroupEvents,
	"haunter_list_alerts":        GroupAlerts,
	"haunter_get_incident":       GroupIncidents,
	"haunter_correlate_events":   GroupCorrelation,
	"haunter_lookup_ioc":         GroupIOC,
	"haunter_asset_risk":         GroupAssets,
	"haunter_get_timeline":       GroupIncidents,
	"haunter_list_detections":    GroupDetections,
	"haunter_detection_coverage": GroupCoverage,
	"haunter_honeypot_activity":  GroupDeception,
	"haunter_search_findings":    GroupFindings,
	"haunter_purple_team_report": GroupCoverage,
	"haunter_engine_health":      GroupHealth,
}

func ToolBreakerGroup(tool string) BreakerGroup {
	if g, ok := toolBreakerGroup[tool]; ok {
		return g
	}
	return GroupHealth
}

type BreakerRegistry struct {
	mu       sync.Mutex
	breakers map[string]*breaker
	config   BreakerConfig
}

func NewBreakerRegistry(cfg BreakerConfig) *BreakerRegistry {
	return &BreakerRegistry{
		breakers: make(map[string]*breaker),
		config:   cfg,
	}
}

func (r *BreakerRegistry) key(host string, group BreakerGroup) string {
	return fmt.Sprintf("haunter:%s:%s", host, group)
}

func (r *BreakerRegistry) get(host string, group BreakerGroup) *breaker {
	k := r.key(host, group)
	r.mu.Lock()
	defer r.mu.Unlock()
	b, ok := r.breakers[k]
	if !ok {
		b = newBreaker(r.config)
		r.breakers[k] = b
	}
	return b
}

func (r *BreakerRegistry) Allow(host string, group BreakerGroup) bool {
	return r.get(host, group).Allow()
}

func (r *BreakerRegistry) RecordSuccess(host string, group BreakerGroup) {
	r.get(host, group).RecordSuccess()
}

func (r *BreakerRegistry) RecordFailure(host string, group BreakerGroup) {
	r.get(host, group).RecordFailure()
}

func (r *BreakerRegistry) State(host string, group BreakerGroup) BreakerState {
	return r.get(host, group).State()
}
