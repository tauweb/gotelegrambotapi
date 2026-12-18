package ratelimit

import (
	"context"
	"testing"
	"time"
)

func TestSpacingAndCancellation(t *testing.T) {
	l := Limiter{Interval: 5 * time.Millisecond}
	ctx := context.Background()
	start := time.Now()
	for range 2 {
		if e := l.Wait(ctx); e != nil {
			t.Fatal(e)
		}
	}
	if time.Since(start) < l.Interval {
		t.Fatal("missing spacing")
	}
	slow := Limiter{Interval: time.Hour}
	if e := slow.Wait(ctx); e != nil {
		t.Fatal(e)
	}
	timeout, cancel := context.WithTimeout(ctx, 10*time.Millisecond)
	defer cancel()
	if e := slow.Wait(timeout); e != context.DeadlineExceeded {
		t.Fatal(e)
	}
	if e := slow.Wait(timeout); e != context.DeadlineExceeded {
		t.Fatal(e)
	}
}
