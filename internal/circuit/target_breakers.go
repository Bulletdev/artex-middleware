package circuit

import (
	"sync"
	"time"
)

type TargetBreakers struct {
	breakers  sync.Map
	threshold int
	timeout   time.Duration
	cooldown  time.Duration
}

func NewTargetBreakers(threshold int, timeout, cooldown time.Duration) *TargetBreakers {
	return &TargetBreakers{
		threshold: threshold,
		timeout:   timeout,
		cooldown:  cooldown,
	}
}

func (tb *TargetBreakers) Get(targetHost, group string) *Breaker {
	key := targetHost + ":" + group
	if v, ok := tb.breakers.Load(key); ok {
		return v.(*Breaker)
	}
	b := NewBreaker(tb.threshold, tb.timeout, tb.cooldown)
	actual, _ := tb.breakers.LoadOrStore(key, b)
	return actual.(*Breaker)
}

func (tb *TargetBreakers) States() map[string]string {
	result := make(map[string]string)
	tb.breakers.Range(func(key, value any) bool {
		b := value.(*Breaker)
		result[key.(string)] = b.State()
		return true
	})
	return result
}

func (tb *TargetBreakers) Allow(key string) bool {
	if v, ok := tb.breakers.Load(key); ok {
		return v.(*Breaker).Allow()
	}
	return true
}

func (tb *TargetBreakers) RecordSuccess(key string) {
	if v, ok := tb.breakers.Load(key); ok {
		v.(*Breaker).RecordSuccess()
	}
}

func (tb *TargetBreakers) RecordFailure(key string) {
	b := tb.getOrCreate(key)
	b.RecordFailure()
}

func (tb *TargetBreakers) getOrCreate(key string) *Breaker {
	if v, ok := tb.breakers.Load(key); ok {
		return v.(*Breaker)
	}
	b := NewBreaker(tb.threshold, tb.timeout, tb.cooldown)
	actual, _ := tb.breakers.LoadOrStore(key, b)
	return actual.(*Breaker)
}

