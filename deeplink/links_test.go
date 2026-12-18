package deeplink

import (
	"strings"
	"testing"
)

func TestStartLinks(t *testing.T) {
	data := strings.Repeat("a", 64)
	if s, e := Start("@demo_bot", data); e != nil || s != "https://t.me/demo_bot?start="+data {
		t.Fatal(s, e)
	}
	if s, e := StartGroup("demo_bot", "abc-1_"); e != nil || s != "https://t.me/demo_bot?startgroup=abc-1_" {
		t.Fatal(s, e)
	}
	for _, v := range []string{"", data + "a", "a&b", "x y"} {
		if _, e := Start("demo_bot", v); e == nil {
			t.Fatal(v)
		}
	}
	if _, e := Start("bad/name", "ok"); e == nil {
		t.Fatal("invalid username")
	}
}
