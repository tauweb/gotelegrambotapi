package models

import (
	"math"
	"testing"
)

func TestEntityTextFrom(t *testing.T) {
	for _, tt := range []struct {
		offset, length int64
		want           string
		ok             bool
	}{
		{0, 3, "a😀", true},
		{1, 2, "😀", true},
		{3, 1, "\u00e9", true},
		{4, 0, "", true},
		{2, 1, "", false},
		{1, 1, "", false},
		{3, 2, "", false},
		{-1, 2, "", false},
		{0, -1, "", false},
		{math.MaxInt64, 1, "", false},
	} {
		entity := MessageEntity{Offset: tt.offset, Length: tt.length}
		got, ok := entity.TextFrom("a😀\u00e9")
		if got != tt.want || ok != tt.ok {
			t.Errorf("offset %d length %d: got %q, %t; want %q, %t",
				tt.offset, tt.length, got, ok, tt.want, tt.ok)
		}
	}
	if _, ok := (MessageEntity{Length: 1}).TextFrom("\xff"); ok {
		t.Fatal("expected invalid UTF-8 to be rejected")
	}
}

func TestEntityBuilder(t *testing.T) {
	var builder EntityBuilder
	text, spans := builder.Text("😀 ").Bold("tag").Italic("").Link("link", "https://example.com").Build()
	if text != "😀 taglink" || len(spans) != 2 || spans[0].Offset != 3 || spans[1].Offset != 6 {
		t.Fatalf("unexpected text or spans: %q %+v", text, spans)
	}
	if got, ok := spans[0].TextFrom(text); !ok || got != "tag" {
		t.Fatalf("unexpected bold span %q (%t)", got, ok)
	}
	*spans[1].URL = "changed"
	_, next := builder.Build()
	if *next[1].URL != "https://example.com" {
		t.Fatal("changing the result unexpectedly mutated the builder")
	}
}
