package patterns_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	tg "github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/bot"
	"github.com/tauweb/gotelegrambotapi/botmock"
	"github.com/tauweb/gotelegrambotapi/keyboard"
	"github.com/tauweb/gotelegrambotapi/models"
)

// Use value modifiers on a shared action and validate the entire layout once.
func TestKeyboardGallery(t *testing.T) {
	choose := keyboard.Action("Choose", "choose")
	items := []keyboard.ButtonAction{
		choose.Text("Small").DataInt64(1).Primary(),
		choose.Text("Large").DataInt64(2).Success(),
		choose.Text("Custom").DataEncoded("size:custom"),
	}
	kb, err := keyboard.NewMenu().Grid(2, items...).Row(keyboard.Action("Close", "close").Danger()).Build()
	if err != nil {
		t.Fatal(err)
	}
	if len(kb.InlineKeyboard) != 3 {
		t.Fatal(kb)
	}
	mock := botmock.NewBot(t)
	app := bot.New(mock.Client)
	app.Command("sizes", func(c *bot.Context) error { return c.Send(bot.Message("Size").Keyboard(kb)) })
	app.Button(choose, func(c *bot.Context) error {
		if len(c.Args()) == 1 {
			if id, err := c.ArgInt64(0); err == nil && (id == 1 || id == 2) {
				return c.Answer("Selected")
			}
			if value, err := c.ArgDecoded(0); err == nil && value == "size:custom" {
				return c.Alert("Enter a custom size")
			}
		}
		return c.Alert("Invalid size")
	})
	app.Callback("close", func(c *bot.Context) error { return c.Edit("Closed") })
	mock.Bind(app.Handler())
	mock.SendCommand("sizes")
	mock.ExpectKeyboard(kb)
	mock.Click(*kb.InlineKeyboard[0][1].CallbackData)
	mock.ExpectAnswer("Selected", false)
	mock.Click(*kb.InlineKeyboard[1][0].CallbackData)
	mock.ExpectAnswer("Enter a custom size", true)
	mock.Click("close")
	mock.ExpectText("Closed")
}

func TestSpecialButtons(t *testing.T) {
	inline, err := keyboard.NewInline().
		URL("Docs", "https://example.org/docs").Login("Sign in", "https://example.org/login").Row().
		Query("Share", "guide").QueryChat("Here", "guide").Row().
		CopyText("Copy code", "HELLO").WebApp("Open", "https://example.org/app").BuildChecked()
	if err != nil {
		t.Fatal(err)
	}
	// Request buttons produce structured messages. Text handlers cannot verify identity.
	requests := []*models.KeyboardButton{
		keyboard.RequestContact("Share contact"), keyboard.RequestLocation("Share location"),
		keyboard.RequestPoll("Create poll"), keyboard.RequestUser("Select user", models.KeyboardButtonRequestUsers{RequestID: 1}),
		keyboard.RequestChat("Select group", models.KeyboardButtonRequestChat{RequestID: 2}),
	}
	rows, err := keyboard.Split(2, requests)
	if err != nil {
		t.Fatal(err)
	}
	reply := keyboard.Reply(rows...)
	if err := keyboard.ValidateReply(reply); err != nil {
		t.Fatal(err)
	}
	// Send these in separate messages. The bot must be configured for the selected services.
	for _, b := range []*bot.MessageBuilder{bot.Message("Links").Keyboard(inline), bot.Message("Actions").ReplyKeyboard(reply)} {
		if _, err := json.Marshal(b.Build(models.NumericChatID(1))); err != nil {
			t.Fatal(err)
		}
	}
}

func TestMenuPublication(t *testing.T) {
	// A real PublishCommands call replaces the menu in its target scope.
	client, err := botmock.New(func(method string, r *http.Request) (int, string) {
		var p tg.SetMyCommandsParams
		if method != "setMyCommands" || json.NewDecoder(r.Body).Decode(&p) != nil || len(p.Commands) != 1 || p.Commands[0].Command != "help" {
			t.Fatal(method, p)
		}
		return 200, `{"ok":true,"result":true}`
	})
	if err != nil {
		t.Fatal(err)
	}
	a := bot.New(client)
	a.Command("help", func(c *bot.Context) error { return c.Reply("Welcome") }).Description("Open help")
	a.Command("private", func(c *bot.Context) error { return c.Reply("Private") }, bot.Authorize(bot.FromUser(42)))
	opts := bot.MenuOptions{LanguageCode: "en", Scope: models.Ptr(models.NewBotCommandScope(&models.BotCommandScopeAllPrivateChats{}))}
	if err := a.PublishCommands(context.Background(), opts); err != nil {
		t.Fatal(err)
	}
}
