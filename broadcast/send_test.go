package broadcast

import (
	"context"
	"errors"
	"github.com/tauweb/gotelegrambotapi/models"
	"github.com/tauweb/gotelegrambotapi/ratelimit"
	"testing"
	"time"
)

func TestReportAndCancel(t *testing.T) {
	chats := []models.ChatID{models.NumericChatID(1), models.NumericChatID(2), models.NumericChatID(3)}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	failure := errors.New("failed")
	l := &ratelimit.Limiter{Interval: time.Nanosecond}
	r, e := Send(ctx, chats, l, func(_ context.Context, id models.ChatID) error {
		if id == chats[0] {
			return failure
		}
		cancel()
		return nil
	})
	if e != context.Canceled || r.Sent != 1 || len(r.Failures) != 1 || r.Failures[0].Err != failure || r.Failures[0].Chat != chats[0] {
		t.Fatal(r, e)
	}
	if _, e := Send(ctx, chats, nil, nil); e == nil {
		t.Fatal("missing sender")
	}
}
