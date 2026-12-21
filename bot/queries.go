package bot

import (
	"errors"
	"strings"

	api "github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/keyboard"
	"github.com/tauweb/gotelegrambotapi/models"
)

func (c *Context) RemoveInlineKeyboard() error { return c.RemoveKeyboard() }
func (c *Context) RemoveReplyKeyboard(text string) error {
	b := Message(text)
	b.markup = models.Ptr(models.NewReplyMarkup(keyboard.RemoveReply()))
	return c.Send(b)
}
func (c *Context) ForceReply(text string) error {
	b := Message(text)
	b.markup = models.Ptr(models.NewReplyMarkup(&models.ForceReply{ForceReply: true}))
	return c.Send(b)
}
func (c *Context) Query() *models.InlineQuery {
	if c.Update == nil {
		return nil
	}
	return c.Update.InlineQuery
}
func (c *Context) InlineResult() *models.ChosenInlineResult {
	if c.Update == nil {
		return nil
	}
	return c.Update.ChosenInlineResult
}
func (c *Context) ChatMember() *models.ChatMemberUpdated {
	if c.Update == nil {
		return nil
	}
	return c.Update.ChatMember
}
func (c *Context) Boost() *models.ChatBoostUpdated {
	if c.Update == nil {
		return nil
	}
	return c.Update.ChatBoost
}
func (c *Context) PreCheckoutQuery() *models.PreCheckoutQuery {
	if c.Update == nil {
		return nil
	}
	return c.Update.PreCheckoutQuery
}
func (c *Context) ShippingQuery() *models.ShippingQuery {
	if c.Update == nil {
		return nil
	}
	return c.Update.ShippingQuery
}
func (c *Context) ChatJoinRequest() *models.ChatJoinRequest {
	if c.Update == nil {
		return nil
	}
	return c.Update.ChatJoinRequest
}
func (c *Context) Poll() *models.Poll {
	if c.Update == nil {
		return nil
	}
	return c.Update.Poll
}
func (c *Context) PollAnswer() *models.PollAnswer {
	if c.Update == nil {
		return nil
	}
	return c.Update.PollAnswer
}

// Topic returns the available topic metadata from a topic creation event.
func (c *Context) Topic() *models.ForumTopicCreated {
	if m := c.Message(); m != nil {
		return m.ForumTopicCreated
	}
	return nil
}

func confirmed(ok bool, err error) error {
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("bot: query response not confirmed")
	}
	return nil
}
func (c *Context) AnswerInline(results ...models.InlineQueryResult) error {
	q := c.Query()
	if q == nil || q.ID == "" {
		return errors.New("bot: missing inline query")
	}
	if results == nil {
		results = []models.InlineQueryResult{}
	}
	return confirmed(c.Client.AnswerInlineQuery(c, &api.AnswerInlineQueryParams{InlineQueryID: q.ID, Results: results}))
}

// Accept approves the current pre-checkout query. Validate the order first.
func (c *Context) Accept() error { return c.checkout(nil) }
func (c *Context) Reject(reason string) error {
	if strings.TrimSpace(reason) == "" {
		return errors.New("bot: missing rejection reason")
	}
	return c.checkout(&reason)
}
func (c *Context) checkout(reason *string) error {
	q := c.PreCheckoutQuery()
	if q == nil || q.ID == "" {
		return errors.New("bot: missing pre-checkout query")
	}
	return confirmed(c.Client.AnswerPreCheckoutQuery(c, &api.AnswerPreCheckoutQueryParams{PreCheckoutQueryID: q.ID, Ok: reason == nil, ErrorMessage: reason}))
}
func (c *Context) AnswerShipping(options ...*models.ShippingOption) error {
	if len(options) == 0 {
		return errors.New("bot: missing shipping options")
	}
	for _, o := range options {
		if o == nil {
			return errors.New("bot: nil shipping option")
		}
	}
	return c.shipping(&options, nil)
}
func (c *Context) RejectShipping(reason string) error {
	if strings.TrimSpace(reason) == "" {
		return errors.New("bot: missing rejection reason")
	}
	return c.shipping(nil, &reason)
}
func (c *Context) shipping(options *[]*models.ShippingOption, reason *string) error {
	q := c.ShippingQuery()
	if q == nil || q.ID == "" {
		return errors.New("bot: missing shipping query")
	}
	return confirmed(c.Client.AnswerShippingQuery(c, &api.AnswerShippingQueryParams{ShippingQueryID: q.ID, Ok: reason == nil, ShippingOptions: options, ErrorMessage: reason}))
}
