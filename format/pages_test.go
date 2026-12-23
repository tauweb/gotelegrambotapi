package format

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestHTMLPageBoundaries(t *testing.T) {
	for _, tc := range []struct {
		text  string
		limit int
		want  []string
	}{
		{"😀😀a", 4, []string{"😀😀", "a"}},
		{"абв\n\nд е ж", 8, []string{"абв\n\n", "д е ж"}},
		{"abc &amp;def", 8, []string{"abc ", "&amp;def"}},
		{"<b>abcde</b>", 10, []string{"<b>abc</b>", "<b>de</b>"}},
		{"<i>a</i><b>b</b>", 8, []string{"<i>a</i>", "<b>b</b>"}},
		{"one two three", 7, []string{"one ", "two ", "three"}},
	} {
		pages, err := SplitHTML(tc.text, tc.limit)
		if err != nil || strings.Join(pages, "|") != strings.Join(tc.want, "|") {
			t.Errorf("%q => %q, %v", tc.text, pages, err)
		}
	}
}

func TestSplitHTMLReopensNestedLinks(t *testing.T) {
	const open = `<b><a href="https://example.test/abc?q=a>b&amp;n=1"><i>`
	const close = "</i></a></b>"
	body := strings.Repeat("Привет 🙂 &amp; &#128578;!\n", 120)
	limit := UTF16Length(open+close) + 23
	pages, err := SplitHTML(open+body+close, limit)
	if err != nil {
		t.Fatal(err)
	}
	var result strings.Builder
	for _, page := range pages {
		if !utf8.ValidString(page) || UTF16Length(page) > limit || !strings.HasPrefix(page, open) || !strings.HasSuffix(page, close) {
			t.Fatalf("invalid page %q", page)
		}
		inner := strings.TrimSuffix(strings.TrimPrefix(page, open), close)
		if strings.Contains(strings.NewReplacer("&amp;", "", "&#128578;", "").Replace(inner), "&") {
			t.Fatalf("split entity %q", page)
		}
		result.WriteString(inner)
	}
	if result.String() != body {
		t.Fatal("text changed")
	}
}

func TestSplitHTMLInvalid(t *testing.T) {
	for _, s := range []string{"<b>x", "x</i>", "<b>x</i>", "<b>🙂</b>", "<a href='url>x", "&bad;", "&#128578;", "\xff"} {
		if p, err := SplitHTML(s, 8); err == nil || p != nil {
			t.Errorf("%s unexpectedly split: %v", s, p)
		}
	}
	if _, err := SplitHTML("x", 0); err == nil {
		t.Fatal("invalid limit")
	}
	if p, err := SplitHTML("", 1); err != nil || len(p) != 0 {
		t.Fatal("empty input")
	}
}
