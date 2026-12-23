package bot

import (
	"context"
	"errors"
	"time"

	"github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/models"
	"github.com/tauweb/gotelegrambotapi/updates"
)

type Context struct {
	context.Context
	Client *gotelegrambotapi.Client
	Update *models.Update
}

func Bind(client *gotelegrambotapi.Client, fn func(*Context) error) updates.Handler {
	return func(ctx context.Context, u *models.Update) error {
		if client == nil || fn == nil || u == nil {
			return errors.New("bot: invalid context handler")
		}
		c := &Context{ctx, client, u}
		err := fn(c)
		state, _ := dispatchKey.Get(ctx)
		if _, ok := responseKey.Get(ctx); ok && u.CallbackQuery != nil && (state == nil || !state.active) {
			if ackErr := c.Ack(); err == nil {
				return ackErr
			}
		}
		return err
	}
}

func (c *Context) message() *models.Message {
	if c.Update == nil {
		return nil
	}
	if q := c.Update.CallbackQuery; q != nil && q.Message != nil {
		m, _ := q.Message.Variant().(*models.Message)
		return m
	}
	return sourceMessage(c.Update)
}

// Typing sends a single typing indicator.
func (c *Context) Typing() error {
	return c.Client.SendTyping(c.Context, c.message())
}

// KeepTyping blocks until cancellation or a send error. Cancel before sending the reply.
func (c *Context) KeepTyping(ctx context.Context) error {
	return c.keepTyping(ctx, 4*time.Second)
}

func (c *Context) keepTyping(ctx context.Context, interval time.Duration) error {
	msg := c.message()
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := c.Client.SendTyping(ctx, msg); err != nil {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(interval):
		}
	}
}

// SendText sends text in the current chat and topic.
func (c *Context) SendText(text string) error {
	return c.Send(Message(text))
}

func (c *Context) Reply(text string) error {
	_, err := c.Client.ReplyText(c.Context, c.message(), text)
	return err
}

// ReplyHTML replies using HTML markup.
func (c *Context) ReplyHTML(text string) error { return c.formatted(text, models.ParseModeHTML, true) }

// ReplyMarkdownV2 replies using MarkdownV2 markup.
func (c *Context) ReplyMarkdownV2(text string) error {
	return c.formatted(text, models.ParseModeMarkdownV2, true)
}

// SendHTML sends HTML to the current topic.
func (c *Context) SendHTML(text string) error { return c.formatted(text, models.ParseModeHTML, false) }

// SendMarkdownV2 sends MarkdownV2 to the current topic.
func (c *Context) SendMarkdownV2(text string) error {
	return c.formatted(text, models.ParseModeMarkdownV2, false)
}

func (c *Context) formatted(text string, mode models.ParseMode, reply bool) error {
	var p *gotelegrambotapi.SendMessageParams
	var err error
	if reply {
		p, err = gotelegrambotapi.ReplyTo(c.message(), text)
	} else {
		p, err = c.messageParams(Message(text))
	}
	if err != nil {
		return err
	}
	p.ParseMode = &mode
	_, err = c.Client.SendMessage(c.Context, p)
	return err
}

// LanguageCode returns the sender's Telegram language tag or an empty string.
func (c *Context) LanguageCode() string {
	if user := sender(c.Update); user != nil && user.LanguageCode != nil {
		return *user.LanguageCode
	}
	return ""
}

// Edit edits the message associated with a callback.
func (c *Context) Edit(text string) error {
	_, err := c.Client.EditCallbackText(c.Context, c.Update.CallbackQuery, text, nil)
	return err
}
func (c *Context) Answer(text string) error {
	return c.respond(text, false)
}

// Send splits long text into sequential messages. Only the first replies
// to the target, and only the last carries the keyboard.
func (c *Context) Send(b *MessageBuilder) error {
	p, err := c.messageParams(b)
	if err != nil {
		return err
	}
	return c.sendParts(p)
}

