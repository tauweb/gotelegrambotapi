package patterns_test

import (
	"context"
	"errors"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"github.com/tauweb/gotelegrambotapi/botmock"
	"github.com/tauweb/gotelegrambotapi/broadcast"
	"github.com/tauweb/gotelegrambotapi/models"
	"github.com/tauweb/gotelegrambotapi/outbox"
	"github.com/tauweb/gotelegrambotapi/ratelimit"
)

func TestBroadcast(t *testing.T) {
	calls := 0
	client, err := botmock.New(func(string, *http.Request) (int, string) {
		calls++
		if calls == 2 {
			return 403, `{"ok":false,"error_code":403,"description":"blocked"}`
		}
		return 200, `{"ok":true,"result":{"message_id":7}}`
	})
	if err != nil {
		t.Fatal(err)
	}
	chats := []models.ChatID{models.NumericChatID(1), models.NumericChatID(2)}
	limiter := &ratelimit.Limiter{Interval: 50 * time.Millisecond}
	report, err := broadcast.Send(context.Background(), chats, limiter, func(ctx context.Context, chat models.ChatID) error {
		_, err := client.SendText(ctx, chat, "New issue available")
		return err
	})
	// A successful loop can still contain recipient failures.
	if err != nil || report.Sent != 1 || len(report.Failures) != 1 {
		t.Fatal(report, err)
	}
}

func TestScheduledDelivery(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	queue, err := outbox.New(8, time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := queue.Shutdown(context.Background()); err != nil {
			t.Error(err)
		}
	}()
	result, err := queue.ScheduleAfter(ctx, time.Millisecond, 5, func(ctx context.Context) error { return ctx.Err() })
	if err != nil {
		t.Fatal(err)
	}
	if err := <-result; err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(t.TempDir(), "schedule.json")
	schedule, err := outbox.OpenSchedule(path)
	if err != nil {
		t.Fatal(err)
	}
	if err = schedule.Add(outbox.Task{ID: "daily", At: time.Now(), Every: 24 * time.Hour, Priority: 1, Payload: "Daily digest"}); err != nil {
		t.Fatal(err)
	}
	schedule, err = outbox.OpenSchedule(path)
	if err != nil {
		t.Fatal(err)
	}
	sent := make(chan string, 1)
	err = schedule.Run(ctx, queue, func(ctx context.Context, task outbox.Task) error {
		sent <- task.Payload
		cancel() // End this demo after one successful occurrence.
		return nil
	}, func(task outbox.Task, err error) {
		if err != nil {
			t.Error(err)
		}
		cancel()
	})
	if err != nil && !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	next, ok := schedule.Get("daily")
	if !ok || !next.At.After(time.Now()) {
		t.Fatal("next occurrence missing")
	}
	select {
	case payload := <-sent:
		if payload != "Daily digest" {
			t.Fatal(payload)
		}
	default:
		t.Fatal("missing delivery")
	}
}
