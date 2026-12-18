package gotelegrambotapi

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/tauweb/gotelegrambotapi/models"
)

func TestSendText(t *testing.T) {
	for _, tt := range []struct {
		id   models.ChatID
		want string
	}{
		{models.NumericChatID(-1007), `{"chat_id":-1007,"text":"Hello!"}`},
		{models.UsernameChatID("@example"), `{"chat_id":"@example","text":"Hello!"}`},
	} {
		client := fixtureClient(t, func(req *http.Request) (*http.Response, error) {
			got, err := io.ReadAll(req.Body)
			if err != nil || string(got) != tt.want || req.URL.Path != "/backend/bot"+testToken+"/sendMessage" {
				t.Fatalf("got %s %s (%v); want sendMessage %s", req.URL.Path, got, err, tt.want)
			}
			return response(http.StatusOK, `{"ok":true,"result":{"message_id":12}}`), nil
		})
		msg, err := client.SendText(context.Background(), tt.id, "Hello!")
		if err != nil || msg == nil || msg.MessageID != 12 {
			t.Fatalf("got %+v (%v), want message 12", msg, err)
		}
	}
}

func TestSendTyping(t *testing.T) {
	const want = `{"business_connection_id":"business","chat_id":-1007,"message_thread_id":8,"action":"typing"}`
	client := fixtureClient(t, func(req *http.Request) (*http.Response, error) {
		got, err := io.ReadAll(req.Body)
		if err != nil || string(got) != want || req.URL.Path != "/backend/bot"+testToken+"/sendChatAction" {
			t.Fatalf("unexpected request %s %s (%v)", req.URL.Path, got, err)
		}
		return response(http.StatusOK, `{"ok":true,"result":true}`), nil
	})
	ctx := context.Background()
	for _, msg := range []*models.Message{nil, {}, {Chat: &models.Chat{}}} {
		if client.SendTyping(ctx, msg) == nil {
			t.Fatal("expected a missing chat error")
		}
	}
	if err := client.SendTyping(ctx, &models.Message{
		Chat: &models.Chat{ID: -1007}, MessageThreadID: models.Ptr(int64(8)),
		BusinessConnectionID: models.Ptr("business"),
	}); err != nil {
		t.Fatal(err)
	}
}

func TestReplyText(t *testing.T) {
	const want = `{"business_connection_id":"business","chat_id":-1007,"message_thread_id":8,"text":"Hello!","reply_parameters":{"message_id":12}}`
	client := fixtureClient(t, func(req *http.Request) (*http.Response, error) {
		got, err := io.ReadAll(req.Body)
		if err != nil || string(got) != want {
			t.Fatalf("got %s (%v), want %s", got, err, want)
		}
		return response(http.StatusOK, `{"ok":true,"result":{"message_id":13}}`), nil
	})
	ctx := context.Background()
	if _, err := client.ReplyText(ctx, nil, "Hello!"); err == nil {
		t.Fatal("expected a missing source message error")
	}
	msg, err := client.ReplyText(ctx, &models.Message{
		Chat: &models.Chat{ID: -1007}, MessageID: 12, MessageThreadID: models.Ptr(int64(8)),
		BusinessConnectionID: models.Ptr("business"),
	}, "Hello!")
	if err != nil || msg == nil || msg.MessageID != 13 {
		t.Fatalf("got %+v (%v), want message 13", msg, err)
	}
}
