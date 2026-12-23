package keyboard

import (
	"errors"
	"math"
)

// LoadedPage describes the actual zero-based page returned by LoadPage.
type LoadedPage[T any] struct {
	Items         []T
	Index, Offset int
	HasNext       bool
}

// LoadPage requests size+1 rows, retrying page zero once if a nonzero page
// has disappeared. Database errors are returned without retrying.
func LoadPage[T any](index, size int, fetch func(limit, offset int) ([]T, error)) (LoadedPage[T], error) {
	var page LoadedPage[T]
	if fetch == nil || index < 0 || size <= 0 || size == math.MaxInt || index > math.MaxInt/size {
		return page, errors.New("keyboard: invalid page parameters")
	}
	rows, err := fetch(size+1, index*size)
	if err == nil && index > 0 && len(rows) == 0 {
		index = 0
		rows, err = fetch(size+1, 0)
	}
	if err != nil {
		return page, err
	}
	page.Index, page.Offset = index, index*size
	page.Items, page.HasNext = Window(rows, size)
	return page, nil
}
