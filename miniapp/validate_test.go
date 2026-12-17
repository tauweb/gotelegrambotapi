package miniapp

import (
	"strings"
	"testing"
	"time"
)

func TestValidate(t *testing.T) {
	const raw = "start_param=a%20b&auth_date=1700000000&hash=505ace61273b4553e13febaf85d12b1a2f34d02ff6a0178a2f775cbf91cc3d91"
	now := time.Unix(1700000001, 0)
	if v, e := validate(raw, "1:test", time.Minute, now); e != nil || v.Get("start_param") != "a b" {
		t.Fatal(e)
	}
	for _, s := range []string{raw + "&auth_date=1", strings.Replace(raw, "a%20b", "bad", 1), raw + "&hash=0"} {
		if _, e := validate(s, "1:test", time.Minute, now); e == nil {
			t.Fatal("accepted invalid input")
		}
	}
	for _, offset := range []int64{-2, 61} {
		if _, e := validate(raw, "1:test", time.Minute, now.Add(time.Duration(offset)*time.Second)); e == nil {
			t.Fatal("accepted invalid time")
		}
	}
}
