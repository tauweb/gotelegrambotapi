// Package format escapes Telegram text and splits HTML into message pages.
package format

import (
	"html"
	"strings"
)

// HTML escapes text for insertion between HTML tags.
func HTML(text string) string { return html.EscapeString(text) }

// MarkdownV2 escapes plain text outside code spans and link destinations.
func MarkdownV2(text string) string { return escape(text, "\\_*[]()~`>#+-=|{}.!") }

// Code escapes content inside MarkdownV2 code and pre spans.
func Code(text string) string { return escape(text, "\\`") }

// LinkURL escapes a MarkdownV2 link destination. Validate URLs separately.
func LinkURL(url string) string { return escape(url, "\\)") }

func escape(text, special string) string {
	var out strings.Builder
	out.Grow(len(text))
	for i := 0; i < len(text); i++ {
		if strings.IndexByte(special, text[i]) >= 0 {
			out.WriteByte('\\')
		}
		out.WriteByte(text[i])
	}
	return out.String()
}
