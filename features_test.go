package gotelegrambotapi_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"fmt"
	"github.com/tauweb/gotelegrambotapi/bot"
	"github.com/tauweb/gotelegrambotapi/botmock"
	"github.com/tauweb/gotelegrambotapi/broadcast"
	"github.com/tauweb/gotelegrambotapi/fsm"
	"github.com/tauweb/gotelegrambotapi/miniapp"
	"github.com/tauweb/gotelegrambotapi/models"
	"github.com/tauweb/gotelegrambotapi/ratelimit"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"testing"
	"time"
)

func TestBotFeatures(t *testing.T) {
	calls := 0
	client, _ := botmock.New(func(method string, r *http.Request) (int, string) {
		calls++
		return 200, `{"ok":true,"result":{"message_id":2}}`
	})
	routes, err := bot.Group(bot.InChatID(4), []bot.Route{{Handle: bot.Bind(client, func(c *bot.Context) error { return c.Send(bot.Message("Hi ").Bold("you")) })}}, bot.Deduplicate(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	router, err := bot.NewRouter(routes...)
	if err != nil {
		t.Fatal(err)
	}
	u := &models.Update{UpdateID: 1, Message: &models.Message{Chat: &models.Chat{ID: 4}, MessageID: 1, MediaGroupID: models.Ptr("g")}}
	var a bot.Albums
	for range 2 {
		if err := router.Handle(context.Background(), u); err != nil {
			t.Fatal(err)
		}
		a.Add(u.Message)
	}
	if calls != 1 || len(a.Drain(0)[0]) != 1 || len(a.Drain(0)) != 0 {
		t.Fatal(calls)
	}
}
func TestPersistent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	f, err := fsm.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	k := fsm.Key{ChatID: 1}
	if ok, e := f.CompareAndSwap(k, "", "next"); !ok || e != nil {
		t.Fatal(e)
	}
	g, e := fsm.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	if v, _ := g.Load(k); v != "next" {
		t.Fatal(v)
	}
	if ok, _ := g.CompareAndSwap(k, "", "bad"); ok {
		t.Fatal("stale transition")
	}
}
func TestBroadcast(t *testing.T) {
	n := 0
	r, e := broadcast.Send(context.Background(), []models.ChatID{models.NumericChatID(1), models.NumericChatID(2)}, &ratelimit.Limiter{Interval: time.Nanosecond}, func(context.Context, models.ChatID) error {
		n++
		if n == 1 {
			return errors.New("blocked")
		}
		return nil
	})
	if e != nil || r.Sent != 1 || len(r.Failures) != 1 {
		t.Fatal(r, e)
	}
}
func TestAuth(t *testing.T) {
	h := miniapp.Auth("1:test", time.Minute, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, ok := miniapp.UserFromContext(r.Context())
		if !ok || u.ID != 7 {
			t.Fatal(u)
		}
		w.WriteHeader(204)
	}))
	r := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 401 {
		t.Fatal(w.Code)
	}
	user := `{"id":7}`
	date := fmt.Sprint(time.Now().Unix())
	key := hmac.New(sha256.New, []byte("WebAppData"))
	key.Write([]byte("1:test"))
	mac := hmac.New(sha256.New, key.Sum(nil))
	fmt.Fprintf(mac, "auth_date=%s\nuser=%s", date, user)
	r.Header.Set("Authorization", fmt.Sprintf("tma auth_date=%s&user=%s&hash=%x", date, url.QueryEscape(user), mac.Sum(nil)))
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 204 {
		t.Fatal(w.Code)
	}
}
