package gotelegrambotapi_test

import (
	"context"
	"encoding/json"
	"github.com/tauweb/gotelegrambotapi/bot"
	"github.com/tauweb/gotelegrambotapi/models"
	"testing"
)

func BenchmarkUpdate(b *testing.B) {
	raw := []byte(`{"update_id":123,"message":{"message_id":42,"chat":{"id":1,"type":"private"},"text":"/start","entities":[{"type":"bot_command","offset":0,"length":6}]}}`)
	var u models.Update
	if err := json.Unmarshal(raw, &u); err != nil {
		b.Fatal(err)
	}
	b.Run("decode", func(b *testing.B) {
		b.ReportAllocs()
		b.SetBytes(int64(len(raw)))
		for i := 0; i < b.N; i++ {
			var v models.Update
			if err := json.Unmarshal(raw, &v); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("encode", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			if _, err := json.Marshal(&u); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("route", func(b *testing.B) {
		calls := 0
		router, err := bot.NewRouter(bot.Route{Match: bot.Command("start", ""), Handle: func(context.Context, *models.Update) error { calls++; return nil }})
		if err != nil {
			b.Fatal(err)
		}
		ctx := context.Background()
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if err := router.Handle(ctx, &u); err != nil {
				b.Fatal(err)
			}
		}
		if calls != b.N {
			b.Fatal(calls)
		}
	})
}
