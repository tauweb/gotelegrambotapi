package bot

import (
	"context"
	"errors"
	"sync"
	"time"

	api "github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/fsm"
	"github.com/tauweb/gotelegrambotapi/models"
	"github.com/tauweb/gotelegrambotapi/updates"
)

type askID struct {
	fsm.Key
	business string
}
type question struct {
	next    updates.Handler
	expires time.Time
	timer   *time.Timer
}
type dialogs struct {
	timeout  time.Duration
	sessions sync.Map
	active   sync.Map
}
type turn struct {
	next    *question
	entered bool
}

var turnKey = NewKey[*turn]()

type continuation func(Handler) updates.Handler

var resumeKey = NewKey[continuation]()

// routeHandler reuses the same middleware instances on subsequent answers.
func routeHandler(client *api.Client, h Handler, stack []Middleware) updates.Handler {
	current := NewKey[Handler]()
	wrapped := Chain(Bind(client, func(c *Context) error {
		fn, ok := current.Get(c)
		if !ok {
			return errors.New("bot: route middleware lost the handler context")
		}
		if t, ok := turnKey.Get(c); ok {
			t.entered = true
		}
		return fn(c)
	}), stack...)
	if wrapped == nil {
		return nil
	}
	var bind continuation
	bind = func(fn Handler) updates.Handler {
		return func(ctx context.Context, u *models.Update) error {
			return wrapped(current.With(resumeKey.With(ctx, bind), fn), u)
		}
	}
	return bind(h)
}

// Ask waits for this user's next non-command text in the same chat and topic.
// The continuation lives in memory. Use Conversation with fsm.File for persistence.
func (c *Context) Ask(prompt string, next Handler) error {
	t, ok := turnKey.Get(c)
	resume, bound := resumeKey.Get(c)
	if !ok || !bound || next == nil || t.next != nil {
		return errors.New("bot: Ask needs one continuation in an App message or callback")
	}
	if err := c.SendText(prompt); err != nil {
		return err
	}
	t.next = &question{next: resume(next)}
	return nil
}

func (d *dialogs) handle(ctx context.Context, u *models.Update, route updates.Handler, username string) error {
	k, ok := conversationKey(u)
	if !ok {
		return route(ctx, u)
	}
	m := (&Context{Update: u}).Message()
	if m == nil || m.SenderChat != nil && u.CallbackQuery == nil {
		return route(ctx, u)
	}
	id := askID{Key: k}
	if m.BusinessConnectionID != nil {
		id.business = *m.BusinessConnectionID
	}
	// Serialize prompt and answer delivery even with concurrent webhook requests.
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		done := make(chan struct{})
		v, busy := d.active.LoadOrStore(id, done)
		if !busy {
			defer close(done)
			defer d.active.Delete(id)
			break
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-v.(chan struct{}):
		}
	}
	t := new(turn)
	ctx = turnKey.With(ctx, t)
	value, _ := d.sessions.Load(id)
	prev, _ := value.(*question)
	if prev != nil && !time.Now().Before(prev.expires) {
		d.sessions.CompareAndDelete(id, prev)
		prev = nil
	}
	consume := false
	if prev != nil && u.Message != nil && u.Message.Text != nil {
		if Command("cancel", username)(u) {
			prev.timer.Stop()
			d.sessions.CompareAndDelete(id, prev)
			return nil
		}
		if _, cmd := ParseCommand(m); !cmd {
			route = prev.next
			consume = true
		}
	}
	if err := route(ctx, u); err != nil {
		return err
	}
	if prev != nil && (consume && t.entered || t.next != nil) {
		prev.timer.Stop()
		d.sessions.CompareAndDelete(id, prev)
	}
	if q := t.next; q != nil {
		q.expires = time.Now().Add(d.timeout)
		d.sessions.Store(id, q)
		q.timer = time.AfterFunc(d.timeout, func() { d.sessions.CompareAndDelete(id, q) })
	}
	return nil
}
