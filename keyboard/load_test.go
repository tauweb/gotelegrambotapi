package keyboard

import (
	"errors"
	"math"
	"testing"
)

func TestLoadPage(t *testing.T) {
	calls := 0
	fetch := func(limit, offset int) ([]int, error) {
		calls++
		if limit != 3 {
			t.Fatal(limit)
		}
		switch offset {
		case 0:
			return []int{1, 2, 3}, nil
		case 2:
			return []int{3}, nil
		}
		return nil, nil
	}
	p, err := LoadPage(1, 2, fetch)
	if err != nil || p.Index != 1 || p.Offset != 2 || len(p.Items) != 1 || p.HasNext || calls != 1 {
		t.Fatal(p, err, calls)
	}
	p, err = LoadPage(2, 2, fetch)
	if err != nil || p.Index != 0 || p.Offset != 0 || len(p.Items) != 2 || !p.HasNext || calls != 3 {
		t.Fatal(p, err, calls)
	}
	for _, v := range [][2]int{{-1, 2}, {0, 0}, {math.MaxInt, 2}, {0, math.MaxInt}} {
		if _, err := LoadPage(v[0], v[1], fetch); err == nil || calls != 3 {
			t.Fatal(v, err, calls)
		}
	}
	want := errors.New("query")
	_, err = LoadPage(1, 2, func(int, int) ([]int, error) { calls++; return nil, want })
	if err != want || calls != 4 {
		t.Fatal(err, calls)
	}
}
