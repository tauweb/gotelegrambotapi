package keyboard

import "testing"

func TestFluent(t *testing.T) {
	b := NewInline().Row().Callback("Go", "go").URL("Site", "https://example.org")
	first := b.Build()
	grid := b.Row().Row().Callback("Next", "next").Build().InlineKeyboard
	if len(first.InlineKeyboard) != 1 || len(grid) != 2 || len(grid[0]) != 2 || *grid[1][0].CallbackData != "next" {
		t.Fatal(grid)
	}
	r := NewReply().Text("Yes").Text("No").Row().Text("Back").Resize().OneTime().Build()
	if len(r.Keyboard) != 2 || !*r.ResizeKeyboard || !*r.OneTimeKeyboard {
		t.Fatal(r)
	}
}
