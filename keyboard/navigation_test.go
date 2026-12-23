package keyboard

import (
	"fmt"
	"math"
	"testing"
)

func TestNavigationWindow(t *testing.T) {
	items, more := Window([]int{5, 6, 7}, 2)
	if !more || len(items) != 2 || items[1] != 6 {
		t.Fatal(items, more)
	}
	n := Navigation{Prefix: "chat:42:", Previous: "back", Next: "next", Center: Callback("close", "cancel")}
	row := n.Row(2, more)
	if len(row) != 3 || row[0].Text != "back" || *row[0].CallbackData != "chat:42:1" || row[1] != n.Center || *row[2].CallbackData != "chat:42:3" || row[2].Text != "next" {
		t.Fatal(row)
	}
	if row = n.Row(0, false); len(row) != 1 || row[0] != n.Center {
		t.Fatal(row)
	}
	if row = n.Row(-1, true); len(row) != 2 || row[0] != n.Center || *row[1].CallbackData != "chat:42:0" {
		t.Fatal(row)
	}
	n = Navigation{Data: func(i int) string { return fmt.Sprintf("go:%d:user", i) }}
	if len(n.Row(0, false)) != 0 || len(n.Row(-2, true)) != 0 || len(n.Row(math.MaxInt, true)) != 1 {
		t.Fatal("bad limits")
	}
	if row = n.Row(0, true); len(row) != 1 || *row[0].CallbackData != "go:1:user" {
		t.Fatal(row)
	}
	if _, more = Window(items, 2); more {
		t.Fatal("unexpected next page")
	}
}
