package poll

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/tauweb/gotelegrambotapi/botmock"
	"github.com/tauweb/gotelegrambotapi/models"
)

func TestQuizWire(t *testing.T) {
	ids := []int64{2, 0}
	b := New("Prime numbers?", "2", "4").Option("3").Quiz(ids...).Explanation("2 and 3").Shuffle(true).Anonymous(false).OpenFor(time.Minute)
	first, err := b.Build(models.NumericChatID(1))
	if err != nil {
		t.Fatal(err)
	}
	first.Options[0].Text = "changed"
	(*first.CorrectOptionIDs)[0] = 9
	*first.IsAnonymous = true
	p, err := b.Build(models.NumericChatID(1))
	if err != nil || ids[0] != 2 || p.Options[0].Text != "2" {
		t.Fatal(err)
	}
	c, err := botmock.New(func(method string, r *http.Request) (int, string) {
		var raw map[string]json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&raw); err != nil || method != "sendPoll" {
			t.Fatal(method, err)
		}
		for k, v := range map[string]string{"type": `"quiz"`, "correct_option_ids": "[0,2]", "allows_multiple_answers": "true", "is_anonymous": "false", "shuffle_options": "true", "open_period": "60", "explanation": `"2 and 3"`} {
			if string(raw[k]) != v {
				t.Fatalf("%s: %s", k, raw[k])
			}
		}
		return 200, `{"ok":true,"result":{"message_id":10}}`
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = c.SendPoll(context.Background(), p); err != nil {
		t.Fatal(err)
	}
}

func TestBoundaries(t *testing.T) {
	chat := models.NumericChatID(1)
	p, err := New(strings.Repeat("é", 300), strings.Repeat("😀", 100)).OpenFor(5 * time.Second).Build(chat)
	if err != nil || p.Type != nil || p.CorrectOptionIDs != nil || p.AllowsMultipleAnswers != nil {
		t.Fatal(err)
	}
	for i, b := range []*Builder{
		New("q"), New(" ", "x"), New("q", ""), New("q", slices.Repeat([]string{"a"}, 13)...),
		New("q", "a").Quiz(), New("q", "a").Quiz(-1), New("q", "a").Quiz(1), New("q", "a").Quiz(0, 0),
		New("q", "a", "b").Quiz(0, 1).Multiple(false), New("q", "a").Explanation("x"),
		New("q", "a").Quiz(0).Explanation("a\nb\nc\nd"), New("q", "a").OpenFor(5500 * time.Millisecond),
		New("q", "a").OpenFor(2628001 * time.Second),
	} {
		if _, err := b.Build(chat); err == nil {
			t.Errorf("accepted case %d", i)
		}
	}
}
