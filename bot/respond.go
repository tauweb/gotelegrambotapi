package bot

import (
	"context"
	"sync"

	"github.com/tauweb/gotelegrambotapi/models"
	"github.com/tauweb/gotelegrambotapi/updates"
)

type responseState struct {
	once sync.Once
	err  error
}

var responseKey = NewKey[*responseState]()

// AutoRespond acknowledges callbacks handled by Bind or App. An explicit
// Answer, Alert or Ack takes precedence. Call Ack early before slow work.
func AutoRespond() Middleware {
	return func(next updates.Handler) updates.Handler {
		return func(ctx context.Context, u *models.Update) error {
			if u != nil && u.CallbackQuery != nil {
				if _, ok := responseKey.Get(ctx); !ok {
					ctx = responseKey.With(ctx, &responseState{})
				}
			}
			return next(ctx, u)
		}
	}
}
func (c *Context) Ack() error              { return c.Answer("") }
func (c *Context) Alert(text string) error { return c.respond(text, true) }
func (c *Context) respond(text string, alert bool) error {
	send := func() error { return c.Client.AnswerCallback(c.Context, c.Callback(), text, alert) }
	if state, ok := responseKey.Get(c); ok {
		state.once.Do(func() { state.err = send() })
		return state.err
	}
	return send()
}
