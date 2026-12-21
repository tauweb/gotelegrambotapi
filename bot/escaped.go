package bot

import (
	"errors"
	"strings"

	"github.com/tauweb/gotelegrambotapi/format"
)

// interpolate escapes text arguments only. Templates are trusted markup.
// Restrict placeholders to %s and %% so formatting cannot truncate escapes.
func interpolate(escape func(string) string, template string, args []string) (string, error) {
	var out strings.Builder
	for {
		before, tail, found := strings.Cut(template, "%")
		out.WriteString(before)
		if !found {
			break
		}
		switch {
		case strings.HasPrefix(tail, "%"):
			out.WriteByte('%')
		case strings.HasPrefix(tail, "s") && len(args) > 0:
			out.WriteString(escape(args[0]))
			args = args[1:]
		default:
			return "", errors.New("bot: expected %s with a string argument or %%")
		}
		template = tail[1:]
	}
	if len(args) > 0 {
		return "", errors.New("bot: unused format arguments")
	}
	return out.String(), nil
}

// ReplyHTMLf escapes %s arguments in ordinary text positions of trusted markup.
func (c *Context) ReplyHTMLf(template string, args ...string) error {
	text, err := interpolate(format.HTML, template, args)
	if err != nil {
		return err
	}
	return c.ReplyHTML(text)
}

// SendHTMLf escapes %s arguments in ordinary text positions of trusted markup.
func (c *Context) SendHTMLf(template string, args ...string) error {
	text, err := interpolate(format.HTML, template, args)
	if err != nil {
		return err
	}
	return c.SendHTML(text)
}

// ReplyMarkdownV2f escapes %s arguments in ordinary text positions of trusted markup.
func (c *Context) ReplyMarkdownV2f(template string, args ...string) error {
	text, err := interpolate(format.MarkdownV2, template, args)
	if err != nil {
		return err
	}
	return c.ReplyMarkdownV2(text)
}

// SendMarkdownV2f escapes %s arguments in ordinary text positions of trusted markup.
func (c *Context) SendMarkdownV2f(template string, args ...string) error {
	text, err := interpolate(format.MarkdownV2, template, args)
	if err != nil {
		return err
	}
	return c.SendMarkdownV2(text)
}
