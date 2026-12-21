package bot

import (
	"context"
	"fmt"
	"net/http"
	"runtime"
	"testing"

	api "github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/botmock"
	"github.com/tauweb/gotelegrambotapi/models"
)

// Match the last registered handler without HTTP or JSON decoding.
func BenchmarkAppRoutes(b *testing.B) {
	for _, size := range []int{100, 1000, 10000} {
		for _, kind := range []string{"command", "callback", "reply"} {
			b.Run(fmt.Sprintf("%s/%d", kind, size), func(b *testing.B) {
				client, err := api.New(api.Config{Token: "1:test"})
				if err != nil {
					b.Fatal(err)
				}
				app := New(client)
				hits := 0
				handle := func(*Context) error { hits++; return nil }
				var name string
				for i := 0; i < size; i++ {
					name = fmt.Sprintf("item%d", i)
					switch kind {
					case "command":
						app.Command(name, handle)
					case "callback":
						app.Callback(name, handle)
					case "reply":
						app.ReplyButton(&models.KeyboardButton{Text: name}, handle)
					}
				}
				h, err := app.Handler()
				if err != nil {
					b.Fatal(err)
				}
				m := &models.Message{MessageID: 1, Chat: &models.Chat{ID: 1}, From: &models.User{ID: 2}, Text: &name}
				u := &models.Update{Message: m}
				switch kind {
				case "command":
					m.Text = models.Ptr("/" + name)
					m.Entities = &[]*models.MessageEntity{{Type: models.MessageEntityBotCommand, Length: int64(len(name) + 1)}}
				case "callback":
					u = &models.Update{CallbackQuery: &models.CallbackQuery{ID: "q", Data: models.Ptr(name + ":42"), From: m.From, Message: models.Ptr(models.NewMaybeInaccessibleMessage(m))}}
				}
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					if err := h(context.Background(), u); err != nil {
						b.Fatal(err)
					}
				}
				if hits != b.N {
					b.Fatal(hits)
				}
			})
		}
	}
}

// BenchmarkAskSessions measures retained heap after GC, not allocation traffic.
// Each iteration creates a complete batch and then explicitly cancels it.
func BenchmarkAskSessions(b *testing.B) {
	client, err := botmock.New(func(string, *http.Request) (int, string) { return 200, `{"ok":true,"result":{"message_id":7}}` })
	if err != nil {
		b.Fatal(err)
	}
	for _, size := range []int{1000, 10000} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			a := New(client)
			a.Command("ask", func(c *Context) error { return c.Ask("?", func(*Context) error { return nil }) })
			h, err := a.Handler()
			if err != nil {
				b.Fatal(err)
			}
			send := func(text string) {
				m := &models.Message{MessageID: 1, Chat: &models.Chat{ID: 1}, Text: &text, Entities: &[]*models.MessageEntity{{Type: models.MessageEntityBotCommand, Length: int64(len(text))}}}
				for i := 1; i <= size; i++ {
					m.From = &models.User{ID: int64(i)}
					if err := h(context.Background(), &models.Update{Message: m}); err != nil {
						b.Fatal(err)
					}
				}
			}
			heap := func() int64 {
				runtime.GC()
				runtime.GC()
				var stats runtime.MemStats
				runtime.ReadMemStats(&stats)
				return int64(stats.HeapAlloc)
			}
			var sum int64
			for i := 0; i < b.N; i++ {
				base := heap()
				send("/ask")
				sum += heap() - base
				send("/cancel")
			}
			b.ReportMetric(float64(sum)/float64(b.N*size), "heap-B/session")
		})
	}
}
