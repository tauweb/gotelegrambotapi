# Bot cookbook

For complete programs and offline tests, see the [example index](examples/README.md).

Start with `go run ./cmd/tgkit init ../mybot` from the SDK checkout.
Run `go test -C ../mybot ./...` without a token. The generated project embeds
English and Spanish translations and reads BOT_TOKEN from the environment.
The independent recipes below use `app := bot.New(client)`. Register routes
before calling Start or building a webhook handler.

## 1. Share a menu between /start and a button

```go
func menu(c *bot.Context) error {
    kb, err := keyboard.Menu(keyboard.Line(keyboard.Action("Help", "help")))
    if err != nil { return err }
    return c.EditOrSend(bot.Message("Choose an action").Keyboard(kb))
}

func registerMenu(app *bot.App) {
    app.Use(bot.AutoRespond())
    app.Command("start", menu)
    app.Callback("help", func(c *bot.Context) error {
        return c.Alert("Use /start to reopen the menu")
    })
}
```

The [menu example](examples/app/main.go) also handles expired callbacks.

## 2. Browse a shop

```go
func shop(c *bot.Context) error {
    products := []string{"Sword", "Shield", "Boots", "Bow"}
    page := 1
    if c.Callback() != nil {
        n, err := c.ArgInt(0)
        if err != nil || n < 1 || n > len(products) {
            return c.Alert("Invalid page")
        }
        page = n
    }
    kb, err := (keyboard.Paginator{Page: page, Total: len(products), Prefix: "shop"}).Build()
    if err != nil { return err }
    return c.EditOrSend(bot.Message(products[page-1]).Keyboard(kb))
}
```

Register both `app.Command("shop", shop)` and `app.Callback("shop", shop)`.
Use AutoRespond. When the selected page is unchanged, handle
`tg.IsMessageNotModified(err)` as a successful no-op before returning.

## 3. Restrict an admin panel

```go
func adminPanel(app *bot.App, client *tg.Client, chatID int64) {
    check := bot.RequireAdmin(client, models.NumericChatID(chatID), nil, nil)
    admin := app.Group(check)
    admin.Command("panel", func(c *bot.Context) error {
        return c.SendText("Admin panel")
    })
}
```

Apply the same check to privileged callback handlers. A hidden command
can still be typed by a user.

## 4. Upload a document

```go
func report(c *bot.Context) error {
    return c.SendDocumentBytes([]byte("item,count\nbook,2\n"), "report.csv")
}
```

Use SendDocumentReader for a stream and close caller-owned readers yourself.
For the reverse direction see [download-file](examples/download-file).

## 5. Ask two questions

```go
func register(c *bot.Context) error {
    return c.Ask("Your name?", func(answer *bot.Context) error {
        name := answer.Text()
        return answer.Ask("Your city?", func(city *bot.Context) error {
            return city.ReplyHTMLf("Name %s, city %s", name, city.Text())
        })
    })
}
```

Register with `app.Command("register", register)`. Capture the needed values
only. Each step receives a fresh Context. An active /cancel clears the step.
Other commands bypass the pending question. A failed step can be retried.
Sessions expire after app.AskTimeout (default five minutes). Use the
[Conversation API](bot/conversation.go) with fsm.File for restart recovery.

## 6. Verify and fulfill Telegram Stars orders

```go
func payments(app *bot.App, find func(string) *bot.StarOrder, store bot.StarFulfillment) {
    app.OnPreCheckout(func(c *bot.Context) error {
        order := find(c.PreCheckoutQuery().InvoicePayload)
        _, err := c.CheckStars(order, "Order unavailable")
        return err
    })
    app.OnPayment(func(c *bot.Context) error {
        order := find(c.Payment().InvoicePayload)
        if order == nil { return errors.New("unknown order") }
        _, err := c.FulfillStars(*order, store)
        return err
    })
}
```

Load orders from your server. The store must grant and deduplicate the
purchase atomically. See the [Stars flow](bot/stars_flow.go) for the contract.

## 7. Serve a webhook

```go
func webhook(app *bot.App, secret string) (http.Handler, error) {
    handle, err := app.Handler()
    if err != nil { return nil, err }
    return updates.Webhook(updates.WebhookOptions{
        SecretToken: secret, RequireJSON: true, MaxBodyBytes: 2 << 20,
    }, handle)
}
```

Build once and reuse the handler. Register the URL and matching secret
separately. See [webhook](examples/webhook) for server shutdown.

## 8. Authorize a single route

```go
func privateReport(app *bot.App, ownerID int64) {
    app.Command("report", report, bot.Authorize(bot.FromUser(ownerID)))
}
```

Use a trusted owner ID. Group and route middleware also run on Ask answers.

## 9. Localize a reply

```go
func greetings(app *bot.App) error {
    catalog, err := i18n.New("en", i18n.Messages{
        "en": {"hello": "Hello, {{.}}!"},
        "es": {"hello": "¡Hola, {{.}}!"},
    })
    if err != nil { return err }
    app.Use(i18n.Auto(catalog))
    app.Command("hello", func(c *bot.Context) error {
        return c.ReplyT("hello", c.Sender().FullName())
    })
    return nil
}
```

SendT and ReplyT always send literal text. Use AlertT for callbacks.
Language lookup uses the user's language tag, parent tags and the fallback.

## 10. Test a menu without Telegram

```go
func TestMenu(t *testing.T) {
    mock := botmock.NewBot(t)
    app := bot.New(mock.Client)
    registerMenu(app)
    mock.Bind(app.Handler())
    mock.SendCommand("/start")
    mock.ExpectText("Choose an action")
    mock.ExpectKeyboard(keyboard.Inline(keyboard.Row(keyboard.Callback("Help", "help"))))
    mock.Click("help")
    mock.ExpectAnswer("Use /start to reopen the menu", true)
}
```

The scenario helper handles sendMessage, editMessageText and answerCallbackQuery.
Use botmock.New for custom methods, simulated transport errors and concurrent tests.
