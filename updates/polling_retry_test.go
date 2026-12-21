package updates

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/models"
)

func TestPollRetriesRateLimitAtSameOffset(t *testing.T) {
	rateLimit := &gotelegrambotapi.APIError{
		ErrorCode: 429, Parameters: gotelegrambotapi.ResponseParameters{RetryAfter: 1},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	calls := 0
	start := time.Now()
	client := pollFunc(func(_ context.Context, params *gotelegrambotapi.GetUpdatesParams) ([]*models.Update, error) {
		calls++
		if *params.Offset != 9 {
			t.Fatalf("getUpdates offset = %d, want 9", *params.Offset)
		}
		if calls == 1 {
			return nil, rateLimit
		}
		if time.Since(start) < time.Second {
			t.Fatal("getUpdates retried before retry_after")
		}
		return []*models.Update{{UpdateID: 9}}, nil
	})
	offset, err := Poll(ctx, client, 9, PollOptions{RetryAfterLimit: time.Second}, func(context.Context, *models.Update) error {
		cancel()
		return nil
	})
	if calls != 2 || offset != 10 || !errors.Is(err, context.Canceled) {
		t.Fatalf("calls=%d, offset=%d, err=%v", calls, offset, err)
	}
}

func TestPollRateLimitRequiresOptInAndExplicitDelay(t *testing.T) {
	for _, tt := range []struct {
		code, retryAfter int
		limit            time.Duration
	}{
		{429, 1, 0},
		{429, 2, time.Second},
		{429, 0, time.Second},
		{500, 1, time.Second},
	} {
		apiErr := &gotelegrambotapi.APIError{
			ErrorCode: tt.code, Parameters: gotelegrambotapi.ResponseParameters{RetryAfter: tt.retryAfter},
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		calls := 0
		client := pollFunc(func(context.Context, *gotelegrambotapi.GetUpdatesParams) ([]*models.Update, error) {
			calls++
			return nil, apiErr
		})
		offset, err := Poll(ctx, client, 9, PollOptions{RetryAfterLimit: tt.limit}, func(context.Context, *models.Update) error {
			t.Fatal("unexpected update")
			return nil
		})
		cancel()
		if calls != 1 || offset != 9 || !errors.Is(err, apiErr) {
			t.Fatalf("options=%+v: calls=%d, offset=%d, err=%v", tt, calls, offset, err)
		}
	}
}

func TestPollRetryWaitIsCanceled(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	client := pollFunc(func(context.Context, *gotelegrambotapi.GetUpdatesParams) ([]*models.Update, error) {
		return nil, &gotelegrambotapi.APIError{
			StatusCode: 429, Parameters: gotelegrambotapi.ResponseParameters{RetryAfter: 30},
		}
	})
	offset, err := Poll(ctx, client, 9, PollOptions{RetryAfterLimit: time.Minute}, func(context.Context, *models.Update) error {
		t.Fatal("unexpected update")
		return nil
	})
	if offset != 9 || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("offset=%d, err=%v", offset, err)
	}
}

func TestDefaultPollingStatusPolicy(t *testing.T) {
	for _, status := range []int{429, 500, 502, 503, 504} {
		ctx, cancel := context.WithCancel(context.Background())
		failure := &gotelegrambotapi.APIError{StatusCode: status, ErrorCode: status}
		if status == 429 {
			failure.Parameters.RetryAfter = 1
		}
		opts := DefaultPollOptions()
		attempts := 0
		opts.OnRetry = func(_ int, _ time.Duration) { attempts++; cancel() }
		offset, err := Poll(ctx, pollFunc(func(context.Context, *gotelegrambotapi.GetUpdatesParams) ([]*models.Update, error) {
			return nil, failure
		}), 7, opts, func(context.Context, *models.Update) error { return nil })
		cancel()
		if offset != 7 {
			t.Fatal(offset)
		}
		if status == 500 {
			if attempts != 0 || !errors.Is(err, failure) {
				t.Fatal(status, attempts, err)
			}
		} else if attempts != 1 || !errors.Is(err, context.Canceled) {
			t.Fatal(status, attempts, err)
		}
	}
}
