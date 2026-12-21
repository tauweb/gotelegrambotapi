package bot

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	api "github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/models"
)

func TestAskSessionsExpireWithoutMoreTraffic(t *testing.T) {
	d := dialogs{timeout: 20 * time.Millisecond}
	route := func(ctx context.Context, u *models.Update) error {
		turn, _ := turnKey.Get(ctx)
		turn.next = &question{}
		return nil
	}
	for i := 1; i <= 1000; i++ {
		u := &models.Update{Message: &models.Message{Chat: &models.Chat{ID: 1}, From: &models.User{ID: int64(i)}}}
		if err := d.handle(context.Background(), u, route, ""); err != nil {
			t.Fatal(err)
		}
	}
	d.active.Range(func(_, _ any) bool { t.Error("active dialog lock left behind"); return false })
	deadline := time.Now().Add(3 * time.Second)
	for {
		n := 0
		d.sessions.Range(func(_, _ any) bool { n++; return true })
		if n == 0 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("%d sessions retained", n)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestIndexedRoutesSnapshotAndConcurrentRedelivery(t *testing.T) {
	client, err := api.New(api.Config{Token: "1:test"})
	if err != nil {
		t.Fatal(err)
	}
	a := New(client)
	a.Use(Deduplicate(time.Minute))
	var count atomic.Int64
	a.Callback("buy", func(c *Context) error { count.Add(1); return nil })
	a.OnCallback(func(*Context) error { count.Add(100); return nil })
	h, err := a.Handler()
	if err != nil {
		t.Fatal(err)
	}
	a.Callback("late", func(*Context) error { t.Error("route leaked into snapshot"); return nil })
	send := func(id int64, data string) {
		if err := h(context.Background(), &models.Update{UpdateID: id, CallbackQuery: &models.CallbackQuery{ID: "q", Data: &data}}); err != nil {
			t.Error(err)
		}
	}
	var wg sync.WaitGroup
	for range 64 {
		wg.Add(1)
		go func() { defer wg.Done(); send(1, "buy:42") }()
	}
	wg.Wait()
	send(2, "buy")
	send(3, "buy:")
	send(4, "late")
	send(5, "buyer:1")
	if count.Load() != 302 {
		t.Fatal(count.Load())
	}
}
