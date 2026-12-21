package bot

import (
	"errors"
	"time"

	api "github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/models"
)

// EditOrSend edits callbacks and sends a new message for other updates.
func (c *Context) EditOrSend(b *MessageBuilder) error {
	if c.Callback() != nil {
		return c.EditMessage(b)
	}
	return c.Send(b)
}

// EditOrReply never retries a failed edit as a reply.
func (c *Context) EditOrReply(b *MessageBuilder) error {
	if c.Callback() != nil {
		return c.EditMessage(b)
	}
	m, err := c.target()
	if err != nil {
		return err
	}
	p, err := c.messageParams(b)
	if err != nil {
		return err
	}
	p.ReplyParameters = &models.ReplyParameters{MessageID: models.Ptr(m.MessageID)}
	return c.sendParts(p)
}

func (c *Context) target() (*models.Message, error) {
	m := c.Message()
	if m == nil || m.Chat == nil || m.Chat.ID == 0 || m.MessageID <= 0 {
		return nil, errors.New("bot: no accessible message")
	}
	return m, nil
}

func (c *Context) Delete() error {
	m, err := c.target()
	if err != nil {
		return err
	}
	_, err = c.Client.DeleteMessage(c, &api.DeleteMessageParams{ChatID: models.NumericChatID(m.Chat.ID), MessageID: m.MessageID})
	return err
}

// DeleteAfter waits synchronously and stops on context cancellation.
func (c *Context) DeleteAfter(delay time.Duration) error {
	if delay < 0 {
		return errors.New("bot: negative delay")
	}
	if _, err := c.target(); err != nil {
		return err
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-c.Done():
		return c.Err()
	case <-timer.C:
		return c.Delete()
	}
}
func (c *Context) Pin() error {
	m, err := c.target()
	if err != nil {
		return err
	}
	_, err = c.Client.PinChatMessage(c, &api.PinChatMessageParams{ChatID: models.NumericChatID(m.Chat.ID), MessageID: m.MessageID, BusinessConnectionID: m.BusinessConnectionID})
	return err
}
func (c *Context) Unpin() error {
	m, err := c.target()
	if err != nil {
		return err
	}
	_, err = c.Client.UnpinChatMessage(c, &api.UnpinChatMessageParams{ChatID: models.NumericChatID(m.Chat.ID), MessageID: &m.MessageID, BusinessConnectionID: m.BusinessConnectionID})
	return err
}
func (c *Context) ForwardTo(to models.ChatID) error {
	m, err := c.target()
	if err != nil {
		return err
	}
	_, err = c.Client.ForwardMessage(c, &api.ForwardMessageParams{ChatID: to, FromChatID: models.NumericChatID(m.Chat.ID), MessageID: m.MessageID})
	return err
}
func (c *Context) CopyTo(to models.ChatID) error {
	m, err := c.target()
	if err != nil {
		return err
	}
	_, err = c.Client.CopyMessage(c, &api.CopyMessageParams{ChatID: to, FromChatID: models.NumericChatID(m.Chat.ID), MessageID: m.MessageID})
	return err
}
func (c *Context) Notify(action models.ChatAction) error {
	m := c.Message()
	if m == nil || m.Chat == nil || m.Chat.ID == 0 {
		return errors.New("bot: missing chat")
	}
	_, err := c.Client.SendChatAction(c, &api.SendChatActionParams{ChatID: models.NumericChatID(m.Chat.ID), MessageThreadID: m.MessageThreadID, BusinessConnectionID: m.BusinessConnectionID, Action: action})
	return err
}

func (c *Context) editTarget() (*api.EditMessageTextParams, error) {
	p := new(api.EditMessageTextParams)
	if q := c.Callback(); q != nil {
		return p, p.TargetCallback(q)
	}
	m, err := c.target()
	if err != nil {
		return nil, err
	}
	p.ChatID = models.NumericChatIDPtr(m.Chat.ID)
	p.MessageID = &m.MessageID
	p.BusinessConnectionID = m.BusinessConnectionID
	return p, nil
}
func (c *Context) EditCaption(text string) error {
	p, err := c.editTarget()
	if err != nil {
		return err
	}
	_, err = c.Client.EditMessageCaption(c, &api.EditMessageCaptionParams{ChatID: p.ChatID, MessageID: p.MessageID, InlineMessageID: p.InlineMessageID, BusinessConnectionID: p.BusinessConnectionID, Caption: &text})
	return err
}
func (c *Context) EditKeyboard(k *models.InlineKeyboardMarkup) error {
	p, err := c.editTarget()
	if err != nil {
		return err
	}
	_, err = c.Client.EditMessageReplyMarkup(c, &api.EditMessageReplyMarkupParams{ChatID: p.ChatID, MessageID: p.MessageID, InlineMessageID: p.InlineMessageID, BusinessConnectionID: p.BusinessConnectionID, ReplyMarkup: k})
	return err
}

// RemoveKeyboard removes inline markup from the current message.
func (c *Context) RemoveKeyboard() error { return c.EditKeyboard(nil) }
