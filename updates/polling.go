// Package updates provides optional polling and HTTP webhook helpers.
package updates

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"time"

	"github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/models"
)

// Handler processes one update. Returning an error leaves it unacknowledged
// so Telegram may deliver it again. Implementations should be idempotent.
type Handler func(context.Context, *models.Update) error

// PollingClient is the Bot API surface needed for polling.
type PollingClient interface {
	GetUpdates(context.Context, *gotelegrambotapi.GetUpdatesParams) ([]*models.Update, error)
}

type PollOptions struct {
	// TimeoutSeconds overrides Client.PollTimeout, falling back to 30 seconds. The HTTP client must allow a longer timeout.
	TimeoutSeconds int64
	// Limit is optional; Telegram accepts between 1 and 100.
	Limit int64
	// A nil pointer leaves Telegram's previous setting unchanged. A pointer
	// to an empty slice explicitly transmits an empty allowed_updates array.
	AllowedUpdates *[]string
	// RetryAfterLimit opts into retrying getUpdates on 429 with a positive
	// retry_after no longer than this limit. Zero disables retries.
	RetryAfterLimit time.Duration
	// MaxRetries enables bounded retries for transport failures and HTTP
	// 502-504. When positive it also caps consecutive retry_after waits.
	MaxRetries int
	// Workers above one require WorkerKey. Equal keys run sequentially.
	Workers   int
	WorkerKey func(*models.Update) int64
	OnRetry   func(attempt int, delay time.Duration)
}

// DefaultPollOptions opts into bounded retries for getUpdates only.
func DefaultPollOptions() PollOptions {
	return PollOptions{RetryAfterLimit: 30 * time.Second, MaxRetries: 3}
}

// Poll fetches and handles updates sequentially until the context is canceled
// or polling or handling fails. The returned offset can resume the stream.
// Only getUpdates may be retried, if explicitly enabled. Poll does not drop
// pending updates or remove a registered webhook.
func Poll(ctx context.Context, client PollingClient, offset int64, options PollOptions, handle Handler) (int64, error) {
	cursor := PollCursor{NextOffset: offset}
	if offset > 0 {
		cursor.LastHandledAt = time.Now()
	}
	next, err := poll(ctx, client, cursor, options, handle, nil, time.Now)
	return next.NextOffset, err
}

// PollCursor is the state that can be stored between polling runs.
// The zero value starts from the oldest update Telegram still has.
type PollCursor struct {
	NextOffset    int64     `json:"next_offset"`
	LastHandledAt time.Time `json:"last_handled_at"`
}

// SaveCursor persists a successful handler's next checkpoint. Returning an
// error prevents polling from acknowledging that checkpoint to Telegram.
type SaveCursor func(context.Context, PollCursor) error

// PollFromCursor resumes sequential polling with a persisted checkpoint.
// If save is non-nil, it is called after each successful handler, before the
// next offset takes effect. Use idempotent handlers: a failed save can cause
// Telegram to replay an update whose handler already performed side effects.
func PollFromCursor(ctx context.Context, client PollingClient, cursor PollCursor, options PollOptions, handle Handler, save SaveCursor) (PollCursor, error) {
	return poll(ctx, client, cursor, options, handle, save, time.Now)
}

// Telegram retains unacknowledged updates for up to 24h and may restart its
// ID sequence after a week without updates. Retire a cursor between those
// two thresholds rather than risk confirming new updates by an old ID.
const cursorIdleLimit = 48 * time.Hour

