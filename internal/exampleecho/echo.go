// Package exampleecho shares the handler used by the runnable examples.
package exampleecho

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/bot"
	"github.com/tauweb/gotelegrambotapi/keyboard"
	"github.com/tauweb/gotelegrambotapi/models"
	"github.com/tauweb/gotelegrambotapi/updates"
)

const (
	acknowledge = "echo:ack"
	showDetails = "echo:details"
	backToMenu  = "echo:back"
)

// API is the subset of the SDK used by the shared demo handler.
type API interface {
	SendMessage(context.Context, *gotelegrambotapi.SendMessageParams) (*models.Message, error)
	AnswerCallback(context.Context, *models.CallbackQuery, string, bool) error
	EditCallbackText(context.Context, *models.CallbackQuery, string, *models.InlineKeyboardMarkup) (models.MessageOrTrue, error)
}

// Handler builds the same update handler for both delivery examples.
func Handler(client API) (updates.Handler, error) {
	router, err := bot.NewRouter(
		bot.Route{Match: bot.CallbackData(acknowledge), Handle: func(ctx context.Context, update *models.Update) error {
			log.Print("received Acknowledge callback")
			err := client.AnswerCallback(ctx, update.CallbackQuery, "Got it!", true)
			if err == nil {
				log.Print("answered Acknowledge callback")
			}
			return err
		}},
		bot.Route{
			Match: bot.Any(bot.CallbackData(showDetails), bot.CallbackData(backToMenu)),
			Handle: func(ctx context.Context, update *models.Update) error {
				return editMenu(ctx, client, update.CallbackQuery)
			},
		},
		bot.Route{Match: hasEchoText, Handle: func(ctx context.Context, update *models.Update) error {
			msg := update.Message
			markup := models.NewReplyMarkup(menuKeyboard(false))
			_, err := client.SendMessage(ctx, &gotelegrambotapi.SendMessageParams{
				ChatID:      models.Ptr(models.NumericChatID(msg.Chat.ID)),
				Text:        *msg.Text,
				ReplyMarkup: &markup,
			})
			return err
		}},
	)
	if err != nil {
		return nil, err
	}
	return bot.Chain(router.Handle, requestTimeout), nil
}

func menuKeyboard(details bool) *models.InlineKeyboardMarkup {
	change := keyboard.Callback("Details", showDetails)
	if details {
		change = keyboard.Callback("Back", backToMenu)
	}
	return keyboard.Inline(keyboard.Row(keyboard.Callback("Acknowledge", acknowledge), change))
}

func editMenu(ctx context.Context, client API, query *models.CallbackQuery) error {
	details := *query.Data == showDetails
	text := "Echo menu"
	if details {
		text = "This menu was edited in place."
	}
	if err := client.AnswerCallback(ctx, query, "", false); err != nil {
		return err
	}
	_, err := client.EditCallbackText(ctx, query, text, menuKeyboard(details))
	if errors.Is(err, gotelegrambotapi.ErrCallbackMessageUnavailable) {
		return nil
	}
	return err
}

func hasEchoText(update *models.Update) bool {
	msg := update.Message
	return msg != nil && msg.Chat != nil && msg.Text != nil && *msg.Text != "" &&
		(msg.From == nil || !msg.From.IsBot)
}

func requestTimeout(next updates.Handler) updates.Handler {
	return func(ctx context.Context, update *models.Update) error {
		ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		return next(ctx, update)
	}
}
