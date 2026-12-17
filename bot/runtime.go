package bot

import (
	"context"
	"errors"
	"github.com/tauweb/gotelegrambotapi/models"
	"github.com/tauweb/gotelegrambotapi/updates"
	"log/slog"
	"net/http"
	"time"
)

// Authorize acknowledges denied updates without running the next handler.
// Use a filter with a fallback route if denied requests need a reply.
func Authorize(allow Filter) Middleware {
	return func(next updates.Handler) updates.Handler {
		return func(ctx context.Context, u *models.Update) error {
			if allow == nil || u == nil || !allow(u) {
				return nil
			}
			return next(ctx, u)
		}
	}
}

// Logging omits message contents, users and error text.
func Logging(logger *slog.Logger) Middleware {
	if logger == nil {
		logger = slog.Default()
	}
	return func(next updates.Handler) updates.Handler {
		return func(ctx context.Context, u *models.Update) error {
			start := time.Now()
			err := next(ctx, u)
			var id int64
			if u != nil {
				id = u.UpdateID
			}
			logger.InfoContext(ctx, "telegram update", "update_id", id, "elapsed", time.Since(start), "failed", err != nil)
			return err
		}
	}
}

// Serve runs a configured HTTP server until cancellation, then drains active
// requests. On timeout it returns the shutdown error to the caller.
func Serve(ctx context.Context, s *http.Server, timeout time.Duration) error {
	if s == nil || timeout <= 0 {
		return errors.New("bot: missing server or invalid shutdown timeout")
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	done := make(chan error, 1)
	go func() { done <- s.ListenAndServe() }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		if err := s.Shutdown(shutdown); err != nil {
			return err
		}
		if err := <-done; !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	}
}
