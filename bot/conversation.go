package bot

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"sync"

	"github.com/tauweb/gotelegrambotapi/fsm"
	"github.com/tauweb/gotelegrambotapi/models"
	"github.com/tauweb/gotelegrambotapi/updates"
)

// Step returns the name of the next step, or "" to finish.
// Returning an error keeps the previous step.
type Step func(context.Context, *models.Update) (string, error)

// Conversation handles new messages and message callbacks. Use a dedicated
// store per conversation and bot. Start also restarts an active session.
type Conversation struct {
	Store    fsm.Store
	Start    Filter
	Begin    Step
	Cancel   Filter
	OnCancel updates.Handler
	Steps    map[string]Step
	// Key overrides the default chat, user and topic grouping.
	Key func(*models.Update) (fsm.Key, bool)
}

var ErrStateConflict = errors.New("bot: conversation state changed concurrently")

func conversationKey(u *models.Update) (fsm.Key, bool) {
	if u == nil {
		return fsm.Key{}, false
	}
	m := u.Message
	if q := u.CallbackQuery; q != nil && q.Message != nil {
		m, _ = q.Message.Variant().(*models.Message)
	}
	user := sender(u)
	if m == nil || m.Chat == nil || m.Chat.ID == 0 || user == nil || user.ID == 0 {
		return fsm.Key{}, false
	}
	k := fsm.Key{ChatID: m.Chat.ID, UserID: user.ID}
	if m.DirectMessagesTopic != nil {
		k.ThreadID = m.DirectMessagesTopic.TopicID
	} else if m.MessageThreadID != nil {
		k.ThreadID = *m.MessageThreadID
	}
	return k, true
}

// Handler delegates unrelated updates to fallback. Share the returned
// handler across requests so each session runs one step at a time.
func (c Conversation) Handler(fallback updates.Handler) (updates.Handler, error) {
	if c.Store == nil || c.Start == nil || c.Begin == nil || len(c.Steps) == 0 || c.Cancel == nil && c.OnCancel != nil {
		return nil, errors.New("bot: incomplete conversation")
	}
	c.Steps = maps.Clone(c.Steps)
	for name, step := range c.Steps {
		if name == "" || step == nil {
			return nil, errors.New("bot: invalid conversation step")
		}
	}
	if c.Key == nil {
		c.Key = conversationKey
	}
	var active sync.Map
	return func(ctx context.Context, u *models.Update) error {
		if k, ok := c.Key(u); ok {
			for {
				if err := ctx.Err(); err != nil {
					return err
				}
				done := make(chan struct{})
				v, busy := active.LoadOrStore(k, done)
				if busy {
					select {
					case <-ctx.Done():
						return ctx.Err()
					case <-v.(chan struct{}):
						continue
					}
				}
				handled, err := func() (bool, error) {
					defer close(done)
					defer active.Delete(k)
					return c.advance(ctx, k, u)
				}()
				if handled || err != nil {
					return err
				}
				break
			}
		}
		if fallback != nil {
			return fallback(ctx, u)
		}
		return nil
	}, nil
}

func (c Conversation) advance(ctx context.Context, k fsm.Key, u *models.Update) (bool, error) {
	current, err := c.Store.Load(k)
	if err != nil {
		return true, err
	}
	var next string
	switch {
	case current != "" && c.Cancel != nil && c.Cancel(u):
		if c.OnCancel != nil {
			err = c.OnCancel(ctx, u)
		}
	case c.Start(u):
		next, err = c.Begin(ctx, u)
	case current == "":
		return false, nil
	default:
		step, ok := c.Steps[current]
		if !ok {
			return true, fmt.Errorf("bot: unknown stored step %q", current)
		}
		next, err = step(ctx, u)
	}
	if err != nil {
		return true, err
	}
	if next != "" && c.Steps[next] == nil {
		return true, fmt.Errorf("bot: unknown next step %q", next)
	}
	if next == current {
		return true, nil
	}
	ok, err := c.Store.CompareAndSwap(k, current, next)
	if err != nil {
		return true, err
	}
	if !ok {
		return true, ErrStateConflict
	}
	return true, nil
}
