package patterns_test

import (
	"context"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"github.com/tauweb/gotelegrambotapi/bot"
	"github.com/tauweb/gotelegrambotapi/botmock"
	"github.com/tauweb/gotelegrambotapi/models"
	"github.com/tauweb/gotelegrambotapi/poll"
	"github.com/tauweb/gotelegrambotapi/updates"
)

func TestCommunityEvents(t *testing.T) {
	m := botmock.NewBot(t)
	a := bot.New(m.Client)
	a.PollOptions.AllowedUpdates = updates.Allow(updates.Message, updates.ChatMember, updates.ChatJoinRequest, updates.MessageReaction, updates.ChannelPost, updates.ChatBoost)
	var event string
	a.OnChatMember(func(c *bot.Context) error { event = "membership"; return nil })
	a.OnChatJoinRequest(func(c *bot.Context) error { event = "request"; return nil })
	a.OnTopic(func(c *bot.Context) error {
		if c.Topic() != nil {
			event = c.Topic().Name
		}
		return nil
	})
	a.OnReaction(func(c *bot.Context) error { event = "reaction"; return nil })
	a.OnChannelPost(func(c *bot.Context) error { event = c.Text(); return nil })
	a.OnBoost(func(c *bot.Context) error { event = "boost"; return nil })
	h, err := a.Handler()
	if err != nil {
		t.Fatal(err)
	}
	for want, u := range map[string]*models.Update{
		"membership": {ChatMember: &models.ChatMemberUpdated{}},
		"request":    {ChatJoinRequest: &models.ChatJoinRequest{}},
		"News":       {Message: &models.Message{ForumTopicCreated: &models.ForumTopicCreated{Name: "News"}}},
		"reaction":   {MessageReaction: &models.MessageReactionUpdated{}},
		"Post":       {ChannelPost: &models.Message{Text: models.Ptr("Post")}},
		"boost":      {ChatBoost: &models.ChatBoostUpdated{}},
	} {
		event = ""
		if err := h(context.Background(), u); err != nil || event != want {
			t.Fatal(want, event, err)
		}
	}
}

func TestQuiz(t *testing.T) {
	quiz, err := poll.New("Which number is even?", "3", "4").Quiz(1).Explanation("4 is divisible by 2").Anonymous(false).Build(models.NumericChatID(42))
	if err != nil {
		t.Fatal(err)
	}
	m := botmock.NewBot(t)
	app := bot.New(m.Client)
	var selected []int64
	app.OnPollAnswer(func(c *bot.Context) error {
		// Associate PollID with your stored quiz. An empty selection means a retraction.
		if answer := c.PollAnswer(); answer.PollID == "quiz-1" {
			selected = answer.OptionIDs
		}
		return nil
	})
	h, err := app.Handler()
	if err != nil {
		t.Fatal(err)
	}
	err = h(context.Background(), &models.Update{PollAnswer: &models.PollAnswer{PollID: "quiz-1", OptionIDs: []int64{1}}})
	if err != nil || len(selected) != 1 || selected[0] != 1 || quiz.Question == "" {
		t.Fatal(selected, err)
	}
}

func TestReceiptAfterRestart(t *testing.T) {
	file := filepath.Join(t.TempDir(), "receipts.json")
	handled := 0
	for range 2 {
		// Reopen only after the previous worker has stopped. Use the actual bot ID in production.
		dedup, err := bot.FileDeduplicate(file, 42, time.Hour)
		if err != nil {
			t.Fatal(err)
		}
		h := dedup(func(context.Context, *models.Update) error { handled++; return nil })
		if err := h(context.Background(), &models.Update{UpdateID: 12}); err != nil {
			t.Fatal(err)
		}
	}
	if handled != 1 {
		t.Fatal(handled)
	}
}

func TestInlineAndShipping(t *testing.T) {
	var calls []string
	client, err := botmock.New(func(method string, r *http.Request) (int, string) {
		calls = append(calls, method)
		return 200, `{"ok":true,"result":true}`
	})
	if err != nil {
		t.Fatal(err)
	}
	a := bot.New(client)
	a.OnInlineQuery(func(c *bot.Context) error { return c.AnswerInline() })
	a.OnShipping(func(c *bot.Context) error {
		q := c.ShippingQuery()
		if q.ShippingAddress == nil || q.ShippingAddress.CountryCode != "ES" {
			return c.RejectShipping("Destination unavailable")
		}
		return c.AnswerShipping(&models.ShippingOption{ID: "post", Title: "Post", Prices: []*models.LabeledPrice{{Label: "Shipping", Amount: 300}}})
	})
	h, err := a.Handler()
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range []*models.Update{
		{InlineQuery: &models.InlineQuery{ID: "search"}},
		{ShippingQuery: &models.ShippingQuery{ID: "quote", ShippingAddress: &models.ShippingAddress{CountryCode: "ES"}}},
	} {
		if err := h(context.Background(), u); err != nil {
			t.Fatal(err)
		}
	}
	if len(calls) != 2 || calls[0] != "answerInlineQuery" || calls[1] != "answerShippingQuery" {
		t.Fatal(calls)
	}
}
