// Package fsm stores per-user conversation steps in memory.
package fsm

import "sync"

type Key struct{ ChatID, UserID, ThreadID int64 }

// Memory is ready to use. Empty state means no session.
type Memory struct {
	mu     sync.Mutex
	states map[Key]string
}

func (m *Memory) State(k Key) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.states[k]
}

// Transition atomically changes the expected state. Use next="" to finish.
func (m *Memory) Transition(k Key, expected, next string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.states[k] != expected {
		return false
	}
	if next == "" {
		delete(m.states, k)
		return true
	}
	if m.states == nil {
		m.states = make(map[Key]string)
	}
	m.states[k] = next
	return true
}
