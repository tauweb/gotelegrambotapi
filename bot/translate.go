package bot

import (
	"errors"

	"github.com/tauweb/gotelegrambotapi/i18n"
)

// T renders a trusted template as plain text with an optional data object.
func (c *Context) T(key string, data ...any) (string, error) {
	catalog, ok := i18n.FromContext(c)
	if !ok {
		return "", errors.New("bot: missing i18n.Auto middleware")
	}
	var v any
	if len(data) > 1 {
		return "", errors.New("bot: expected one template data object")
	}
	if len(data) == 1 {
		v = data[0]
	}
	return catalog.Text(c.LanguageCode(), key, v)
}
func (c *Context) ReplyT(key string, data ...any) error {
	text, err := c.T(key, data...)
	if err != nil {
		return err
	}
	plain := *c
	plain.Client = c.Client.WithoutParseMode()
	return plain.Reply(text)
}
func (c *Context) SendT(key string, data ...any) error {
	text, err := c.T(key, data...)
	if err != nil {
		return err
	}
	plain := *c
	plain.Client = c.Client.WithoutParseMode()
	return plain.SendText(text)
}
func (c *Context) AlertT(key string, data ...any) error {
	text, err := c.T(key, data...)
	if err != nil {
		return err
	}
	return c.Alert(text)
}
