package exampleecho

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	api "github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/models"
)

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestEchoCallbackFlow(t *testing.T) {
	steps := []struct {
		method, body, result string
	}{
		{"sendMessage", `{"chat_id":7,"text":"hello","reply_markup":{"inline_keyboard":[[{"text":"Acknowledge","callback_data":"echo:ack"},{"text":"Details","callback_data":"echo:details"}]]}}`, `{"message_id":12}`},
		{"answerCallbackQuery", `{"callback_query_id":"test-query","text":"Got it!","show_alert":true}`, "true"},
		{"answerCallbackQuery", `{"callback_query_id":"details-query"}`, "true"},
		{"editMessageText", `{"chat_id":7,"message_id":12,"text":"This menu was edited in place.","reply_markup":{"inline_keyboard":[[{"text":"Acknowledge","callback_data":"echo:ack"},{"text":"Back","callback_data":"echo:back"}]]}}`, `{"message_id":12}`},
		{"answerCallbackQuery", `{"callback_query_id":"back-query"}`, "true"},
		{"editMessageText", `{"inline_message_id":"inline-id","text":"Echo menu","reply_markup":{"inline_keyboard":[[{"text":"Acknowledge","callback_data":"echo:ack"},{"text":"Details","callback_data":"echo:details"}]]}}`, "true"},
		{"answerCallbackQuery", `{"callback_query_id":"missing-message"}`, "true"},
	}
	client, err := api.New(api.Config{
		Token: "123:test-token",
		HTTPClient: &http.Client{Transport: transportFunc(func(req *http.Request) (*http.Response, error) {
			t.Helper()
			if len(steps) == 0 {
				t.Fatalf("unexpected request: %s", req.URL.Path)
			}
			step := steps[0]
			steps = steps[1:]
			defer req.Body.Close()
			body, err := io.ReadAll(req.Body)
			if err != nil || string(body) != step.body || !strings.HasSuffix(req.URL.Path, "/"+step.method) {
				t.Fatalf("unexpected request %s: %s (%v); want %s: %s", req.URL.Path, body, err, step.method, step.body)
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(`{"ok":true,"result":` + step.result + `}`)),
			}, nil
		})},
	})
	if err != nil {
		t.Fatal(err)
	}
	handle, err := Handler(client)
	if err != nil {
		t.Fatal(err)
	}
	for _, input := range []string{
		`{"update_id":1,"message":{"chat":{"id":7,"type":"private"},"text":"hello"}}`,
		`{"update_id":2,"callback_query":{"id":"test-query","data":"echo:ack"}}`,
		`{"update_id":3,"callback_query":{"id":"ignored-query","data":"unrelated"}}`,
		`{"update_id":4,"callback_query":{"id":"details-query","data":"echo:details","message":{"message_id":12,"date":100,"chat":{"id":7,"type":"private"}}}}`,
		`{"update_id":5,"callback_query":{"id":"back-query","data":"echo:back","inline_message_id":"inline-id"}}`,
		`{"update_id":6,"callback_query":{"id":"missing-message","data":"echo:details"}}`,
	} {
		var update models.Update
		if err := json.Unmarshal([]byte(input), &update); err != nil {
			t.Fatal(err)
		}
		if err := handle(context.Background(), &update); err != nil {
			t.Fatal(err)
		}
	}
	if len(steps) != 0 {
		t.Fatalf("%d expected requests were not sent", len(steps))
	}
}