func (c *Context) messageParams(b *MessageBuilder) (*gotelegrambotapi.SendMessageParams, error) {
	chat := messageChat(c.Update)
	if chat == nil || chat.ID == 0 || b == nil {
		return nil, errors.New("bot: missing chat or message")
	}
	p := b.Build(models.NumericChatID(chat.ID))
	if m := c.message(); m != nil {
		p.BusinessConnectionID = m.BusinessConnectionID
		if m.DirectMessagesTopic != nil {
			p.DirectMessagesTopicID = &m.DirectMessagesTopic.TopicID
		} else {
			p.MessageThreadID = m.MessageThreadID
		}
	}
	return p, nil
}

type MessageBuilder struct {
	body                       models.EntityBuilder
	markup                     *models.ReplyMarkup
	silent, protect, noPreview bool
	replyTo                    *int64
}

// NewLine appends one line break.
func (b *MessageBuilder) NewLine() *MessageBuilder { return b.Text("\n") }

// Silent sends without a notification sound.
func (b *MessageBuilder) Silent() *MessageBuilder {
	b.silent = true
	return b
}

// Protect requests protection against forwarding and saving.
func (b *MessageBuilder) Protect() *MessageBuilder {
	b.protect = true
	return b
}

// NoPreview disables link previews in text messages only.
func (b *MessageBuilder) NoPreview() *MessageBuilder {
	b.noPreview = true
	return b
}

// ReplyTo targets a message in the destination chat.
func (b *MessageBuilder) ReplyTo(messageID int64) *MessageBuilder {
	b.replyTo = &messageID
	return b
}

func Message(text string) *MessageBuilder                        { return new(MessageBuilder).Text(text) }
func (b *MessageBuilder) Text(s string) *MessageBuilder          { b.body.Text(s); return b }
func (b *MessageBuilder) Bold(s string) *MessageBuilder          { b.body.Bold(s); return b }
func (b *MessageBuilder) Italic(s string) *MessageBuilder        { b.body.Italic(s); return b }
func (b *MessageBuilder) Link(label, url string) *MessageBuilder { b.body.Link(label, url); return b }
func (b *MessageBuilder) Code(s string) *MessageBuilder          { b.body.Code(s); return b }
func (b *MessageBuilder) Underline(s string) *MessageBuilder     { b.body.Underline(s); return b }
func (b *MessageBuilder) Strikethrough(s string) *MessageBuilder { b.body.Strikethrough(s); return b }
func (b *MessageBuilder) Spoiler(s string) *MessageBuilder       { b.body.Spoiler(s); return b }
func (b *MessageBuilder) Keyboard(k *models.InlineKeyboardMarkup) *MessageBuilder {
	if k == nil {
		b.markup = nil
	} else {
		b.markup = models.Ptr(models.NewReplyMarkup(k))
	}
	return b
}
func (b *MessageBuilder) Build(chat models.ChatID) *gotelegrambotapi.SendMessageParams {
	s, e := b.body.Build()
	p := &gotelegrambotapi.SendMessageParams{ChatID: &chat, Text: s, ReplyMarkup: b.markup}
	if b.silent {
		p.DisableNotification = models.Ptr(true)
	}
	if b.protect {
		p.ProtectContent = models.Ptr(true)
	}
	if b.noPreview {
		p.LinkPreviewOptions = &models.LinkPreviewOptions{IsDisabled: models.Ptr(true)}
	}
	if b.replyTo != nil {
		p.ReplyParameters = &models.ReplyParameters{MessageID: models.Ptr(*b.replyTo)}
	}
	if len(e) > 0 {
		p.Entities = &e
	}
	return p
}

// Group applies shared filters and middleware without consuming unmatched updates.
func Group(match Filter, routes []Route, mw ...Middleware) ([]Route, error) {
	r, err := NewRouter(routes...)
	if err != nil {
		return nil, err
	}
	for i, v := range r.routes {
		if match != nil {
			if v.Match == nil {
				r.routes[i].Match = match
			} else {
				r.routes[i].Match = All(match, v.Match)
			}
		}
		r.routes[i].Handle = Chain(v.Handle, mw...)
	}
	return r.routes, nil
}

// ChatKey groups updates without message chat information together.
func ChatKey(u *models.Update) int64 {
	if c := messageChat(u); c != nil {
		return c.ID
	}
	return 0
}
