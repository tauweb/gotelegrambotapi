package bot

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"sync"
	"testing"
	"time"

	api "github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/botmock"
	"github.com/tauweb/gotelegrambotapi/i18n"
	"github.com/tauweb/gotelegrambotapi/keyboard"
	"github.com/tauweb/gotelegrambotapi/models"
)

func TestDialogIsolationAndCancel(t *testing.T) {
	mock := botmock.NewBot(t)
	app := New(mock.Client)
	allowed := true
	app.Command("register", func(c *Context) error {
		return c.Ask("Name?", func(c *Context) error {
			name := c.Text()
			return c.Ask("City?", func(c *Context) error { return c.Reply(name + " / " + c.Text()) })
		})
	}, Authorize(func(*models.Update) bool { return allowed }))
	app.OnText(func(c *Context) error { return c.SendText("other") })
	mock.Bind(app.Handler())
	mock.SendCommand("/register")
	mock.ExpectText("Name?")
	mock.User.ID = 2
	mock.SendText("Ada")
	mock.ExpectText("other")
	mock.User.ID = 1
	allowed = false
	mock.SendText("blocked")
	allowed = true
	mock.SendText("Ada")
	mock.ExpectText("City?")
	mock.SendText("Rome")
	mock.ExpectReply("Ada / Rome")
	mock.SendText("done")
	mock.ExpectText("other")
	mock.SendCommand("register")
	mock.SendCommand("cancel")
	mock.SendText("cancelled")
	mock.ExpectText("other")
}
func TestDialogExpiration(t *testing.T) {
	m := botmock.NewBot(t)
	a := New(m.Client)
	a.AskTimeout = time.Millisecond
	a.OnText(func(c *Context) error { return c.SendText("fallback") })
	a.Command("ask", func(c *Context) error { return c.Ask("?", func(*Context) error { return errors.New("expired") }) })
	m.Bind(a.Handler())
	m.SendCommand("/ask")
	time.Sleep(10 * time.Millisecond)
	m.SendText("late")
	m.ExpectText("fallback")
}

func TestAutoLanguageAndTrigger(t *testing.T) {
	m := botmock.NewBot(t)
	catalog, err := i18n.New("en", i18n.Messages{"en": {"start": "Hello {{.}}", "ack": "OK"}, "es": {"start": "Hola {{.}}"}})
	if err != nil {
		t.Fatal(err)
	}
	a := New(m.Client)
	a.Use(i18n.Auto(catalog), AutoRespond())
	kb, err := keyboard.Menu(keyboard.Line(keyboard.Action("Go", "go")))
	if err != nil {
		t.Fatal(err)
	}
	a.Command("start", func(c *Context) error { return c.ReplyT("start", c.Sender().FullName()) })
	a.Command("menu", func(c *Context) error { return c.Send(Message("Menu").Keyboard(kb)) })
	a.Callback("go", func(c *Context) error {
		if err := a.Trigger("start", c); err != nil {
			return err
		}
		return c.AlertT("ack")
	})
	m.Bind(a.Handler())
	m.User.LanguageCode = models.Ptr("es_ES")
	m.SendCommand("start")
	m.ExpectReply("Hola Test")
	m.SendCommand("menu")
	m.ExpectKeyboard(kb)
	m.Click("go")
	m.ExpectReply("Hola Test")
	m.ExpectAnswer("OK", true)
}
func TestTranslatedTextIgnoresParseMode(t *testing.T) {
	catalog, _ := i18n.New("en", i18n.Messages{"en": {"hello": "{{.}}"}})
	client, err := api.New(api.Config{Token: "1:test", ParseMode: models.ParseModeHTML, HTTPClient: &http.Client{Transport: botmock.Respond(func(_ string, r *http.Request) (int, string) {
		var p api.SendMessageParams
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil || p.ParseMode != nil || p.Text != "<name>" {
			t.Fatal(p, err)
		}
		return 200, `{"ok":true,"result":{"message_id":1}}`
	})}})
	if err != nil {
		t.Fatal(err)
	}
	h := i18n.Auto(catalog)(Bind(client, func(c *Context) error { return c.SendT("hello", "<name>") }))
	if err = h(context.Background(), &models.Update{Message: &models.Message{Chat: &models.Chat{ID: 1}}}); err != nil {
		t.Fatal(err)
	}
}
func TestCheckoutBypassesAntiFlood(t *testing.T) {
	mw, err := AntiFlood(1, time.Minute, nil)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	h := mw(func(context.Context, *models.Update) error { count++; return nil })
	user := &models.User{ID: 7}
	for _, u := range []*models.Update{{Message: &models.Message{From: user}}, {ShippingQuery: &models.ShippingQuery{From: user}}, {PreCheckoutQuery: &models.PreCheckoutQuery{From: user}}} {
		if err := h(context.Background(), u); err != nil {
			t.Fatal(err)
		}
	}
	if count != 3 {
		t.Fatal(count)
	}
}
func TestConcurrentAnswersAndRetry(t *testing.T) {
	client, _ := botmock.New(func(string, *http.Request) (int, string) { return 200, `{"ok":true,"result":{"message_id":1}}` })
	a := New(client)
	retry := errors.New("retry")
	calls := 0
	a.Command("ask", func(c *Context) error {
		return c.Ask("?", func(*Context) error {
			calls++
			if calls == 1 {
				return retry
			}
			return nil
		})
	})
	h, err := a.Handler()
	if err != nil {
		t.Fatal(err)
	}
	msg := func(s string) *models.Update {
		return &models.Update{Message: &models.Message{Chat: &models.Chat{ID: 1}, From: &models.User{ID: 2}, Text: &s}}
	}
	u := msg("/ask")
	u.Message.Entities = &[]*models.MessageEntity{{Type: models.MessageEntityBotCommand, Length: 4}}
	if err = h(context.Background(), u); err != nil {
		t.Fatal(err)
	}
	if err = h(context.Background(), msg("first")); !errors.Is(err, retry) {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if e := h(context.Background(), msg("next")); e != nil {
				t.Error(e)
			}
		}()
	}
	wg.Wait()
	if calls != 2 {
		t.Fatal(calls)
	}
}

func TestDialogWaitCancellationAndIsolation(t *testing.T) {
	var d dialogs
	var id, other askID
	other.UserID = 1
	ctx := context.Background()
	if err := d.acquire(ctx, id); err != nil {
		t.Fatal(err)
	}
	if d.active[id] != nil {
		t.Fatal("uncontended turn allocated a wait channel")
	}
	wait, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	result := make(chan error, 1)
	go func() { result <- d.acquire(wait, id) }()
	for {
		d.mu.Lock()
		blocked := d.active[id] != nil
		d.mu.Unlock()
		if blocked {
			break
		}
		if wait.Err() != nil {
			t.Fatal("second turn did not wait")
		}
		time.Sleep(time.Millisecond)
	}
	if err := d.acquire(wait, other); err != nil {
		t.Fatal(err)
	}
	d.release(other)
	cancel()
	if err := <-result; !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	d.release(id)
	if len(d.active) != 0 {
		t.Fatal("dialog lock retained")
	}
}
