package bot

import (
	"context"
	"encoding/base64"
	"errors"
	"strconv"
	"strings"

	"github.com/tauweb/gotelegrambotapi/models"
)

// Message returns the accessible source or callback message.
func (c *Context) Message() *models.Message { return c.message() }
func (c *Context) Sender() *models.User     { return sender(c.Update) }
func (c *Context) Chat() *models.Chat       { return messageChat(c.Update) }
func (c *Context) Callback() *models.CallbackQuery {
	if c.Update == nil {
		return nil
	}
	return c.Update.CallbackQuery
}
func (c *Context) Data() string {
	if q := c.Callback(); q != nil && q.Data != nil {
		return *q.Data
	}
	return ""
}
func (c *Context) Payment() *models.SuccessfulPayment {
	if m := c.Message(); m != nil {
		return m.SuccessfulPayment
	}
	return nil
}
func (c *Context) ThreadID() int64 {
	if m := c.Message(); m != nil && m.MessageThreadID != nil {
		return *m.MessageThreadID
	}
	return 0
}

// Text returns message text or its media caption.
func (c *Context) Text() string {
	if m := c.Message(); m != nil {
		if m.Text != nil {
			return *m.Text
		}
		if m.Caption != nil {
			return *m.Caption
		}
	}
	return ""
}

// Entities corresponds to Text.
func (c *Context) Entities() []*models.MessageEntity {
	if m := c.Message(); m != nil {
		e := m.Entities
		if m.Text == nil {
			e = m.CaptionEntities
		}
		if e != nil {
			return *e
		}
	}
	return nil
}

// Args splits command arguments on whitespace or callback data after the first colon.
func (c *Context) Args() []string {
	if c.Callback() != nil {
		_, tail, ok := strings.Cut(c.Data(), ":")
		if !ok {
			return nil
		}
		return strings.Split(tail, ":")
	}
	cmd, ok := ParseCommand(c.Message())
	if !ok {
		return nil
	}
	return strings.Fields(cmd.Args)
}
func (c *Context) Arg(i int) (string, error) {
	args := c.Args()
	if i < 0 || i >= len(args) {
		return "", errors.New("bot: missing argument")
	}
	return args[i], nil
}

// Key identifies a typed value scoped to an update. Use NewKey for distinct keys.
type Key[T any] struct{ marker byte }

func NewKey[T any]() *Key[T]                                    { return &Key[T]{} }
func (k *Key[T]) With(ctx context.Context, v T) context.Context { return context.WithValue(ctx, k, v) }
func (k *Key[T]) Set(c *Context, v T)                           { c.Context = k.With(c.Context, v) }
func (k *Key[T]) Get(ctx context.Context) (T, bool)             { v, ok := ctx.Value(k).(T); return v, ok }
func (c *Context) ArgInt64(i int) (int64, error) {
	s, err := c.Arg(i)
	if err != nil {
		var zero int64
		return zero, err
	}
	return strconv.ParseInt(s, 10, 64)
}
func (c *Context) ArgInt(i int) (int, error) {
	s, err := c.Arg(i)
	if err != nil {
		var zero int
		return zero, err
	}
	return strconv.Atoi(s)
}
func (c *Context) ArgUint64(i int) (uint64, error) {
	s, err := c.Arg(i)
	if err != nil {
		var zero uint64
		return zero, err
	}
	return strconv.ParseUint(s, 10, 64)
}
func (c *Context) ArgBool(i int) (bool, error) {
	s, err := c.Arg(i)
	if err != nil {
		var zero bool
		return zero, err
	}
	return strconv.ParseBool(s)
}

func (c *Context) Action() string  { id, _, _ := strings.Cut(c.Data(), ":"); return id }
func (c *Context) Payload() string { _, payload, _ := strings.Cut(c.Data(), ":"); return payload }
func (c *Context) ArgDecoded(i int) (string, error) {
	s, err := c.Arg(i)
	if err != nil {
		return "", err
	}
	data, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return "", err
	}
	return string(data), nil
}
