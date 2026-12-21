package gotelegrambotapi

import (
	"context"
	"encoding/json"
	"github.com/tauweb/gotelegrambotapi/models"
	"net/http"
	"testing"
	"time"
)

func TestClientDefaults(t *testing.T) {
	for _, cfg := range []Config{{ParseMode: "bad"}, {PollTimeout: time.Millisecond}, {HTTPTimeout: -1}, {HTTPTimeout: time.Second, PollTimeout: time.Second}} {
		cfg.Token = testToken
		if _, err := New(cfg); err == nil {
			t.Fatal("invalid configuration accepted")
		}
	}
	var modes []string
	h := &http.Client{Timeout: time.Minute, Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		var p struct {
			Mode string `json:"parse_mode"`
		}
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			t.Fatal(err)
		}
		modes = append(modes, p.Mode)
		return response(200, `{"ok":true,"result":{"message_id":1}}`), nil
	})}
	c, err := New(Config{Token: testToken, HTTPClient: h, HTTPTimeout: 20 * time.Second, PollTimeout: 10 * time.Second, ParseMode: models.ParseModeHTML})
	if err != nil {
		t.Fatal(err)
	}
	if h.Timeout != time.Minute || c.HTTPTimeout() != 20*time.Second || c.PollTimeout() != 10*time.Second {
		t.Fatal("timeout configuration")
	}
	ctx := context.Background()
	p := &SendMessageParams{Text: "hi"}
	send := func(client *Client) {
		if _, err := client.SendMessage(ctx, p); err != nil {
			t.Fatal(err)
		}
	}
	send(c)
	if p.ParseMode != nil {
		t.Fatal("mutated caller parameters")
	}
	send(c.WithoutParseMode())
	p.ParseMode = models.Ptr(models.ParseModeMarkdownV2)
	send(c)
	p.ParseMode = nil
	p.Entities = models.Ptr([]*models.MessageEntity{})
	send(c)
	for _, caption := range []*string{nil, models.Ptr("caption")} {
		if _, err := c.SendPhoto(ctx, &SendPhotoParams{Photo: models.Ptr("file"), Caption: caption}); err != nil {
			t.Fatal(err)
		}
	}
	if got, _ := json.Marshal(modes); string(got) != `["HTML","","MarkdownV2","","","HTML"]` {
		t.Fatal(string(got))
	}
}
