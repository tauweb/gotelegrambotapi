// Command todo-bot runs a personal task list over Telegram long polling.
package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"unicode/utf8"

	"github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/bot"
	"github.com/tauweb/gotelegrambotapi/models"
	"github.com/tauweb/gotelegrambotapi/updates"
)

type task struct {
	ID   string `json:"id"`
	Text string `json:"text"`
	Done bool   `json:"done"`
}

type todoBot struct {
	client *gotelegrambotapi.Client
	path   string
	tasks  map[int64][]task
}

func main() {
	if err := run(); err != nil && !errors.Is(err, context.Canceled) {
		log.Fatal(err)
	}
}

func run() error {
	client, err := gotelegrambotapi.New(gotelegrambotapi.Config{Token: os.Getenv("BOT_TOKEN")})
	if err != nil {
		return err
	}
	path := os.Getenv("TODO_FILE")
	if path == "" {
		path = "todo-tasks.json"
	}
	tasks, err := loadTasks(path)
	if err != nil {
		return err
	}
	app := &todoBot{client: client, path: path, tasks: tasks}
	router, err := bot.NewRouter(
		bot.Route{Match: bot.All(bot.InChat(models.ChatTypePrivate), bot.Any(
			bot.Command("start", ""), bot.Command("tasks", ""), bot.Command("add", ""),
		)), Handle: app.command},
		bot.Route{Match: bot.CallbackPrefix("todo"), Handle: app.callback},
	)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	// Poll dispatches serially, so the in-memory task map needs no mutex.
	_, err = updates.Poll(ctx, client, 0, updates.PollOptions{
		AllowedUpdates: updates.Allow(updates.Message, updates.CallbackQuery),
	}, router.Handle)
	return err
}

func (b *todoBot) command(ctx context.Context, update *models.Update) error {
	msg := update.Message
	if msg.From == nil || msg.From.IsBot {
		return nil
	}
	chatID := models.NumericChatID(msg.Chat.ID)
	cmd, _ := bot.ParseCommand(msg)
	tasks := b.tasks[msg.From.ID]
	if cmd.Name == "add" {
		title := strings.Join(strings.Fields(cmd.Args), " ")
		switch {
		case title == "" || utf8.RuneCountInString(title) > 80:
			_, err := b.client.SendText(ctx, chatID, "Use /add followed by a task of up to 80 characters.")
			return err
		case len(tasks) >= 10:
			_, err := b.client.SendText(ctx, chatID, "Delete a task before adding another (limit: 10).")
			return err
		}
		var id [8]byte
		if _, err := rand.Read(id[:]); err != nil {
			return err
		}
		tasks = append(tasks, task{ID: hex.EncodeToString(id[:]), Text: title})
		if err := b.save(msg.From.ID, tasks); err != nil {
			return err
		}
	}
	text, buttons := renderTasks(tasks)
	markup := models.NewReplyMarkup(buttons)
	_, err := b.client.SendMessage(ctx, &gotelegrambotapi.SendMessageParams{
		ChatID: &chatID, Text: text, ReplyMarkup: &markup,
	})
	return err
}

func (b *todoBot) callback(ctx context.Context, update *models.Update) error {
	q := update.CallbackQuery
	if q.From == nil || q.Message == nil {
		return b.client.AnswerCallback(ctx, q, "Open /tasks in a private chat.", false)
	}
	msg, ok := q.Message.Variant().(*models.Message)
	if !ok || msg.Chat == nil || msg.Chat.Type != models.ChatTypePrivate || msg.Chat.ID != q.From.ID {
		return b.client.AnswerCallback(ctx, q, "This task list is not yours.", true)
	}
	args, ok := bot.CallbackArgs(q, "todo")
	if !ok || len(args) != 2 {
		return b.client.AnswerCallback(ctx, q, "Unknown action.", false)
	}
	tasks, found := changeTask(b.tasks[q.From.ID], args[0], args[1])
	if !found {
		return b.client.AnswerCallback(ctx, q, "Task not found. Open /tasks to refresh.", false)
	}
	if err := b.save(q.From.ID, tasks); err != nil {
		_ = b.client.AnswerCallback(ctx, q, "Could not save your task list.", true)
		return err
	}
	if err := b.client.AnswerCallback(ctx, q, "", false); err != nil {
		return err
	}
	text, buttons := renderTasks(tasks)
	_, err := b.client.EditCallbackText(ctx, q, text, buttons)
	if gotelegrambotapi.IsMessageNotModified(err) {
		return nil
	}
	return err
}
