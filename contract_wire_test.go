package gotelegrambotapi

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/tauweb/gotelegrambotapi/models"
)

func TestWidgetWireOmittedVersusExplicitValues(t *testing.T) {
	c := fixtureClient(t, func(req *http.Request) (*http.Response, error) {
		var payload map[string]json.RawMessage
		if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
			t.Fatal(err)
		}
		if string(payload["chat_id"]) != "900000000000001" ||
			string(payload["allow_queries"]) != "false" || string(payload["public_data"]) != `""` ||
			string(payload["caption_entities"]) != "[]" || payload["width"] != nil {
			t.Fatalf("unexpected widget request: %s", payload)
		}
		return response(http.StatusOK, `{"ok":true,"result":{"message_id":12,"widget":{"html":"<p>Ready</p>"}}}`), nil
	})
	msg, err := c.SendWidget(context.Background(), &SendWidgetParams{
		ChatID:          models.NumericChatID(900000000000001),
		HTML:            "<p>Ready</p>",
		AllowQueries:    models.Ptr(false),
		PublicData:      models.Ptr(""),
		CaptionEntities: models.Ptr([]*models.MessageEntity{}),
	})
	if err != nil || msg == nil || msg.Widget == nil || msg.Widget.HTML != "<p>Ready</p>" {
		t.Fatalf("unexpected widget response: %+v (%v)", msg, err)
	}
}

func TestTypedDirectUploadUsesMIMEAndDoesNotSendPlaceholder(t *testing.T) {
	c := fixtureClient(t, func(req *http.Request) (*http.Response, error) {
		reader, err := req.MultipartReader()
		if err != nil {
			t.Fatal(err)
		}
		uploads, formats := 0, 0
		for {
			part, err := reader.NextPart()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatal(err)
			}
			if part.FormName() == "sticker_format" {
				formats++
				data, err := io.ReadAll(part)
				if err != nil || string(data) != "static" {
					t.Fatalf("incorrect sticker format part: %q (%v)", data, err)
				}
				continue
			}
			if part.FormName() != "sticker" {
				continue
			}
			uploads++
			data, err := io.ReadAll(part)
			if err != nil || part.FileName() != "sticker-\u00e9.webp" ||
				part.Header.Get("Content-Type") != "image/webp" || string(data) != "image" {
				t.Fatalf("incorrect upload part: %v, %q (%v)", part.Header, data, err)
			}
		}
		if uploads != 1 || formats != 1 {
			t.Fatalf("expected one sticker and one format part, got %d and %d", uploads, formats)
		}
		return response(http.StatusOK, `{"ok":true,"result":{"file_id":"ready"}}`), nil
	})
	file, err := c.UploadStickerFile(context.Background(), &UploadStickerFileParams{
		UserID: 7, StickerFormat: models.StickerFormatStatic,
	}, Attachment{Name: "sticker", File: Upload{
		Filename: "sticker-\u00e9.webp", ContentType: "image/webp", Reader: strings.NewReader("image"),
	}})
	if err != nil || file == nil || file.FileID != "ready" {
		t.Fatalf("unexpected upload response: %+v (%v)", file, err)
	}
}

func TestSetWebhookWireOptionalValues(t *testing.T) {
	for _, tt := range []struct {
		params SetWebhookParams
		want   string
	}{
		{SetWebhookParams{}, `{"url":""}`},
		{SetWebhookParams{AllowedUpdates: models.Ptr([]string{}), DropPendingUpdates: models.Ptr(false)},
			`{"url":"","allowed_updates":[],"drop_pending_updates":false}`},
	} {
		c := fixtureClient(t, func(req *http.Request) (*http.Response, error) {
			data, err := io.ReadAll(req.Body)
			if err != nil || string(data) != tt.want {
				t.Fatalf("got %s (%v), want %s", data, err, tt.want)
			}
			return response(http.StatusOK, `{"ok":true,"result":true}`), nil
		})
		if ok, err := c.SetWebhook(context.Background(), &tt.params); err != nil || !ok {
			t.Fatalf("setWebhook: ok=%v, error=%v", ok, err)
		}
	}
}

func TestEditMessageTextResultVariants(t *testing.T) {
	for _, tt := range []struct {
		result string
		inline bool
	}{
		{`{"message_id":42}`, false},
		{"true", true},
		{"false", false},
		{"null", false},
	} {
		c := fixtureClient(t, func(*http.Request) (*http.Response, error) {
			return response(http.StatusOK, `{"ok":true,"result":`+tt.result+`}`), nil
		})
		got, err := c.EditMessageText(context.Background(), &EditMessageTextParams{Text: models.Ptr("updated")})
		if tt.result == "false" || tt.result == "null" {
			if err == nil {
				t.Fatalf("unexpected success for %s", tt.result)
			}
			continue
		}
		if err != nil || got.True != tt.inline ||
			(tt.inline && got.Message != nil) ||
			(!tt.inline && (got.Message == nil || got.Message.MessageID != 42)) {
			t.Fatalf("got %+v (%v) for %s", got, err, tt.result)
		}
	}
}

func TestUploadRejectsHeaderInjectionBeforeRequest(t *testing.T) {
	c := fixtureClient(t, func(*http.Request) (*http.Response, error) {
		t.Fatal("invalid MIME should not be sent")
		return nil, nil
	})
	err := c.CallMultipart(context.Background(), "sendPhoto", nil, map[string]Upload{
		"photo": {Filename: "photo.jpg", ContentType: "image/jpeg\r\nX-Injected: yes", Reader: strings.NewReader("image")},
	}, nil)
	if err == nil {
		t.Fatal("invalid header was accepted")
	}
}
