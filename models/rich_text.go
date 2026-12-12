package models

// RichTextPlain is the JSON string alternative of RichText.
type RichTextPlain string

func (*RichTextPlain) telegramRichTextType() string { return "" }

// RichTextSequence is the JSON array alternative of RichText.
type RichTextSequence []RichText

func (*RichTextSequence) telegramRichTextType() string { return "" }

// PlainRichText constructs an unformatted string.
func PlainRichText(text string) RichText {
	plain := RichTextPlain(text)
	return NewRichText(&plain)
}

// SequenceRichText constructs a sequence, including an explicit empty array.
func SequenceRichText(items ...RichText) RichText {
	sequence := append(RichTextSequence{}, items...)
	return NewRichText(&sequence)
}
