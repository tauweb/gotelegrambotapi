package updates

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/models"
)

type pollFunc func(context.Context, *gotelegrambotapi.GetUpdatesParams) ([]*models.Update, error)

func (f pollFunc) GetUpdates(ctx context.Context, params *gotelegrambotapi.GetUpdatesParams) ([]*models.Update, error) {
	return f(ctx, params)
}

func TestPollLeavesFailedUpdateUnacknowledged(t *testing.T) {
	failed := errors.New("handler failed")
	client := pollFunc(func(_ context.Context, params *gotelegrambotapi.GetUpdatesParams) ([]*models.Update, error) {
		if *params.Offset != 4 || *params.Timeout != 30 || params.AllowedUpdates == nil ||
			*params.AllowedUpdates == nil || len(*params.AllowedUpdates) != 0 {
			t.Fatalf("unexpected polling parameters: %+v", params)
		}
		return []*models.Update{{UpdateID: 8}, {UpdateID: 4}, {UpdateID: 4}, {UpdateID: 9}}, nil
	})
	var seen []int64
	offset, err := Poll(context.Background(), client, 4, PollOptions{AllowedUpdates: models.Ptr([]string{})},
		func(_ context.Context, update *models.Update) error {
			seen = append(seen, update.UpdateID)
			if update.UpdateID == 8 {
				return failed
			}
			return nil
		})
	if !errors.Is(err, failed) || offset != 5 || !slices.Equal(seen, []int64{4, 8}) {
		t.Fatalf("offset=%d updates=%v error=%v", offset, seen, err)
	}
}

func TestPollAdvancesOffsetBeforeNextFetchAndDoesNotRetry(t *testing.T) {
	limited := &gotelegrambotapi.APIError{ErrorCode: 429}
	var offsets []int64
	client := pollFunc(func(_ context.Context, params *gotelegrambotapi.GetUpdatesParams) ([]*models.Update, error) {
		offsets = append(offsets, *params.Offset)
		if len(offsets) == 1 {
			return []*models.Update{{UpdateID: 42}}, nil
		}
		return nil, limited
	})
	offset, err := Poll(context.Background(), client, 0, PollOptions{}, func(context.Context, *models.Update) error {
		return nil
	})
	if !errors.Is(err, limited) || offset != 43 || !slices.Equal(offsets, []int64{0, 43}) {
		t.Fatalf("offset=%d fetches=%v error=%v", offset, offsets, err)
	}
}

func TestPollRetiresOldOffsetAtStartupAndDuringIdle(t *testing.T) {
	for _, resumeAge := range []time.Duration{8 * 24 * time.Hour, 0} {
		now := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
		initial := PollCursor{NextOffset: 500, LastHandledAt: now.Add(-resumeAge)}
		done := errors.New("stop polling")
		var offsets []int64
		client := pollFunc(func(_ context.Context, params *gotelegrambotapi.GetUpdatesParams) ([]*models.Update, error) {
			offsets = append(offsets, *params.Offset)
			if *params.Offset == 500 {
				now = now.Add(cursorIdleLimit)
				return nil, nil
			}
			if *params.Offset == 0 {
				return []*models.Update{{UpdateID: 17}}, nil
			}
			return nil, done
		})
		next, err := poll(context.Background(), client, initial, PollOptions{}, func(_ context.Context, u *models.Update) error {
			if u.UpdateID != 17 {
				t.Fatal("unexpected update", u.UpdateID)
			}
			return nil
		}, nil, func() time.Time { return now })
		want := []int64{0, 18}
		if resumeAge == 0 {
			want = []int64{500, 0, 18}
		}
		if !errors.Is(err, done) || next.NextOffset != 18 || !next.LastHandledAt.Equal(now) || !slices.Equal(offsets, want) {
			t.Fatalf("resume age %v: cursor=%+v fetches=%v error=%v", resumeAge, next, offsets, err)
		}
	}
}

func TestPollDoesNotAcknowledgeFailedSave(t *testing.T) {
	persistFailed := errors.New("checkpoint store unavailable")
	var attempted []int64
	calls := 0
	client := pollFunc(func(_ context.Context, p *gotelegrambotapi.GetUpdatesParams) ([]*models.Update, error) {
		calls++
		if calls != 1 || *p.Offset != 0 {
			t.Fatal("poll continued past a failed save")
		}
		return []*models.Update{{UpdateID: 2}, {UpdateID: 7}, {UpdateID: 9}}, nil
	})
	now := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	var handled []int64
	next, err := poll(context.Background(), client, PollCursor{}, PollOptions{}, func(_ context.Context, u *models.Update) error {
		handled = append(handled, u.UpdateID)
		return nil
	}, func(_ context.Context, cursor PollCursor) error {
		attempted = append(attempted, cursor.NextOffset)
		if cursor.NextOffset == 8 {
			return persistFailed
		}
		return nil
	}, func() time.Time { return now })
	if !errors.Is(err, persistFailed) || next.NextOffset != 3 || !next.LastHandledAt.Equal(now) ||
		!slices.Equal(attempted, []int64{3, 8}) || !slices.Equal(handled, []int64{2, 7}) {
		t.Fatalf("cursor=%+v handled=%v checkpoints=%v error=%v", next, handled, attempted, err)
	}
}

func TestPollCancellationAfterFetchDoesNotProcessBatch(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	client := pollFunc(func(context.Context, *gotelegrambotapi.GetUpdatesParams) ([]*models.Update, error) {
		cancel()
		return []*models.Update{{UpdateID: 1}}, nil
	})
	next, err := PollFromCursor(ctx, client, PollCursor{}, PollOptions{}, func(context.Context, *models.Update) error {
		t.Fatal("canceled poll began handling an update")
		return nil
	}, nil)
	if !errors.Is(err, context.Canceled) || next != (PollCursor{}) {
		t.Fatalf("cursor=%+v error=%v", next, err)
	}
}

type timedPollClient struct{ pollFunc }

func (timedPollClient) PollTimeout() time.Duration { return 10 * time.Second }
func (timedPollClient) HTTPTimeout() time.Duration { return 20 * time.Second }
func TestPollDefaultsAndOverrides(t *testing.T) {
	opts := DefaultPollOptions()
	if opts.MaxRetries != 3 || opts.RetryAfterLimit != 30*time.Second {
		t.Fatal(opts)
	}
	for _, seconds := range []int64{0, 5, 20} {
		opts.TimeoutSeconds = seconds
		stop := errors.New("stop")
		client := timedPollClient{func(_ context.Context, p *gotelegrambotapi.GetUpdatesParams) ([]*models.Update, error) {
			want := seconds
			if want == 0 {
				want = 10
			}
			if seconds == 20 || *p.Timeout != want {
				t.Fatal(*p.Timeout)
			}
			return nil, stop
		}}
		_, err := Poll(context.Background(), client, 0, opts, func(context.Context, *models.Update) error { return nil })
		if err == nil || seconds != 20 && !errors.Is(err, stop) {
			t.Fatal(err)
		}
	}
}
