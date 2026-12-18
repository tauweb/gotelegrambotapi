package outbox

import (
	"context"
	"testing"
	"time"
)

func TestFutureJobs(t *testing.T) {
	ctx, stop := context.WithTimeout(context.Background(), 3*time.Second)
	defer stop()
	q, err := New(2, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer q.Shutdown(ctx)
	future, cancel := context.WithCancel(ctx)
	defer cancel()
	never := func(context.Context) error { t.Error("early send"); return nil }
	a, err := q.ScheduleAfter(future, time.Hour, 10, never)
	if err != nil {
		t.Fatal(err)
	}
	b, err := q.ScheduleAt(future, time.Now().Add(time.Hour), 1, never)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = q.Submit(ctx, 0, never); err != ErrFull {
		t.Fatal(err)
	}
	cancel()
	for _, ch := range []<-chan error{a, b} {
		select {
		case e := <-ch:
			if e != context.Canceled {
				t.Fatal(e)
			}
			if _, open := <-ch; open {
				t.Fatal("extra result")
			}
		case <-ctx.Done():
			t.Fatal("cancel timed out")
		}
	}
}

func TestScheduleAndDrain(t *testing.T) {
	ctx, stop := context.WithTimeout(context.Background(), 3*time.Second)
	defer stop()
	q, err := New(3, 0)
	if err != nil {
		t.Fatal(err)
	}
	later, cancel := context.WithCancel(ctx)
	defer cancel()
	future, err := q.ScheduleAfter(later, time.Hour, 99, func(context.Context) error { t.Error("unexpected send"); return nil })
	if err != nil {
		t.Fatal(err)
	}
	immediate, err := q.ScheduleAfter(ctx, -time.Second, 0, func(context.Context) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-immediate:
		if err != nil {
			t.Fatal(err)
		}
	case <-ctx.Done():
		t.Fatal("future job blocked worker")
	}
	at := time.Now().Add(20 * time.Millisecond)
	result, err := q.ScheduleAt(ctx, at, 2, func(context.Context) error {
		if time.Now().Before(at) {
			t.Error("sent too early")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	expired, end := context.WithCancel(ctx)
	end()
	if err := q.Shutdown(expired); err != context.Canceled {
		t.Fatal(err)
	}
	if _, err := q.ScheduleAt(ctx, at, 0, func(context.Context) error { return nil }); err != ErrClosed {
		t.Fatal(err)
	}
	cancel()
	if err := q.Shutdown(ctx); err != nil {
		t.Fatal(err)
	}
	if <-future != context.Canceled || <-result != nil {
		t.Fatal("wrong results")
	}
}
