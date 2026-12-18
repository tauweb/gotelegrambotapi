package models

import "strings"

// EntityBuilder builds literal text and non-overlapping formatting spans.
// Its zero value is ready to use. Do not copy a builder after writing to it.
type EntityBuilder struct {
	text     strings.Builder
	units    int64
	entities []MessageEntity
}

// Text appends unformatted text.
func (b *EntityBuilder) Text(text string) *EntityBuilder {
	b.text.WriteString(text)
	for _, r := range text {
		b.units++
		if r > 0xffff {
			b.units++
		}
	}
	return b
}

// Bold appends a bold span.
func (b *EntityBuilder) Bold(text string) *EntityBuilder {
	return b.span(text, MessageEntity{Type: MessageEntityBold})
}

// Italic appends an italic span.
func (b *EntityBuilder) Italic(text string) *EntityBuilder {
	return b.span(text, MessageEntity{Type: MessageEntityItalic})
}

// Code appends a code span.
func (b *EntityBuilder) Code(text string) *EntityBuilder {
	return b.span(text, MessageEntity{Type: MessageEntityCode})
}

// Underline appends a underline span.
func (b *EntityBuilder) Underline(text string) *EntityBuilder {
	return b.span(text, MessageEntity{Type: MessageEntityUnderline})
}

// Strikethrough appends a strikethrough span.
func (b *EntityBuilder) Strikethrough(text string) *EntityBuilder {
	return b.span(text, MessageEntity{Type: MessageEntityStrikethrough})
}

// Spoiler appends a spoiler span.
func (b *EntityBuilder) Spoiler(text string) *EntityBuilder {
	return b.span(text, MessageEntity{Type: MessageEntitySpoiler})
}

// Link appends a text link. The URL is passed to Telegram unchanged.
func (b *EntityBuilder) Link(label, url string) *EntityBuilder {
	return b.span(label, MessageEntity{Type: MessageEntityTextLink, URL: &url})
}

func (b *EntityBuilder) span(text string, entity MessageEntity) *EntityBuilder {
	if text == "" {
		return b
	}
	entity.Offset = b.units
	b.Text(text)
	entity.Length = b.units - entity.Offset
	b.entities = append(b.entities, entity)
	return b
}

// Build returns text and a snapshot of its entities for SendMessage.
func (b *EntityBuilder) Build() (string, []*MessageEntity) {
	var entities []*MessageEntity
	for _, entity := range b.entities {
		if entity.URL != nil {
			entity.URL = Ptr(*entity.URL)
		}
		entities = append(entities, Ptr(entity))
	}
	return b.text.String(), entities
}
