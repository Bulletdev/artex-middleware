package mcp

import (
	"crypto/rand"
	"fmt"
	"sync"
	"sync/atomic"
)

type SessionManager struct {
	sessions sync.Map
	count    atomic.Int64
}

func NewSessionManager() *SessionManager {
	return &SessionManager{}
}

func (sm *SessionManager) Create() string {
	id := generateSessionID()
	sm.sessions.Store(id, struct{}{})
	sm.count.Add(1)
	return id
}

func (sm *SessionManager) Validate(sessionID string) bool {
	_, ok := sm.sessions.Load(sessionID)
	return ok
}

func (sm *SessionManager) Close(sessionID string) {
	if _, loaded := sm.sessions.LoadAndDelete(sessionID); loaded {
		sm.count.Add(-1)
	}
}

func (sm *SessionManager) Count() int {
	return int(sm.count.Load())
}

func generateSessionID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
