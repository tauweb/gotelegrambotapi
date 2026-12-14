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

func TestGeneratedInlineQueryPreservesOptionalZeroValues(t *testing.T) {
	c := fixtureClient(t, func(req *http.Request) (*http.Response, error) {
		var data map[string]json.RawMessage
		if err := json.NewDecoder(req.Body).Decode(&data); err != nil {
			t.Fatal(err)
		}
		if string(data["cache_time"]) != "0" || string(data["is_personal"]) != "false" ||
			string(data["next_offset"]) != `""` || string(data["results"]) != "[]" {
			t.Fatalf("unexpected generated JSON: %s", data)
		}
		return response(http.StatusOK, `{"ok":true,"result":true}`), nil
	})
	ok, err := c.AnswerInlineQuery(context.Background(), &AnswerInlineQueryParams{
		InlineQueryID: "query-1", Results: []models.InlineQueryResult{},
		CacheTime: models.Ptr(int64(0)), IsPersonal: models.Ptr(false), NextOffset: models.Ptr(""),
	})
	if err != nil || !ok {
		t.Fatalf("accepted=%v, error=%v", ok, err)
	}
}

func TestGeneratedEditDecodesBothResultVariants(t *testing.T) {
	for _, wire := range []string{`true`, `{"message_id":7,"chat":{"id":8,"type":"private"}}`} {
		c := fixtureClient(t, func(*http.Request) (*http.Response, error) {
			return response(http.StatusOK, `{"ok":true,"result":`+wire+`}`), nil
		})
		result, err := c.EditMessageText(context.Background(), &EditMessageTextParams{
			InlineMessageID: models.Ptr("message-1"), Text: models.Ptr("updated"),
		})
		if err != nil || (wire == "true" && (!result.True || result.Message != nil)) ||
			(wire != "true" && (result.True || result.Message == nil || result.Message.MessageID != 7)) {
			t.Fatalf("unexpected edit result %+v: %v", result, err)
		}
	}
}

func TestGeneratedUploadsIncludeNestedAttachment(t *testing.T) {
	c := fixtureClient(t, func(req *http.Request) (*http.Response, error) {
		multi, err := req.MultipartReader()
		if err != nil {
			t.Fatal(err)
		}
		data, err := multi.ReadForm(4096)
		if err != nil {
			t.Fatal(err)
		}
		defer data.RemoveAll()
		if data.Value["chat_id"][0] != "@example" || !strings.Contains(data.Value["media"][0], "attach://picture") {
			t.Fatalf("unexpected fields: %+v", data.Value)
		}
		file, err := data.File["picture"][0].Open()
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		body, err := io.ReadAll(file)
		if err != nil || string(body) != "image" {
			t.Fatalf("bad upload: %q, %v", body, err)
		}
		return response(http.StatusOK, `{"ok":true,"result":[]}`), nil
	})
	_, err := c.SendMediaGroup(context.Background(), &SendMediaGroupParams{
		ChatID: models.UsernameChatID("@example"),
		Media:  []models.MediaGroupItem{models.NewMediaGroupItem(&models.InputMediaPhoto{Media: "attach://picture"})},
	}, Attachment{Name: "picture", File: Upload{Filename: "picture.jpg", Reader: strings.NewReader("image")}})
	if err != nil {
		t.Fatal(err)
	}
}

func TestGeneratedGetMeUsesBotFullInfo(t *testing.T) {
	c := fixtureClient(t, func(*http.Request) (*http.Response, error) {
		return response(http.StatusOK, `{"ok":true,"result":{"id":123,"username":"sample_bot","active_usernames":["sample_bot"]}}`), nil
	})
	bot, err := c.GetMe(context.Background())
	if err != nil || bot == nil || bot.ID != 123 || bot.ActiveUsernames == nil ||
		len(*bot.ActiveUsernames) != 1 || (*bot.ActiveUsernames)[0] != "sample_bot" {
		t.Fatalf("unexpected getMe result: %+v, %v", bot, err)
	}
}

func TestGeneratedSendMessageAcceptsTypedReplyMarkup(t *testing.T) {
	c := fixtureClient(t, func(req *http.Request) (*http.Response, error) {
		var data map[string]json.RawMessage
		if err := json.NewDecoder(req.Body).Decode(&data); err != nil {
			t.Fatal(err)
		}
		if string(data["reply_markup"]) != `{"force_reply":true,"selective":false}` {
			t.Fatalf("unexpected reply_markup: %s", data["reply_markup"])
		}
		return response(http.StatusOK, `{"ok":true,"result":{"message_id":42}}`), nil
	})
	msg, err := c.SendMessage(context.Background(), &SendMessageParams{
		ChatID:      models.Ptr(models.NumericChatID(7)),
		Text:        "Enter a value",
		ReplyMarkup: models.Ptr(models.NewReplyMarkup(&models.ForceReply{ForceReply: true, Selective: models.Ptr(false)})),
	})
	if err != nil || msg == nil || msg.MessageID != 42 {
		t.Fatalf("unexpected message: %+v, %v", msg, err)
	}
}
