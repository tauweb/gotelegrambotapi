package fsm

import (
	"path/filepath"
	"testing"
)

func TestStores(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	open := func() *File {
		f, e := Open(path)
		if e != nil {
			t.Fatal(e)
		}
		return f
	}
	k := Key{ChatID: 1, UserID: 2}
	for _, s := range []Store{&Memory{}, open()} {
		if ok, e := s.CompareAndSwap(k, "", "next"); !ok || e != nil {
			t.Fatal(e)
		}
		if ok, e := s.CompareAndSwap(k, "", "wrong"); ok || e != nil {
			t.Fatal(e)
		}
		if _, file := s.(*File); file {
			s = open()
		}
		if v, e := s.Load(k); e != nil || v != "next" {
			t.Fatal(v, e)
		}
		if ok, e := s.CompareAndSwap(k, "next", ""); !ok || e != nil {
			t.Fatal(e)
		}
		if v, e := s.Load(k); v != "" || e != nil {
			t.Fatal(v, e)
		}
	}
	if v, e := open().Load(k); v != "" || e != nil {
		t.Fatal(v, e)
	}
}
