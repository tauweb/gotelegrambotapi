package bot

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/models"
)

const messageLimit = 4096

// splitMessage receives ordered, non-overlapping entities from MessageBuilder.
// Telegram limits text in characters but measures entity offsets in UTF-16.
func splitMessage(p *gotelegrambotapi.SendMessageParams) []gotelegrambotapi.SendMessageParams {
	if strings.TrimSpace(p.Text) == "" {
		return nil
	}
	if len(p.Text) <= messageLimit || utf8.RuneCountInString(p.Text) <= messageLimit {
		return []gotelegrambotapi.SendMessageParams{*p}
	}
	var spans []*models.MessageEntity
	if p.Entities != nil {
		spans = *p.Entities
	}
	var parts []gotelegrambotapi.SendMessageParams
	var start int64
	for rest := p.Text; len(rest) > 0; {
		n := chunkEnd(rest)
		part := *p
		part.Text, rest = rest[:n], rest[n:]
		if len(parts) > 0 {
			part.ReplyParameters = nil
		}
		part.ReplyMarkup = nil
		end := start
		for _, r := range part.Text {
			end++
			if r > 0xffff {
				end++
			}
		}
		part.Entities = nil
		var local []*models.MessageEntity
		for len(spans) > 0 && spans[0].Offset < end {
			e := *spans[0]
			stop := e.Offset + e.Length
			left := max(start, e.Offset)
			e.Offset = left - start
			e.Length = min(end, stop) - left
			local = append(local, &e)
			if stop > end {
				break
			}
			spans = spans[1:]
		}
		if len(local) > 0 {
			part.Entities = &local
		}
		if strings.TrimSpace(part.Text) != "" {
			parts = append(parts, part)
		}
		start = end
	}
	parts[len(parts)-1].ReplyMarkup = p.ReplyMarkup
	return parts
}

// Prefer a recent line or word boundary. Keep common emoji sequences together
// unless a single sequence itself exceeds the limit.
func chunkEnd(s string) int {
	var prev rune
	count, safe, line, word, flags := 0, 0, 0, 0, 0
	for i, r := range s {
		regional := r >= 0x1f1e6 && r <= 0x1f1ff
		joined := r == '\u200d' || prev == '\u200d' || unicode.IsMark(r) ||
			(r >= 0x1f3fb && r <= 0x1f3ff) || (r >= 0xe0020 && r <= 0xe007f) ||
			(regional && flags%2 == 1) || (prev == '\r' && r == '\n')
		if !joined {
			safe = i
			if count >= messageLimit*3/4 {
				if prev == '\n' {
					line = i
				}
				if unicode.IsSpace(prev) {
					word = i
				}
			}
		}
		if count == messageLimit {
			for _, cut := range []int{line, word, safe, i} {
				if cut > 0 {
					return cut
				}
			}
		}
		if regional {
			flags++
		} else {
			flags = 0
		}
		prev = r
		count++
	}
	return len(s)
}

func (c *Context) sendParts(p *gotelegrambotapi.SendMessageParams) error {
	if strings.TrimSpace(p.Text) == "" {
		return fmt.Errorf("bot: empty message text")
	}
	client := c.Client
	if p.Entities != nil && client.DefaultParseMode() != "" {
		client = client.WithoutParseMode()
	} else if client.DefaultParseMode() != "" {
		// Raw markup cannot be split safely across messages.
		_, err := client.SendMessage(c.Context, p)
		return err
	}
	parts := splitMessage(p)
	if len(parts) == 0 {
		return fmt.Errorf("bot: empty message text")
	}
	for i := range parts {
		if err := c.Context.Err(); err != nil {
			return sendPartError(i, len(parts), err)
		}
		if _, err := client.SendMessage(c.Context, &parts[i]); err != nil {
			return sendPartError(i, len(parts), err)
		}
	}
	return nil
}

func sendPartError(sent, total int, err error) error {
	if total == 1 {
		return err
	}
	return fmt.Errorf("bot: %d of %d message parts confirmed: %w", sent, total, err)
}
