package outbox

import (
	"context"
	"reflect"
	"testing"
	"time"
)

func TestQueue(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	q, err := New(5, 0)
	if err != nil {
		t.Fatal(err)
	}
	started, release := make(chan struct{}), make(chan struct{})
	first, err := q.Submit(ctx, 0, func(ctx context.Context) error {
		close(started)
		select {
		case <-release:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	<-started
	var order []int
	var results []<-chan error
	for i, p := range []int{1, 3, 3, 2} {
		ch, e := q.Submit(ctx, p, func(context.Context) error {
			order = append(order, i)
			if i == 3 {
				panic("test")
			}
			return nil
		})
		if e != nil {
			t.Fatal(e)
		}
		results = append(results, ch)
	}
	expired, stop := context.WithCancel(ctx)
	never := func(context.Context) error { t.Error("unexpected send"); return nil }
	ch, e := q.Submit(expired, 9, never)
	if e != nil {
		t.Fatal(e)
	}
	stop()
	if _, e = q.Submit(ctx, 0, never); e != ErrFull {
		t.Fatal(e)
	}
	if q.Shutdown(expired) != context.Canceled {
		t.Fatal("shutdown")
	}
	close(release)
	if err = q.Shutdown(ctx); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(order, []int{1, 2, 3, 0}) || <-first != nil || <-ch != context.Canceled || <-results[3] != ErrPanic {
		t.Fatal(order)
	}
	if _, e = q.Submit(ctx, 0, never); e != ErrClosed {
		t.Fatal(e)
	}
}
