package bot

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/tauweb/gotelegrambotapi/fsm"
	"github.com/tauweb/gotelegrambotapi/models"
)

func input(id int64, text string) *models.Update {
	return &models.Update{Message: &models.Message{Chat: &models.Chat{ID: 1}, From: &models.User{ID: id}, MessageThreadID: models.Ptr(int64(42)), Text: &text}}
}
func dialog(store fsm.Store) Conversation {
	return Conversation{
		Store:  store,
		Start:  func(u *models.Update) bool { return *u.Message.Text == "start" },
		Cancel: func(u *models.Update) bool { return *u.Message.Text == "cancel" },
		Begin:  func(context.Context, *models.Update) (string, error) { return "name", nil },
		Steps:  map[string]Step{"name": func(context.Context, *models.Update) (string, error) { return "", nil }},
	}
}

func TestConversationRestart(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "state.json")
	f, err := fsm.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	h, err := dialog(f).Handler(nil)
	if err != nil {
		t.Fatal(err)
	}
	if err = h(ctx, input(2, "start")); err != nil {
		t.Fatal(err)
	}
	f, err = fsm.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	c := dialog(f)
	var canceled, other int
	c.OnCancel = func(context.Context, *models.Update) error { canceled++; return nil }
	failed := errors.New("retry")
	c.Steps["name"] = func(_ context.Context, u *models.Update) (string, error) {
		switch *u.Message.Text {
		case "bad":
			return "", failed
		case "unknown":
			return "missing", nil
		case "stay":
			return "name", nil
		}
		return "", nil
	}
	h, err = c.Handler(func(context.Context, *models.Update) error { other++; return nil })
	if err != nil {
		t.Fatal(err)
	}
	k := fsm.Key{ChatID: 1, UserID: 2, ThreadID: 42}
	if err = h(ctx, input(2, "bad")); !errors.Is(err, failed) {
		t.Fatal(err)
	}
	if err = h(ctx, input(2, "unknown")); err == nil {
		t.Fatal("unknown step")
	}
	for _, u := range []*models.Update{input(3, "other"), input(2, "stay")} {
		if err = h(ctx, u); err != nil {
			t.Fatal(err)
		}
	}
	if s, _ := f.Load(k); s != "name" || other != 1 {
		t.Fatal(s, other)
	}
	for _, s := range []string{"Alice", "start", "cancel", "other"} {
		if err = h(ctx, input(2, s)); err != nil {
			t.Fatal(err)
		}
	}
	if s, _ := f.Load(k); s != "" || canceled != 1 || other != 2 {
		t.Fatal(s, canceled, other)
	}
}

func TestConversationConcurrent(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	c := dialog(new(fsm.Memory))
	var calls atomic.Int32
	entered := make(chan struct{})
	release := make(chan struct{})
	c.Steps["name"] = func(ctx context.Context, u *models.Update) (string, error) {
		if calls.Add(1) == 1 {
			close(entered)
		}
		select {
		case <-release:
			return "", nil
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
	h, err := c.Handler(nil)
	if err != nil {
		t.Fatal(err)
	}
	if err = h(ctx, input(2, "start")); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if e := h(ctx, input(2, "Alice")); e != nil {
				t.Error(e)
			}
		}()
	}
	select {
	case <-entered:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if err = h(ctx, input(3, "start")); err != nil {
		t.Fatal(err)
	}
	close(release)
	wg.Wait()
	if calls.Load() != 1 {
		t.Fatal(calls.Load())
	}
}
