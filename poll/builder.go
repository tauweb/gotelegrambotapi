// Package poll builds plain-text Telegram polls and quizzes.
package poll

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/models"
)

// Builder produces independent SendPollParams for each Build call.
type Builder struct {
	question                     string
	options                      []string
	anonymous, multiple, shuffle *bool
	period                       *time.Duration
	quiz                         bool
	correct                      []int64
	explanation                  *string
}

func New(question string, options ...string) *Builder {
	return &Builder{question: question, options: slices.Clone(options)}
}

func (b *Builder) Option(text string) *Builder      { b.options = append(b.options, text); return b }
func (b *Builder) Anonymous(enabled bool) *Builder  { b.anonymous = &enabled; return b }
func (b *Builder) Multiple(enabled bool) *Builder   { b.multiple = &enabled; return b }
func (b *Builder) Shuffle(enabled bool) *Builder    { b.shuffle = &enabled; return b }
func (b *Builder) OpenFor(d time.Duration) *Builder { b.period = &d; return b }

// Quiz selects correct answers by zero-based index in original option order.
// Multiple correct answers enable multiple selection unless explicitly disabled.
func (b *Builder) Quiz(correct ...int64) *Builder {
	b.quiz = true
	b.correct = slices.Clone(correct)
	return b
}

func (b *Builder) Explanation(text string) *Builder { b.explanation = &text; return b }

func copyValue[T any](v *T) *T {
	if v == nil {
		return nil
	}
	return models.Ptr(*v)
}

func valid(s string, max int) bool {
	return utf8.ValidString(s) && strings.TrimSpace(s) != "" && utf8.RuneCountInString(s) <= max
}

// Build validates the builder fields. Call SendPoll separately to publish.
func (b *Builder) Build(chat models.ChatID) (*gotelegrambotapi.SendPollParams, error) {
	if !valid(b.question, 300) {
		return nil, errors.New("poll: expected a question of 1-300 characters")
	}
	if len(b.options) < 1 || len(b.options) > 12 {
		return nil, errors.New("poll: expected 1-12 options")
	}
	p := &gotelegrambotapi.SendPollParams{ChatID: chat, Question: b.question, IsAnonymous: copyValue(b.anonymous), AllowsMultipleAnswers: copyValue(b.multiple), ShuffleOptions: copyValue(b.shuffle)}
	for i, s := range b.options {
		if !valid(s, 100) {
			return nil, fmt.Errorf("poll: option %d must have 1-100 characters", i)
		}
		p.Options = append(p.Options, &models.InputPollOption{Text: s})
	}
	if b.period != nil {
		d := *b.period
		if d%time.Second != 0 || d < 5*time.Second || d > 2628000*time.Second {
			return nil, errors.New("poll: duration must be 5-2628000 whole seconds")
		}
		p.OpenPeriod = models.Ptr(int64(d / time.Second))
	}
	if b.explanation != nil {
		s := *b.explanation
		if !b.quiz || !utf8.ValidString(s) || utf8.RuneCountInString(s) > 200 || strings.Count(s, "\n") > 2 {
			return nil, errors.New("poll: quiz explanation must fit 200 characters and two line breaks")
		}
		p.Explanation = copyValue(b.explanation)
	}
	if b.quiz {
		ids := slices.Clone(b.correct)
		if len(ids) == 0 {
			return nil, errors.New("poll: quiz requires correct answers")
		}
		slices.Sort(ids)
		for i, id := range ids {
			if id < 0 || id >= int64(len(b.options)) || i > 0 && ids[i-1] == id {
				return nil, fmt.Errorf("poll: invalid or duplicate answer index %d", id)
			}
		}
		if len(ids) > 1 {
			if b.multiple != nil && !*b.multiple {
				return nil, errors.New("poll: multiple correct answers require multiple selection")
			}
			p.AllowsMultipleAnswers = models.Ptr(true)
		}
		p.Type = models.Ptr(models.PollTypeQuiz)
		p.CorrectOptionIDs = &ids
	}
	return p, nil
}
