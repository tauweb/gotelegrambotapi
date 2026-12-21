package keyboard

import (
	"strings"
	"testing"
)

func TestPaginator(t *testing.T) {
	p := Paginator{Page: 2, Total: 141, PageSize: 10, Prefix: "shop"}
	k, err := p.Build()
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, b := range k.InlineKeyboard[0] {
		ids = append(ids, *b.CallbackData)
	}
	if strings.Join(ids, ",") != "shop:1,shop:1,shop:2,shop:3,shop:4,shop:15,shop:3" {
		t.Fatal(ids)
	}
	for i := 1; i <= 15; i++ {
		p.Page = i
		k, err = p.Build()
		if err != nil {
			t.Fatal(err)
		}
		for _, row := range k.InlineKeyboard {
			if len(row) > 8 {
				t.Fatal("long row")
			}
		}
	}
	p.Page = 16
	if _, err = p.Build(); err == nil {
		t.Fatal("invalid page")
	}
	p.Page = 1
	p.Prefix = strings.Repeat("x", 63)
	if _, err = p.Build(); err == nil {
		t.Fatal("oversized callback")
	}
}
