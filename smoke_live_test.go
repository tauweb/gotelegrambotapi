//go:build telegram_live

package gotelegrambotapi

import (
	"bytes"
	"context"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/tauweb/gotelegrambotapi/models"
)

// TestTelegramSmoke checks read-only methods with a dedicated test bot.
// It does not change delivery settings or acknowledge pending updates.
func TestTelegramSmoke(t *testing.T) {
	client := liveTestClient(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	me, err := client.GetMe(ctx)
	if err != nil {
		t.Fatalf("getMe: %v", err)
	}
	if me == nil || !me.IsBot || me.ID == 0 {
		t.Fatal("getMe did not return bot identity")
	}
	info, err := client.GetWebhookInfo(ctx)
	if err != nil {
		t.Fatalf("getWebhookInfo: %v", err)
	}
	if info == nil || info.PendingUpdateCount < 0 {
		t.Fatal("getWebhookInfo did not return a valid delivery status")
	}
}

func liveTestClient(t *testing.T) *Client {
	t.Helper()
	token := os.Getenv("TELEGRAMBOTAPI_TEST_TOKEN")
	if token == "" {
		t.Skip("set TELEGRAMBOTAPI_TEST_TOKEN for a dedicated test bot")
	}
	client, err := New(Config{Token: token, BaseURL: os.Getenv("TELEGRAMBOTAPI_TEST_BASE_URL")})
	if err != nil {
		t.Fatal(err)
	}
	return client
}

// TestTelegramFileRoundTrip sends and cleans up one document in a test chat.
func TestTelegramFileRoundTrip(t *testing.T) {
	rawChatID := os.Getenv("TELEGRAMBOTAPI_TEST_CHAT_ID")
	if rawChatID == "" {
		t.Skip("set TELEGRAMBOTAPI_TEST_CHAT_ID for an isolated test chat")
	}
	id, err := strconv.ParseInt(rawChatID, 10, 64)
	if err != nil || id == 0 {
		t.Fatal("expected a nonzero numeric test chat ID")
	}
	client := liveTestClient(t)
	chatID := models.NumericChatID(id)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	const payload = "Telegram SDK preview file round trip\n"
	msg, err := client.SendDocument(ctx, &SendDocumentParams{ChatID: &chatID}, Attachment{
		Name: "document",
		File: Upload{Filename: "sdk-smoke.txt", ContentType: "text/plain", Reader: strings.NewReader(payload)},
	})
	if err != nil {
		t.Fatalf("sendDocument: %v", err)
	}
	if msg == nil || msg.MessageID == 0 {
		t.Fatal("sendDocument did not return a message ID")
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if ok, err := client.DeleteMessage(ctx, &DeleteMessageParams{ChatID: chatID, MessageID: msg.MessageID}); err != nil || !ok {
			t.Errorf("delete smoke document %d: ok=%v, error=%v", msg.MessageID, ok, err)
		}
	})
	if msg.Document == nil || msg.Document.FileID == "" {
		t.Fatal("sendDocument did not return a document file ID")
	}
	var got bytes.Buffer
	if _, err := client.DownloadFile(ctx, msg.Document.FileID, &got, DownloadOptions{MaxBytes: 1024}); err != nil {
		t.Fatalf("downloadFile: %v", err)
	}
	if got.String() != payload {
		t.Fatal("downloaded document differs from the uploaded bytes")
	}
}
