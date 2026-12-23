package format

import (
	"errors"
	"html"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

// UTF16Length counts UTF-16 code units, as used for Telegram entity offsets.
func UTF16Length(s string) int {
	n := 0
	for _, r := range s {
		n += utf16.RuneLen(r)
	}
	return n
}

// SplitHTML splits well-formed Telegram HTML, counting raw UTF-16 units including
// markup. It prefers paragraph, line and word boundaries. Tags that span pages
// are closed and reopened with the original attributes. Text and whitespace are
// preserved. This is not a sanitizer: escape untrusted text with HTML first.
func SplitHTML(text string, limit int) ([]string, error) {
	if limit < 1 || !utf8.ValidString(text) {
		return nil, errors.New("format: invalid HTML page limit or UTF-8")
	}
	if text == "" {
		return nil, nil
	}
	var pages []string
	var tags *openTag
	for text != "" {
		end, err := htmlPageEnd(text, tags, limit)
		if err != nil {
			return nil, err
		}
		var page strings.Builder
		tags.reopen(&page)
		page.WriteString(text[:end.offset])
		for t := end.tags; t != nil; t = t.parent {
			page.WriteString(t.close)
		}
		pages = append(pages, page.String())
		tags = end.tags
		text = text[end.offset:]
	}
	return pages, nil
}

// Immutable stack nodes allow a saved break to restore the enclosing tags.
type openTag struct {
	parent     *openTag
	raw, close string
}

func (t *openTag) reopen(out *strings.Builder) {
	if t != nil {
		t.parent.reopen(out)
		out.WriteString(t.raw)
	}
}

type htmlBreak struct {
	offset, units int
	tags          *openTag
}

func htmlPageEnd(text string, tags *openTag, limit int) (htmlBreak, error) {
	used := 0
	for t := tags; t != nil; t = t.parent {
		used += UTF16Length(t.raw) + UTF16Length(t.close)
	}
	var last, word, line, paragraph htmlBreak
	for pos := 0; pos < len(text); {
		r, width := utf8.DecodeRuneInString(text[pos:])
		next := pos + width
		opening := false
		switch r {
		case '<':
			raw, name, closing, err := readTag(text[pos:])
			if err != nil {
				return htmlBreak{}, err
			}
			next = pos + len(raw)
			closeTag := "</" + name + ">"
			if closing {
				if tags == nil || tags.close != closeTag {
					return htmlBreak{}, errors.New("format: mismatched HTML tags")
				}
				// The closing tag was already reserved on entry.
				tags = tags.parent
			} else {
				opening = true
				used += UTF16Length(raw) + UTF16Length(closeTag)
				tags = &openTag{parent: tags, raw: raw, close: closeTag}
			}
		case '&':
			n := strings.IndexByte(text[pos:], ';')
			if n < 1 || n > 32 || html.UnescapeString(text[pos:pos+n+1]) == text[pos:pos+n+1] {
				return htmlBreak{}, errors.New("format: invalid HTML entity")
			}
			next = pos + n + 1
			used += UTF16Length(text[pos:next])
		default:
			used += utf16.RuneLen(r)
		}
		if used > limit {
			for _, point := range []htmlBreak{paragraph, line, word} {
				if point.offset > 0 && point.units >= limit/3 {
					return point, nil
				}
			}
			if last.offset == 0 {
				return htmlBreak{}, errors.New("format: HTML element cannot fit on a page")
			}
			return last, nil
		}
		pos = next
		if opening {
			continue
		}
		last = htmlBreak{pos, used, tags}
		if unicode.IsSpace(r) {
			word = last
		}
		if r == '\n' {
			line = last
			if pos > 1 && text[pos-2] == '\n' {
				paragraph = last
			}
		}
	}
	if tags != nil {
		return htmlBreak{}, errors.New("format: unclosed HTML tag")
	}
	return last, nil
}

// Attribute values may contain '>' or quoted URLs. Telegram tags are paired.
func readTag(s string) (raw, name string, closing bool, err error) {
	var quote byte
	for i := 1; i < len(s); i++ {
		c := s[i]
		if quote != 0 {
			if c == quote {
				quote = 0
			}
			continue
		}
		switch c {
		case '\'', '"':
			quote = c
		case '>':
			body, closing := strings.CutPrefix(s[1:i], "/")
			fields := strings.Fields(body)
			if len(fields) == 0 || strings.HasSuffix(body, "/") || closing && body != fields[0] {
				return "", "", false, errors.New("format: invalid HTML tag")
			}
			return s[:i+1], fields[0], closing, nil
		}
	}
	return "", "", false, errors.New("format: incomplete HTML tag")
}
