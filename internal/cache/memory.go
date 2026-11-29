package cache

import (
	"container/list"
	"sync"
	"time"
)

type entry struct {
	key       string
	value     []byte
	expiresAt time.Time
	negative  bool
	element   *list.Element
}

type Memory struct {
	mu      sync.RWMutex
	items   map[string]*entry
	order   *list.List
	maxSize int
	stopGC  chan struct{}
}

func NewMemory(maxSize int) *Memory {
	m := &Memory{
		items:   make(map[string]*entry, maxSize),
		order:   list.New(),
		maxSize: maxSize,
		stopGC:  make(chan struct{}),
	}
	go m.gc()
	return m
}

func (m *Memory) Get(key string) ([]byte, bool) {
	m.mu.RLock()
	e, ok := m.items[key]
	m.mu.RUnlock()
	if !ok || e.negative {
		return nil, false
	}
	if time.Now().After(e.expiresAt) {
		m.Delete(key)
		return nil, false
	}
	m.mu.Lock()
	m.order.MoveToFront(e.element)
	m.mu.Unlock()
	return e.value, true
}

func (m *Memory) Set(key string, value []byte, ttl time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.setLocked(key, value, ttl, false)
}

func (m *Memory) IsNegative(key string) bool {
	m.mu.RLock()
	e, ok := m.items[key]
	m.mu.RUnlock()
	if !ok || !e.negative {
		return false
	}
	if time.Now().After(e.expiresAt) {
		m.Delete(key)
		return false
	}
	return true
}

func (m *Memory) SetNegative(key string, ttl time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.setLocked(key, nil, ttl, true)
}

func (m *Memory) Delete(key string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if e, ok := m.items[key]; ok {
		m.order.Remove(e.element)
		delete(m.items, key)
	}
}

func (m *Memory) Len() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.items)
}

func (m *Memory) Close() {
	close(m.stopGC)
}

func (m *Memory) setLocked(key string, value []byte, ttl time.Duration, negative bool) {
	if e, ok := m.items[key]; ok {
		e.value = value
		e.expiresAt = time.Now().Add(ttl)
		e.negative = negative
		m.order.MoveToFront(e.element)
		return
	}
	for len(m.items) >= m.maxSize {
		m.evictOldest()
	}
	e := &entry{
		key:       key,
		value:     value,
		expiresAt: time.Now().Add(ttl),
		negative:  negative,
	}
	e.element = m.order.PushFront(e)
	m.items[key] = e
}

func (m *Memory) evictOldest() {
	back := m.order.Back()
	if back == nil {
		return
	}
	e := back.Value.(*entry)
	m.order.Remove(back)
	delete(m.items, e.key)
}

func (m *Memory) gc() {
	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-m.stopGC:
			return
		case <-ticker.C:
			m.sweep()
		}
	}
}

func (m *Memory) sweep() {
	now := time.Now()
	m.mu.Lock()
	defer m.mu.Unlock()
	for key, e := range m.items {
		if now.After(e.expiresAt) {
			m.order.Remove(e.element)
			delete(m.items, key)
		}
	}
}
