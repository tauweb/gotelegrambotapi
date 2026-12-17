package main

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/tauweb/gotelegrambotapi/botmock"
)

func TestLiveDoctor(t *testing.T) {
	c, err := botmock.New(func(method string, r *http.Request) (int, string) {
		switch method {
		case "getMe":
			return 200, `{"ok":true,"result":{"id":42,"is_bot":true}}`
		case "getWebhookInfo":
			return 200, `{"ok":true,"result":{"url":"https://secret","pending_update_count":3,"last_error_message":"secret","last_error_date":1}}`
		default:
			t.Fatal(method)
			return 500, ""
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if err := liveDoctor(context.Background(), c, &out); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "secret") || !strings.Contains(out.String(), "pending updates=3") {
		t.Fatal(out.String())
	}
}
