package bot

import (
	"github.com/tauweb/gotelegrambotapi/models"
	"sync"
	"time"
)

type albumKey struct {
	chat            int64
	group, business string
}
type album struct {
	messages []*models.Message
	last     time.Time
}

// Albums collects messages until callers drain inactive groups.
type Albums struct {
	mu     sync.Mutex
	groups map[albumKey]*album
}

func (a *Albums) Add(m *models.Message) bool {
	if m == nil || m.Chat == nil || m.MediaGroupID == nil || *m.MediaGroupID == "" {
		return false
	}
	k := albumKey{chat: m.Chat.ID, group: *m.MediaGroupID}
	if m.BusinessConnectionID != nil {
		k.business = *m.BusinessConnectionID
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.groups == nil {
		a.groups = map[albumKey]*album{}
	}
	g := a.groups[k]
	if g == nil {
		g = &album{}
		a.groups[k] = g
	}
	for _, v := range g.messages {
		if v.MessageID == m.MessageID {
			return true
		}
	}
	g.messages = append(g.messages, m)
	g.last = time.Now()
	return true
}

// Drain returns groups idle for at least quiet. Zero flushes all groups.
func (a *Albums) Drain(quiet time.Duration) [][]*models.Message {
	a.mu.Lock()
	defer a.mu.Unlock()
	var out [][]*models.Message
	for k, g := range a.groups {
		if time.Since(g.last) >= quiet {
			out = append(out, g.messages)
			delete(a.groups, k)
		}
	}
	return out
}
