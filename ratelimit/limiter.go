// Package ratelimit spaces outgoing calls without retrying them.
package ratelimit

import (
	"context"
	"sync"
	"time"
)

// Limiter can be shared by goroutines. Zero or negative Interval disables spacing.
// Configure Interval before use.
type Limiter struct {
	Interval time.Duration
	mu       sync.Mutex
	next     time.Time
}

func (l *Limiter) Wait(ctx context.Context) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		l.mu.Lock()
		delay := time.Until(l.next)
		if delay <= 0 {
			l.next = time.Now().Add(l.Interval)
			l.mu.Unlock()
			return nil
		}
		l.mu.Unlock()
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}
