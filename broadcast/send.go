// Package broadcast sends sequential, rate-limited messages without retries.
package broadcast

import (
	"context"
	"errors"
	"github.com/tauweb/gotelegrambotapi/models"
	"github.com/tauweb/gotelegrambotapi/ratelimit"
)

type Failure struct {
	Chat models.ChatID
	Err  error
}
type Report struct {
	Sent     int
	Failures []Failure
}

// Send attempts each input once. Inspect Failures even on nil error.
func Send(ctx context.Context, chats []models.ChatID, l *ratelimit.Limiter, send func(context.Context, models.ChatID) error) (Report, error) {
	var r Report
	if send == nil || l == nil || l.Interval <= 0 {
		return r, errors.New("broadcast: sender and positive rate interval required")
	}
	for _, chat := range chats {
		if err := l.Wait(ctx); err != nil {
			return r, err
		}
		if err := send(ctx, chat); err != nil {
			r.Failures = append(r.Failures, Failure{chat, err})
		} else {
			r.Sent++
		}
		if ctx.Err() != nil {
			return r, ctx.Err()
		}
	}
	return r, nil
}
