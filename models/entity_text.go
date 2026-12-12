package models

import (
	"math"
	"unicode/utf8"
)

// TextFrom extracts this entity's text using Telegram's UTF-16 offsets.
// It returns false for invalid UTF-8 before the end of the span, an out-of-range span, or a boundary
// inside a surrogate pair. Pass the original message text or caption.
func (e MessageEntity) TextFrom(text string) (string, bool) {
	if e.Offset < 0 || e.Length < 0 || e.Length > math.MaxInt64-e.Offset {
		return "", false
	}
	end := e.Offset + e.Length
	startByte := -1
	var units int64
	for i := 0; ; {
		if units == e.Offset {
			startByte = i
		}
		if units >= end {
			if units != end || startByte < 0 {
				return "", false
			}
			return text[startByte:i], true
		}
		if i == len(text) {
			return "", false
		}
		r, size := utf8.DecodeRuneInString(text[i:])
		if r == utf8.RuneError && size == 1 {
			return "", false
		}
		units++
		if r > 0xffff {
			units++
		}
		i += size
	}
}