func poll(ctx context.Context, client PollingClient, cursor PollCursor, options PollOptions, handle Handler, save SaveCursor, now func() time.Time) (PollCursor, error) {
	if client == nil || handle == nil {
		return cursor, errors.New("telegrambotapi: polling requires a client and handler")
	}
	if options.Workers < 0 || options.Workers > 1 && options.WorkerKey == nil {
		return cursor, errors.New("telegrambotapi: invalid worker configuration")
	}
	if options.MaxRetries < 0 || cursor.NextOffset < 0 || cursor.NextOffset > 0 && cursor.LastHandledAt.IsZero() ||
		options.TimeoutSeconds < 0 || options.Limit < 0 || options.Limit > 100 || options.RetryAfterLimit < 0 {
		return cursor, errors.New("telegrambotapi: invalid polling cursor, limit, timeout, or retry limit")
	}
	timeout := options.TimeoutSeconds
	cfg, hasTimeouts := client.(interface {
		PollTimeout() time.Duration
		HTTPTimeout() time.Duration
	})
	if timeout == 0 && hasTimeouts {
		timeout = int64(cfg.PollTimeout() / time.Second)
	}
	if timeout == 0 {
		timeout = 30
	}
	if hasTimeouts {
		// Compare whole seconds without overflowing time.Duration for large inputs.
		if limit := cfg.HTTPTimeout(); limit > 0 && timeout > int64((limit-time.Nanosecond)/time.Second) {
			return cursor, errors.New("updates: HTTP timeout must exceed poll timeout")
		}
	}
	var limit *int64
	if options.Limit != 0 {
		limit = models.Ptr(options.Limit)
	}
	var allowed *[]string
	if options.AllowedUpdates != nil {
		allowed = models.Ptr(append([]string{}, (*options.AllowedUpdates)...))
	}
	retries := 0
	for ctx.Err() == nil {
		if cursor.NextOffset > 0 && now().Sub(cursor.LastHandledAt) >= cursorIdleLimit {
			cursor = PollCursor{}
		}
		batch, err := client.GetUpdates(ctx, &gotelegrambotapi.GetUpdatesParams{
			Offset: models.Ptr(cursor.NextOffset), Limit: limit, Timeout: models.Ptr(timeout), AllowedUpdates: allowed,
		})
		if err != nil {
			if ctx.Err() != nil {
				return cursor, ctx.Err()
			}
			delay, ok := pollRetryDelay(err, options.RetryAfterLimit)
			if retries < options.MaxRetries && transient(err) && !gotelegrambotapi.IsRateLimited(err) {
				base := time.Second << min(retries, 4)
				delay, ok = base/2+rand.N(base/2), true
			}
			if ok && (options.MaxRetries == 0 || retries < options.MaxRetries) {
				retries++
				if options.OnRetry != nil {
					options.OnRetry(retries, delay)
				}
				if err := waitPollRetry(ctx, delay); err != nil {
					return cursor, err
				}
				continue
			}
			return cursor, fmt.Errorf("telegrambotapi: get updates: %w", err)
		}
		retries = 0
		for _, update := range batch {
			if update == nil || !validUpdateID(update.UpdateID) {
				return cursor, errors.New("telegrambotapi: invalid update in polling response")
			}
		}
		ordered := slices.Clone(batch)
		slices.SortStableFunc(ordered, func(a, b *models.Update) int { return cmp.Compare(a.UpdateID, b.UpdateID) })
		var results []error
		if options.Workers > 1 {
			ordered = slices.DeleteFunc(ordered, func(u *models.Update) bool { return u.UpdateID < cursor.NextOffset })
			ordered = slices.CompactFunc(ordered, func(a, b *models.Update) bool { return a.UpdateID == b.UpdateID })
			results = runBatch(ctx, ordered, options, handle)
		}
		for i, update := range ordered {
			if err := ctx.Err(); err != nil {
				return cursor, err
			}
			id := update.UpdateID
			if id < cursor.NextOffset {
				continue
			}
			var handlerErr error
			if results == nil {
				handlerErr = handle(ctx, update)
			} else {
				handlerErr = results[i]
			}
			if err := handlerErr; err != nil {
				return cursor, fmt.Errorf("telegrambotapi: handle update %d: %w", id, err)
			}
			next := PollCursor{NextOffset: id + 1, LastHandledAt: now().UTC()}
			if save != nil {
				if err := save(ctx, next); err != nil {
					return cursor, fmt.Errorf("telegrambotapi: persist cursor for update %d: %w", id, err)
				}
			}
			cursor = next
		}
	}
	return cursor, ctx.Err()
}

func validUpdateID(id int64) bool { return id > 0 && id < math.MaxInt64 }

func transient(err error) bool {
	var transport *gotelegrambotapi.TransportError
	var api *gotelegrambotapi.APIError
	var protocol *gotelegrambotapi.ProtocolError
	status := 0
	switch {
	case errors.As(err, &transport):
		return !errors.Is(err, context.Canceled)
	case errors.As(err, &api):
		status = api.StatusCode
	case errors.As(err, &protocol):
		status = protocol.StatusCode
	}
	return status >= 502 && status <= 504
}

func pollRetryDelay(err error, limit time.Duration) (time.Duration, bool) {
	if limit <= 0 || !gotelegrambotapi.IsRateLimited(err) {
		return 0, false
	}
	delay, ok := gotelegrambotapi.RetryAfter(err)
	return delay, ok && delay <= limit
}

func waitPollRetry(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return ctx.Err()
	}
}
