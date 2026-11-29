package circuit

import (
	"sync"
	"time"
)

type State int

const (
	Closed   State = iota
	Open
	HalfOpen
)

type Breaker struct {
	mu           sync.Mutex
	state        State
	failureCount int
	threshold    int
	timeout      time.Duration
	cooldown     time.Duration
	lastFailure  time.Time
	windowStart  time.Time
}

func NewBreaker(threshold int, timeout, cooldown time.Duration) *Breaker {
	return &Breaker{
		state:     Closed,
		threshold: threshold,
		timeout:   timeout,
		cooldown:  cooldown,
	}
}

func (b *Breaker) Allow() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	switch b.state {
	case Closed:
		return true
	case Open:
		if time.Since(b.lastFailure) >= b.cooldown {
			b.state = HalfOpen
			return true
		}
		return false
	case HalfOpen:
		return true
	}
	return false
}

func (b *Breaker) RecordSuccess() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.state = Closed
	b.failureCount = 0
	b.windowStart = time.Time{}
}

func (b *Breaker) RecordFailure() {
	b.mu.Lock()
	defer b.mu.Unlock()
	now := time.Now()
	if b.windowStart.IsZero() || now.Sub(b.windowStart) > b.timeout {
		b.failureCount = 0
		b.windowStart = now
	}
	b.failureCount++
	b.lastFailure = now
	if b.failureCount >= b.threshold {
		b.state = Open
	}
}

func (b *Breaker) State() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.state == Open && time.Since(b.lastFailure) >= b.cooldown {
		b.state = HalfOpen
	}
	switch b.state {
	case Closed:
		return "closed"
	case Open:
		return "open"
	case HalfOpen:
		return "half_open"
	}
	return "unknown"
}
