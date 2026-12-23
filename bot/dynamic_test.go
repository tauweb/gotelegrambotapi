package bot

import (
	"context"
	"errors"
	"sync"
	"testing"

	api "github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/models"
)

func TestLiveAppRoutes(t *testing.T) {
	a := New(&api.Client{})
	hit := ""
	mark := func(name string) Handler { return func(*Context) error { hit = name; return nil } }
	a.Command("start", mark("static"))
	a.OnUnknownCommand(mark("unknown"))
	a.OnText(mark("text"))
	h, err := a.Handler()
	if err != nil {
		t.Fatal(err)
	}
	check := func(cmd, want string) {
		hit = ""
		msg := &models.Message{Text: &cmd, Entities: models.Ptr([]*models.MessageEntity{{Type: models.MessageEntityBotCommand, Length: int64(len(cmd))}})}
		if err := h(context.Background(), &models.Update{Message: msg}); err != nil || hit != want {
			t.Fatalf("%s: %s %v", cmd, hit, err)
		}
	}
	check("/live", "unknown")
	reg, err := a.Register(CommandText("", "start", "live"), mark("live"))
	if err != nil {
		t.Fatal(err)
	}
	check("/start", "static")
	check("/live", "live")
	if !reg.Unregister() || reg.Unregister() {
		t.Fatal("unregistration must succeed once")
	}
	check("/live", "unknown")
}

func TestLiveRouter(t *testing.T) {
	fallback := errors.New("fallback")
	r, err := NewRouter(Route{Handle: func(context.Context, *models.Update) error { return fallback }})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.Register(Route{}); err == nil {
		t.Fatal("empty route accepted")
	}
	u := &models.Update{Message: &models.Message{Text: models.Ptr("yes")}}
	var reg *Registration
	reg, err = r.Register(Route{Match: TextExact("yes"), Handle: func(context.Context, *models.Update) error { reg.Unregister(); return nil }})
	if err != nil {
		t.Fatal(err)
	}
	if r.Handle(context.Background(), u) != nil || r.Handle(context.Background(), u) != fallback {
		t.Fatal("self-removal or fallback failed")
	}
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				entry, err := r.Register(Route{Match: TextExact("no"), Handle: func(context.Context, *models.Update) error { return nil }})
				if err != nil || r.Handle(context.Background(), u) != fallback || !entry.Unregister() {
					t.Error("concurrent dispatch")
					return
				}
			}
		}()
	}
	wg.Wait()
}
