package bot

import (
	"errors"
	"strings"

	"github.com/tauweb/gotelegrambotapi/models"
	"github.com/tauweb/gotelegrambotapi/updates"
)

// ReplyButton matches typed text too. Use separate authorization middleware.
func (g *RouteGroup) ReplyButton(b *models.KeyboardButton, h Handler, m ...Middleware) {
	if b == nil || strings.TrimSpace(b.Text) == "" || b.RequestChat != nil || b.RequestContact != nil || b.RequestLocation != nil || b.RequestManagedBot != nil || b.RequestPoll != nil || b.RequestUsers != nil || b.WebApp != nil {
		g.app.err = errors.New("bot: expected a text reply button")
		return
	}
	g.Group(m...).add("reply:"+b.Text, nil, h)
}

type dispatchState struct {
	app      *App
	commands map[string]updates.Handler
	active   bool
}

var dispatchKey = NewKey[*dispatchState]()

// Trigger runs a named command inside an existing App handler, preserving
// the original update. Target middleware runs, global middleware is not repeated.
func (a *App) Trigger(name string, c *Context) error {
	if c == nil || c.Context == nil {
		return errors.New("bot: missing trigger context")
	}
	state, ok := dispatchKey.Get(c)
	if !ok || state.app != a || state.active {
		return errors.New("bot: invalid or nested trigger")
	}
	h := state.commands[name]
	if h == nil {
		return errors.New("bot: unknown command")
	}
	nested := *state
	nested.active = true
	return h(dispatchKey.With(c.Context, &nested), c.Update)
}
