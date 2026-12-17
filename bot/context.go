package bot

import (
	"context"
	"errors"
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
		return fn(&Context{ctx, client, u})
	}
}

func (c *Context) Reply(text string) error {
	m := sourceMessage(c.Update)
	if q := c.Update.CallbackQuery; q != nil && q.Message != nil {
		m, _ = q.Message.Variant().(*models.Message)
	}
	_, err := c.Client.ReplyText(c.Context, m, text)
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
	return c.Client.AnswerCallbackText(c.Context, c.Update.CallbackQuery, text)
}

func (c *Context) Send(b *MessageBuilder) error {
	chat := messageChat(c.Update)
	if chat == nil || b == nil {
		return errors.New("bot: missing chat or message")
	}
	p := b.Build(models.NumericChatID(chat.ID))
	if m := sourceMessage(c.Update); m != nil {
		p.BusinessConnectionID = m.BusinessConnectionID
		if m.DirectMessagesTopic != nil {
			p.DirectMessagesTopicID = &m.DirectMessagesTopic.TopicID
		} else {
			p.MessageThreadID = m.MessageThreadID
		}
	}
	_, err := c.Client.SendMessage(c.Context, p)
	return err
}

type MessageBuilder struct {
	body   models.EntityBuilder
	markup *models.ReplyMarkup
}

func Message(text string) *MessageBuilder                        { return new(MessageBuilder).Text(text) }
func (b *MessageBuilder) Text(s string) *MessageBuilder          { b.body.Text(s); return b }
func (b *MessageBuilder) Bold(s string) *MessageBuilder          { b.body.Bold(s); return b }
func (b *MessageBuilder) Italic(s string) *MessageBuilder        { b.body.Italic(s); return b }
func (b *MessageBuilder) Link(label, url string) *MessageBuilder { b.body.Link(label, url); return b }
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
