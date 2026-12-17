package updates

import (
	"context"
	"errors"
	"github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/models"
	"testing"
	"time"
)

func TestWorkerPrefix(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	stop := errors.New("stop")
	ready := make(chan struct{})
	client := pollFunc(func(context.Context, *gotelegrambotapi.GetUpdatesParams) ([]*models.Update, error) {
		return []*models.Update{{UpdateID: 3}, {UpdateID: 1}, {UpdateID: 2}, {UpdateID: 1}, {UpdateID: 4}}, nil
	})
	var last int64
	offset, err := Poll(ctx, client, 0, PollOptions{Workers: 2, WorkerKey: func(u *models.Update) int64 { return u.UpdateID % 2 }}, func(ctx context.Context, u *models.Update) error {
		switch u.UpdateID {
		case 1:
			select {
			case <-ready:
			case <-ctx.Done():
				return ctx.Err()
			}
			last = 1
		case 2:
			close(ready)
			return stop
		case 3:
			if last != 1 {
				t.Error("order")
			}
			last = 3
		case 4:
			t.Error("ran after failure")
		}
		return nil
	})
	if offset != 2 || !errors.Is(err, stop) || last != 3 {
		t.Fatal(offset, err, last)
	}
}
