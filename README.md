# Telegram Bot API for Go

Licensed under the [MIT License](LICENSE).

An independent Go 1.23+ client for the [Telegram Bot API](https://core.telegram.org/bots/api).
The v0.2.0 preview targets Bot API 10.5. JSON and streaming
multipart transports are implemented, and Go declarations are generated for the
pinned schema. Tagged families such as inline results, reactions, members,
media, and rich blocks have typed variants and preserve unknown variants as
raw JSON. RichText also accepts strings and nested sequences, while message
accessibility and inline content use their documented JSON shapes.
The module and its root package are named `gotelegrambotapi`. The module path is
`github.com/tauweb/gotelegrambotapi`.

Start with the [interactive guide and offline examples](examples/README.md)
or use the [cookbook](COOKBOOK.md) for ten short recipes.

## High-level bot API (v0.2.0 preview)

The [menu example](examples/app/main.go) uses the local SDK. Set
`TELEGRAM_BOT_TOKEN` and run `go run ./examples/app` with a dedicated
development bot. The example starts long polling and handles /start.

```go
app := bot.New(client)
app.Use(bot.Recover, bot.AutoRespond())
app.Command("start", func(c *bot.Context) error {
    return c.Reply("Welcome")
})
app.OnText(func(c *bot.Context) error {
    return c.SendText("Try /start")
})
return app.Start(ctx)
```

- Configure routes before starting. Set `app.Username` without @ for
  addressed commands. Text, photo and document routes handle new messages.
  Text excludes commands. `OnUnknownCommand` handles unmatched commands
  addressed to this bot or without a username. `OnUnhandled` runs last.
- `Handler()` validates registrations and returns a reusable handler for
  webhooks or `updates.PollFromCursor`. `Start` uses `app.PollOptions`
  (initially `updates.DefaultPollOptions()`), runs startup hooks and polls
  from offset zero. Shutdown hooks share a ten-second deadline by default.
  `OnError` observes update errors. They still reach the delivery layer.
- Use `keyboard.Action(label, id)` with `app.Button` and check the error
  from `WithData(args...)`. IDs and arguments cannot contain colons.
  Callback data is limited to 64 bytes. Validate arguments and permissions
  in the handler. `ArgInt64(0)` reads the first numeric argument.
- `AutoRespond()` sends a silent acknowledgement after a bound callback
  handler unless it already used `Ack`, `Answer` or `Alert`. Call `Ack`
  before slow work. Raw client calls bypass tracking. A failed automatic
  response can cause redelivery, so make side effects idempotent.
- `EditOrSend` and `EditOrReply` edit callback targets and propagate edit
  failures. `RemoveKeyboard` removes inline markup. `DeleteAfter` waits
  synchronously and respects cancellation.
- Read update data with `Message`, `Sender`, `Chat`, `Callback`, `Payment`,
  `ThreadID`, `Text`, `Entities`, `Data` and `Args`. Missing objects return
  nil. For typed middleware data, create a shared `key := bot.NewKey[int]()`,
  pass `key.With(ctx, value)` to the next handler and read `key.Get(c)`.

### Grouped routes and command menus

```go
admin := app.Group(bot.Authorize(bot.FromUser(adminID)))
admin.Command("stats", stats)
app.Command("help", help).Description("Show help")
app.SyncCommands(bot.MenuOptions{LanguageCode: "en"})
```

Groups can be nested. Global middleware wraps group middleware. Route IDs
must be unique across groups. Only commands with descriptions are published.
Calling `SyncCommands()` schedules replacement of the default Telegram menu
at startup. Pass one or more `MenuOptions` to target a language or `Scope`.
Each target receives the same descriptions. For webhook delivery, call
`app.PublishCommands(ctx, opts)` explicitly. Menu visibility does not grant access.

Additional handlers include `OnSticker`, `OnVideo`, `OnVoice`, `OnContact`,
`OnLocation`, `OnPayment`, `OnNewMember`, `OnLeftMember`, `OnEditedMessage`,
`OnInlineQuery` and `OnReaction`. The last handles both individual and
aggregate reactions. Configure the desired update types in the delivery layer.

### Reusable buttons and routing

Explore the [keyboard lab](examples/keyboards/README.md) with
`go test -v ./examples/keyboards` or run `go run ./examples/keyboards`
with BOT_TOKEN set for a dedicated test bot.

```go
item := keyboard.Action("Details", "item")
back := keyboard.Action("Back", "back")
help := keyboard.Text("Help")
app.ReplyButton(help, showHelp)
app.Button(back, showMenu)
app.Button(item, func(c *bot.Context) error {
    id, err := c.ArgInt64(0)
    if err != nil || id < 1 || len(c.Args()) != 1 {
        return c.Alert("Invalid item")
    }
    return showItem(c, id)
})
app.OnCallback(func(c *bot.Context) error {
    return c.Alert("Menu expired. Try /start")
})

kb, err := keyboard.NewMenu().
    Grid(2, item.Text("Sword").DataInt64(101), item.Text("Shield").DataInt64(102)).
    Row(back.Primary()).
    Build()
```

Attach the result with `bot.Message("Shop").Keyboard(kb)` after checking
`err`. For a fixed layout use `keyboard.Menu(keyboard.Line(item, back))`.
Action modifiers return copies. `Primary`, `Success`, `Danger` and `Icon`
style individual actions. `Data` replaces arguments. For a single argument
containing colons, pair `DataEncoded` with `ArgDecoded(0)`. The 64-byte
limit applies after encoding. Read the raw callback with `Data()`, the ID
with `Action()` and the remaining string with `Payload()`.

Use `keyboard.Split(width, buttons)` for either button type. To mix callback
buttons with links, login, copy, Web Apps or inline queries use `NewInline`
and `BuildChecked()`. The reply builder supports `Persistent`, `Selective`,
`Placeholder`, `RequestLocation`, `RequestPoll`, `RequestUser`, `RequestChat`
and `BuildChecked()`. The original `Build()` methods remain unchecked.

Reply labels match ordinary text before `OnText`. Anyone can type the
label. Check permissions independently. Use `OnContact` and `OnLocation`
for special requests. Known callbacks precede `OnCallback`. Specific media
handlers precede `OnMedia`. Each update selects at most one route.
Use `RemoveInlineKeyboard()` to edit inline markup, `RemoveReplyKeyboard(text)`
to dismiss a custom keyboard and `ForceReply(text)` to prompt for input.

Pass middleware after the handler, for example `app.Button(item, details, auth)`.
Inside an App handler, `app.Trigger("help", c)` invokes a registered command
with the original update and its target group and route middleware.
Global middleware runs once. Nested triggers return an error.

Use `OnInlineQuery` with `AnswerInline`, `OnShipping` with `AnswerShipping`
or `RejectShipping`, and `OnPreCheckout` with `Accept` or `Reject`.
Validate the order before approval. Fulfill only after successful payment.
`OnTopic` handles topic lifecycle messages. `Topic()` returns creation data
only. Inspect the message for other topic events.

### Live routes and permissions

Use `App.Register` to install a filter on an already running app. Global
middleware and named commands, callbacks and replies retain precedence.
Live filters run in registration order before unknown commands and ordinary
event filters. The first matching route handles the update.

```go
need := models.AdminPermissions{CanDeleteMessages: true, CanRestrictMembers: true}
reg, err := app.Register(bot.CommandText("ExampleBot", "review"), review,
    bot.RequirePermissions(client, models.NumericChatID(-1001), need, nil))
if err != nil {
    return err
}
defer reg.Unregister()
```

The example checks membership in the fixed chat -1001. Every requested
grant is required. Owners pass and unknown roles fail. For a cached member,
use `member.Allows(need)`. An empty requirement still requires admin status.

For the lower-level router use `reg, err := router.Register(route)`.
Its live filters run after static filters and before the fallback.
`reg.Unregister()` succeeds once, including from the handler itself.
Updates already being dispatched may finish. Configure ordinary static
routes before starting the app. Live routes do not change Telegram menus.

### Explicit menu delivery

```go
target := bot.MenuTarget{ChatID: chatID, MessageID: messageID, Edit: edit}
return target.Send(ctx, client, bot.Message("Results").Keyboard(kb))
```

For a new message, the ID identifies the message to reply to. Zero sends
without a reply. Edits require a positive ID. An application with its own
queue can call `target.Deliver(transport, text, kb)` using `bot.MenuTransport`.
Both paths return edit errors without sending a duplicate. Handle callback
acknowledgement and authorization separately.

### Message filters, replies and typed callbacks

Use `bot.CommandText("ExampleBot", "help", "помощь")` for text commands
including aliases without entities. Use `bot.Command` to require Telegram's
command entity. `bot.MatchCommandText(text, username, names...)` returns
the parsed arguments for custom dispatchers. Compose `bot.TextExact`,
`bot.TextPrefix`, `bot.TextContains` or `bot.TextMatch(re.MatchString)`
with `bot.Any` and `bot.All`. These filters only match new text messages.

`c.MessageInfo()` and `bot.InspectMessage(msg)` expose common message fields.
Check `HasSender` before using `SenderID`. A reply can have a message ID
without a user. `bot.ReplySender(msg)` also reports a sender chat.

```go
action, fields, ok := bot.ParseCallback(c.Data(), 2, "order", "cancel")
if !ok {
    return nil
}
orderID, err := fields.Int64(0)
if err != nil {
    return err
}
page, err := fields.Int(1)
if err != nil {
    return err
}
return handleOrder(c, action, orderID, page)
```

Check ownership and permissions before acting on callback values.
The parser checks the action and field count. Numeric accessors reject
overflow and missing fields.

### Loading database pages

```go
result, err := keyboard.LoadPage(index, 10, func(limit, offset int) ([]Item, error) {
    return store.List(ctx, limit, offset)
})
if err != nil {
    return err
}
return render(result.Items, result.Index, result.HasNext)
```

The loader fetches one extra row and falls back to page zero once if a
nonzero page is empty. Use the returned index for buttons and offset for
row numbers. Invalid page parameters and storage errors are returned.

### Page navigation, text arguments and uploads

```go
kb, err := (keyboard.Paginator{
    Page: 2, Total: 141, PageSize: 10, Prefix: "shop",
}).Build()
if err != nil {
    return err
}
return c.EditOrSend(bot.Message("Shop").Keyboard(kb))
```

Paginator pages start at one. The earlier Page and Paginate helpers keep zero-based indexes. Without `PageSize`, `Total` is the page count. Set
`Window`, `Previous` and `Next` to customize navigation. Register
`app.Callback("shop", handler)` and validate `c.ArgInt64(0)` before fetching
items. The active page button also sends its page number.

Use `c.ReplyHTMLf("<b>%s</b>", name)` or `c.SendMarkdownV2f("*%s*", name)`.
The four Send and Reply formatting helpers accept string arguments for
`%s` and literal percent signs via `%%`. Keep templates trusted and use
placeholders only in ordinary text, outside attributes, code and link URLs.

Use `c.SendPhotoFile(path)`, `c.SendDocumentBytes(data, "report.pdf")` or
`c.SendVideoReader(reader, "clip.mp4")`. All three media types support
each input form. File helpers open and close trusted local paths. Callers
retain ownership of readers. Use the existing media methods for captions.

### Short dialogs, translations and testing

Use `c.Ask(prompt, next)` in an App route to wait for the next ordinary text
message from the same user in the same chat, business connection and topic.
Active dialogs reserve /cancel. Set `app.AskTimeout` before building a handler.
The default is five minutes per step. Sessions live in one handler instance
and expire automatically. Use Conversation for persisted state.
Reuse the handler across requests and keep dialog steps short.

Install `app.Use(i18n.Auto(catalog))` to enable `c.T`, `c.SendT`, `c.ReplyT`
and `c.AlertT`. Pass a translation key and optionally one template data object.
Translated messages bypass the client parse mode. The generated project
includes a working [botmock scenario](botmock/scenario.go).

## Client defaults and polling

For v0.2.0, import the root package as `tg` and use the
`models`, `bot` and `updates` subpackages. Configure the client once.

```go
client, err := tg.New(tg.Config{
    Token:       token,
    ParseMode:   models.ParseModeHTML,
    HTTPTimeout: 45 * time.Second,
    PollTimeout: 10 * time.Second,
})
if err != nil {
    return err
}
handle := bot.Bind(client, func(c *bot.Context) error {
    return c.Reply("<b>Ready</b>")
})
_, err = updates.Poll(ctx, client, 0, updates.DefaultPollOptions(), handle)
if errors.Is(err, context.Canceled) && ctx.Err() == context.Canceled {
    return nil
}
return err
```

- `HTTPTimeout` covers the entire HTTP request. A positive value overrides
  the timeout on a private copy of `HTTPClient`. Otherwise the supplied
  client's timeout is preserved, or the built-in client uses two minutes.
- `PollTimeout` sets the server wait in whole seconds (default 30).
  `PollOptions.TimeoutSeconds` overrides it. A finite HTTP timeout must
  exceed this wait. Leave room for network latency. Raw `GetUpdates` calls
  keep their own parameters.
- `DefaultPollOptions()` allows three retries for transient polling failures
  and rate limits with a retry delay up to 30 seconds. Zero-value options
  retain fail-fast behavior. Sending messages never retries automatically.
- For dependency injection, pass a concrete `*tg.Client` or embed
  `updates.PollingClient` in your interface. Wrappers should forward
  `PollTimeout() time.Duration` and `HTTPTimeout() time.Duration` to
  preserve client timeout settings.

Formatting defaults to plain text. A configured mode applies to typed
methods with top-level `parse_mode` for text or captions. Explicit modes,
entities (even an empty slice), raw `Call`, nested media and poll-specific
modes are left alone. Escape untrusted input or use
`client.WithoutParseMode().SendText(ctx, chatID, text)` for literal text.
Raw markup is sent in one request to avoid breaking tags. Use the entity
builder to split long formatted messages.

Bound handlers can override the default with `ReplyHTML`, `SendHTML`,
`ReplyMarkdownV2` and `SendMarkdownV2`. For custom replies,
`params, err := tg.ReplyTo(msg, text)` prepares editable send parameters
including the source topic and business connection. For stored IDs use
`bot.Message(text).ReplyTo(id)`. Both users and chat members expose
`FullName()`.

### Collect incoming albums

```go
collector, err := bot.NewAlbumCollector(bot.AlbumsOptions{
    Timeout: 2 * time.Second,
    OnAlbum: func(a bot.IncomingAlbum) error {
        return saveAlbum(a.ID, a.Caption(), a.Messages())
    },
})
if err != nil {
    return err
}
```

Call `collector.Add(msg)` for each incoming message. It returns false for
unrelated messages or after shutdown starts. Callbacks run serially after
a quiet period. Messages are sorted by ID. Stop producers first, then call
`collector.Shutdown(shutdownCtx)` with a fresh context to flush remaining
groups and retrieve the first callback error. A deadline stops waiting
while callbacks continue. Use `bot.Albums` for manual draining.

## Try the preview

To check a local checkout, run `go test -C examples/external-bot ./...` from the SDK
checkout to compile the [external bot](examples/external-bot) against local
sources. Install the tagged version in your Go module:

```sh
go get github.com/tauweb/gotelegrambotapi@v0.2.0
```

Import `github.com/tauweb/gotelegrambotapi` and supply a token from your
application configuration. See [compatibility](COMPATIBILITY.md) and
[release notes](CHANGELOG.md) for the scope of the preview.

```go
client, err := gotelegrambotapi.New(gotelegrambotapi.Config{Token: token})
if err != nil {
    return err
}
me, err := client.GetMe(ctx)
if err != nil {
    return err
}
fmt.Println(me.Username)
```

The client uses the standard library, accepts a caller-provided HTTP client
and supports a custom Bot API base URL. It never follows redirects or
automatically retries a call. Use `errors.As` with `*gotelegrambotapi.APIError`
to inspect Telegram's response parameters. `IsRateLimited` recognizes HTTP
or Bot API 429, and `RetryAfter` returns the wait Telegram supplied, if any.
`IsMessageNotModified` identifies an unchanged edit; the caller decides
whether to treat it as success.
Network failures use `*TransportError` without exposing the request URL.
Use `errors.Is` to recognize cancellation and timeouts. An invalid response
uses `*ProtocolError` and does not include the response body.

`DownloadFile(ctx, fileID, writer, DownloadOptions{MaxBytes: limit})` streams
the result of `getFile` from the configured API host. The default SDK limit
is 20 MiB. On failure the writer may contain a partial file; use a temporary
destination if only complete files should be visible. The client does not
follow redirects or open filesystem paths. With a local Bot API server
that returns absolute paths, call `GetFile` directly and handle the path
within a trusted storage boundary.

Use `DownloadFileWithInfo` when you also need the response's Content-Type.
An empty or generic content type can be handled by the application.

Wrap a concrete variant with `models.NewInlineQueryResult` or
`models.NewReactionType` (there are corresponding constructors for the other
tagged families). The wrapper sets Telegram's discriminator when
encoding. After decoding, use `Variant()` for a known variant or
`RawVariant()` for an unknown one.
For chat membership, `member.Status()` and `member.User()` expose common
fields without a type switch. Use `member.Variant()` for role-specific permissions.

`SendMediaGroup` accepts `[]models.MediaGroupItem`, a narrower set than
`InputMedia`. For example, wrap a photo with
`models.NewMediaGroupItem(&models.InputMediaPhoto{Media: "attach://photo"})`
and pass the matching attachment named `photo`.
Set `Upload.ContentType` when you know the file's MIME type; otherwise the
part uses `application/octet-stream`.

Use `models.PlainRichText` and `models.SequenceRichText` to compose rich
text with typed formatting objects. Use `models.NewInputMessageContent`
for inline message content. If an incoming object matches unrelated content
shapes, the decoder preserves its raw JSON rather than picking a variant.

Use `models.NewReplyMarkup` with an inline keyboard, reply keyboard,
keyboard removal, or force reply. Rich message attachments use
`models.NewRichMessageMediaItem`, which accepts only the alternatives
documented for rich messages. The generator rejects unreviewed unions
instead of silently substituting a raw JSON type.

For common inline buttons, the optional `keyboard` package composes rows
without requiring a router. It returns the same generated markup type:

```go
// Import github.com/tauweb/gotelegrambotapi/keyboard.
grid := keyboard.Inline(
    keyboard.Row(keyboard.Callback("Next", "page:2")),
    keyboard.Row(keyboard.URL("Docs", "https://example.com")),
)
markup := models.NewReplyMarkup(grid)
// Set SendMessageParams.ReplyMarkup to &markup.
// For EditMessageReplyMarkup, pass grid directly.
```

Rows can also take manually constructed buttons for less common actions.
Callback data is sent unchanged, and the application handles the query.
Set a button's optional `Style` to `models.Ptr(models.ButtonStyleSuccess)`
for green. The other styles are `ButtonStyleDanger` (red) and
`ButtonStylePrimary` (blue). Leave it nil for the default style.

For a custom reply keyboard, use
`keyboard.Reply(keyboard.ReplyRow(keyboard.Text("Help")))`.
Set optional fields such as `ResizeKeyboard` on the returned markup, then
wrap it with `models.NewReplyMarkup` as above. To remove the keyboard, wrap
`keyboard.RemoveReply()` instead. A text button sends a regular message,
not a callback query.

In a private chat with the bot, use an inline button to launch a Mini App
or a reply button to ask the user to share their phone number. Send each
keyboard in a separate message.

```go
app := keyboard.NewInline().WebApp("Open app", "https://example.com/app").Build()
contact := keyboard.NewReply().RequestContact("Share phone").Text("Skip").Resize().Build()
```

For explicit rows, use `keyboard.WebApp(label, url)` and
`keyboard.RequestContact(label)`. Use an HTTPS URL for the Mini App.

## Polls and quizzes

The optional `poll` package validates plain-text questions and options.
Build creates independent parameters without sending a request.

```go
params, err := poll.New("Which numbers are prime?", "2", "4", "7").
    Quiz(0, 2).Explanation("4 is divisible by 2.").
    Anonymous(true).Shuffle(true).OpenFor(time.Minute).
    Build(models.NumericChatID(chatID))
if err != nil { return err }
_, err = client.SendPoll(ctx, params)
return err
```

Correct indexes start at zero in the original option order. Multiple correct
answers enable multiple selection. For a regular poll omit Quiz and Explanation.
Use Multiple(true) to allow multiple votes. Set advanced fields such as media
or topic IDs on the returned SendPollParams before sending.

## Resource limits and outages

Set Config.MaxResponseBytes to cap each JSON response, including multipart
API results. Zero keeps the unlimited default. Check errors.Is with
ErrResponseTooLarge. File downloads keep their separate DownloadOptions.
An oversized response can follow a successful send. Retrying may duplicate it.

Pass the result of NewCircuitBreaker(5, 30*time.Second) to Config.Breaker
to open the circuit after five consecutive transport or HTTP 5xx failures.
Caller cancellation is ignored. Other HTTP responses reset the counter.
During cooldown calls return ErrCircuitOpen before network I/O. One request
probes recovery after cooldown. No request is replayed automatically.
Use separate clients if polling should continue during send outages.
Poll returns ErrCircuitOpen wrapped in its fetch error.

### Priority sends

The optional outbox package runs a single worker. Capacity bounds pending
jobs in addition to one active job. Higher numbers take priority among
pending jobs. Equal priorities run FIFO. The active job is never preempted.

```go
queue, err := outbox.New(100, 100*time.Millisecond)
if err != nil { return err }
defer queue.Shutdown(context.Background())
result, err := queue.Submit(ctx, 10, func(ctx context.Context) error {
    _, err := client.SendText(ctx, chatID, "Ready")
    return err
})
if err != nil { return err } // Includes ErrFull and ErrClosed.
return <-result
```

Use `queue.ScheduleAt(ctx, when, priority, send)` for a time.Time or
`queue.ScheduleAfter(ctx, delay, priority, send)` for a duration. Both
return the same result channel and admission error as Submit. For example:

```go
jobCtx, cancel := context.WithCancel(appCtx)
result, err := queue.ScheduleAfter(jobCtx, 5*time.Minute, 10, func(ctx context.Context) error {
    _, err := client.SendText(ctx, chatID, "Reminder")
    return err
})
if err != nil { cancel(); return err }
defer cancel()
return <-result
```

Future jobs reserve capacity without blocking ready sends. The time is the
earliest eligible instant; priority, worker availability and spacing still
apply. Shutdown waits even for future jobs. Cancel their contexts before
shutdown to discard them. Jobs do not survive restart.

Share the queue across producers. Keep job contexts alive until completion.
Shutdown closes admission and drains accepted jobs. Its deadline only limits
the wait. Cancel job contexts to interrupt pending work. Jobs live in memory.
Wait for the result before acknowledging an update that requires delivery.

### Recurring and persisted sends

Use one Schedule per file and process. Create the private parent directory
first. An empty path keeps the schedule in memory. Add tasks only when
creating them; OpenSchedule restores saved IDs on startup.

```go
s, err := outbox.OpenSchedule("reminders.json")
if err != nil { return err }
if _, exists := s.Get("daily"); !exists {
    err = s.Add(outbox.Task{ID: "daily", At: time.Now().Add(time.Hour),
        Every: 24*time.Hour, Payload: "Daily reminder"})
    if err != nil { return err }
}
return s.Run(appCtx, queue, func(ctx context.Context, task outbox.Task) error {
    _, err := client.SendText(ctx, chatID, task.Payload)
    return err
}, func(task outbox.Task, err error) {
    log.Printf("task %s failed: %v", task.ID, err)
})
```

Run blocks; use an application goroutine and cancel its context before
queue shutdown. From another goroutine call s.Cancel(id) to remove a task.
Every is a fixed duration (zero for one-shot), not a calendar rule.
Missed periods coalesce into one run. The next time or removal is saved
before invoking the handler. A crash or failed send can lose that occurrence;
there is no automatic replay. Storage errors stop Run. Keep payloads free
of secrets and supply the handler again on restart.

### Builders and route middleware

```go
keys := keyboard.NewInline().Callback("Yes", "yes").Callback("No", "no").
    Row().URL("Help", "https://example.org/help").Build()
return c.EditMessage(bot.Message("Status ").Bold("ready").NoPreview().Keyboard(keys))
```

EditMessage targets a callback. For a known chat and message, use
`b.BuildEdit(chatID, messageID)` with client.EditMessageText. Edits are
single messages. Use inline keyboards only and omit delivery options.
For new messages use `bot.Message("Choose").ReplyKeyboard(keyboard.NewReply().Text("OK").Resize().Build())`.

```go
limit, err := bot.AntiFlood(3, time.Second, nil)
if err != nil { return err }
guarded := bot.Chain(handler, bot.RouteLogging(nil, "moderate"), limit,
    bot.RequireAdmin(client, chatID, func(a *models.ChatMemberAdministrator) bool {
        return a.CanDeleteMessages
    }, denied))
```

Use static route labels. Each AntiFlood instance shares a per-sender
fixed window across its routes and chats. Use a denial handler to answer
throttled callbacks. Payment events bypass the limiter.

### Graceful shutdown

```go
return bot.Run(ctx, 10*time.Second, func(run context.Context) error {
    _, err := updates.Poll(run, client, 0, updates.PollOptions{}, handler)
    return err
}, queue.Shutdown)
```

Run cancels the service on interrupt, SIGTERM or parent cancellation.
For webhooks call bot.Serve inside the service. Stop and join background
workers in the service before returning. Cleanup hooks run in order with
a shared timeout starting after the service returns. Hooks and workers
must honor context cancellation. Cancel future jobs before draining.

## Receiving updates

### Record and replay

Use `updates.Record(writer, router.Handle)` to write decoded updates as JSON
lines before dispatch. A write error stops dispatch. Recordings may contain
personal data, payment information and repeated deliveries. Use a private
writer and define retention. The caller owns flushing and closing.

Use `updates.Replay(ctx, reader, 0, offlineHandler)` with a mock client.
Replay runs handlers in file order and stops on the first error. The default
line buffer limit is 2 MiB including the newline. Re-encoding typed models
may omit unrecognized nested fields. Replay does not simulate timing.

The decoder recognizes compact update envelopes starting with a numeric
`update_id` followed by a single `message` or `callback_query`. It validates
the whole payload before replacing the destination. Other shapes use the
generated field decoder, preserving unknown top-level fields and duplicate
key handling. App delivery still serializes turns for the same conversation.
A waiting channel is allocated only when deliveries overlap.

Run `go test -run '^$' -bench BenchmarkUpdate -benchmem .` to measure JSON
encoding, decoding and a single command route without network or storage I/O.

### Optional production settings

Use `PollOptions.MaxRetries` to retry consecutive transport failures and
HTTP 502–504 with jittered exponential delays from 500 ms up to 16 s.
This includes persistent transport errors. A successful fetch resets the
counter. Positive MaxRetries also caps retries enabled by RetryAfterLimit.
OnRetry receives the attempt (starting at 1) and delay. Sends never retry.

Config.BeforeRequest and AfterRequest observe JSON and multipart API calls,
excluding file downloads themselves. Hooks run inline and must be safe for
concurrent calls. RequestEvent contains no URL, payload or error text.

WebhookOptions.RequireJSON checks the media type. HandlerTimeout sets a
cooperative context deadline. Return an error on cancellation to request
redelivery. OnError receives decode and handler errors, which may contain
sensitive data. For queue delivery, commit the update to durable storage
before returning nil and deduplicate by bot and update ID.

Use `bot.Chain(router.Handle, bot.Recover, bot.WithUpdate)` for panic
recovery and context access. FromUser matches message senders and callback
authors. CallbackInt64 parses one signed argument without authorizing it.

EditText, Delete and AnswerCallbackText cover simple actions. SendPhotoUpload
and SendDocumentUpload take an Upload with Filename and Reader.
Compare snapshots with `go run ./cmd/botapi-schema diff old.json new.json`.
The report ignores source hashes and field order. Review Go signatures separately.

### Optional bot tools

Define menu commands and routes together. This example uses an existing
client and context. Calling SetMyCommands replaces the menu for the selected
scope and language. Apply authorization separately in the router.

```go
routes, menu, err := bot.CommandMenu("example_bot", bot.CommandRoute{
    Name: "help", Description: "Show help",
    Handle: bot.Bind(client, func(c *bot.Context) error {
        return c.Reply("Use /start to begin")
    }),
})
if err != nil { return err }
router, err := bot.NewRouter(routes...)
if err != nil { return err }
if _, err = client.SetMyCommands(ctx, menu); err != nil { return err }
_, err = updates.Poll(ctx, client, 0, updates.DefaultPollOptions(), router.Handle)
return err
```

Use `keyboard.Paginate` to render only the visible items. The callback receives
the original index. Use stable IDs for actions on mutable lists.

```go
grid, err := keyboard.Paginate([]string{"Red", "Green", "Blue"}, 0, 2, "page",
    func(i int, label string) []*models.InlineKeyboardButton {
        return keyboard.Row(keyboard.Callback(label, fmt.Sprintf("pick:%d", i)))
    })
```

For database-backed menus, fetch one extra row and use zero-based navigation.
The prefix includes the separator. Set `Data` to a custom callback formatter
when the page number belongs in the middle of the payload.

```go
items, more := keyboard.Window(rows, pageSize)
nav := keyboard.Navigation{
    Prefix: "inbox:",
    Previous: "Back", Next: "Next",
    Center: keyboard.Callback("Close", "close"),
}
buttons := nav.Row(page, more)
```

`format.SplitHTML(text, 4096)` returns independently formatted pages and an
error. It reserves UTF-16 units for markup, keeps entities intact and reopens
nested tags. Subtract the size of any repeated footer or page number first.
Use `format.UTF16Length` for that calculation. The input must be well-formed
Telegram HTML. An element too large to fit with its enclosing tags returns an
error. The splitter preserves whitespace and does not sanitize markup.

For parse modes, escape user input before combining it with trusted markup.
Use `format.HTML` between HTML tags and `format.MarkdownV2` for ordinary
MarkdownV2 text. Inside MarkdownV2 code use `format.Code`. For validated link
destinations use `format.LinkURL`. EntityBuilder takes unescaped text.

Create a standalone starter from this checkout with
`go run ./cmd/tgkit init ../mybot`. The target must be new. The generator uses a local module replacement when it can find SDK sources.
Pass the SDK directory explicitly as the last argument to select a checkout.
Without local sources the generated module requests v0.2.0.
Run `go test -C ../mybot ./...` to check the starter. Run `go mod vendor`
inside it before building the Docker image. Set BOT_TOKEN in the
environment and run `go run ./cmd/tgkit doctor` for an offline format check.
Add `--live` to call getMe and getWebhookInfo with a shared 10-second
timeout. The report omits the webhook URL and last error text.
Run the starter with `go run -C ../mybot .` on a dedicated polling bot.

Use the context adapter with the existing router:

```go
routes, err := bot.Group(bot.InChat(models.ChatTypePrivate), []bot.Route{
    {Match: bot.Command("start", ""), Handle: bot.Bind(client, func(c *bot.Context) error {
        return c.Send(bot.Message("Hello ").Bold("friend"))
    })},
}, bot.Logging(nil))
if err != nil { return err }
router, err := bot.NewRouter(routes...)
if err != nil { return err }
handle := bot.Chain(router.Handle, bot.Deduplicate(10*time.Minute), bot.Recover)
_, err = updates.Poll(ctx, client, 0, updates.PollOptions{
    Workers: 4, WorkerKey: bot.ChatKey,
}, handle)
return err
```

Inside a bound handler, use `c.SendText("Ready")` for the configured text mode or reuse
the message builder for formatted captions:

```go
caption := bot.Message("Result ").Code("42").Text(" ").Spoiler("details")
return c.SendPhoto(fileID, caption)
```

`SendVideo` and `SendDocument` use the same arguments. Pass nil for no caption.
The builder also supports Underline and Strikethrough. Use `c.Typing()` for
a single indicator or run `c.KeepTyping(ctx)` in a goroutine with a cancellable
child of c.Context. It refreshes every four seconds until cancellation or
an error. Cancel and wait for it to exit before sending the final reply.

Use delivery options on a message or caption. Only text messages support
`NoPreview()`. `ReplyTo` takes a message ID in the destination chat.

```go
return c.Send(bot.Message("Report").NewLine().Bold("Ready").
    Silent().Protect().NoPreview().ReplyTo(messageID))
```

Send 2–10 items together with formatted captions. Put delivery options on
the album. Audio and document groups must each contain only their own type.

```go
return c.SendAlbum(bot.Album().
    Photo(photoID, bot.Message("Trip").Bold(" highlights")).
    Video(videoID, nil).
    Silent())
```

For uploads, use `attach://name` and pass matching attachments after the
album. For low-level access, call `album.Build(chatID)` and pass the result
to `client.SendMediaGroup`.

Context.Send and Context.SendText split text over 4096 characters into
sequential messages, preserving builder formatting. Only the first part
replies to the target and only the last includes the keyboard. Sending stops
at the first error, which reports the number of confirmed parts. Retrying
the whole operation can duplicate messages. Reply, Edit, captions and the
low-level client retain their single-request behavior.

Send a one-time Telegram Stars invoice using a server-side order ID:

```go
return c.SendInvoice(bot.StarsInvoice("E-book", orderID, 50).
    Description("PDF edition"))
```

This only sends the invoice. Handle pre-checkout separately and verify
the buyer, payload, XTR currency and amount against your order. Deliver only
after verifying a successful_payment update. Persist telegram_payment_charge_id
and guard against duplicate fulfillment. See the [Stars payment flow](https://core.telegram.org/bots/payments-stars).

### Stars checkout and fulfillment

Accept updates.PreCheckoutQuery and updates.Message on an authenticated
update source. Load a trusted bot.StarOrder by its unique opaque payload
from your server. Never build the expected order from the incoming amount
or buyer. Check availability and order status before approval.

1. Within 10 seconds call `ok, err := c.CheckStars(order, "Order unavailable")`.
   Pass nil for unknown, expired or unavailable orders. A rejection returns
   false, nil when Telegram acknowledges it. Do not grant here.
2. On successful_payment, reload the order and call
   `granted, err := c.FulfillStars(*order, store)`. Keep completed orders
   available for replay checks. In a database, implement bot.StarFulfillment
   with one transaction for charge uniqueness, one-time order uniqueness
   and delivery. Keep receipts for refunds and reconciliation.
3. For a single host use `bot.StarJournal{Dir: privateDir, Grant: deliver}`
   with a pre-created persistent private directory per bot supporting hard
   links and directory sync. Completed duplicates return false, nil.
   Concurrent or unresolved attempts, failed grants and conflicting charges
   return bot.ErrStarReview. Check the receipt and actual entitlement before
   recovery. Never blindly retry or delete markers. A second charge for a
   one-time order needs merchant review for refund. Files are not pruned.
4. For subscriptions use `link, err := invoice.SubscriptionLink(ctx, client)`
   and set StarOrder.Subscription. Apply the maximum verified ExpiresAt,
   never add a period on replay. Keep the first receipt for
   `receipt.SetRenewal(ctx, client, false)`. True allows resumption.
   After authorization use `receipt.Refund(ctx, client)` for a specific
   charge. The application manages access changes and refund records.

Context.Reply replies to a source message. Edit and Answer target callbacks.
MessageBuilder.Build returns editable SendMessageParams. Group returns routes
to append in priority order. Deduplicate shares successful IDs only within
one wrapped handler and process. Use one instance per bot.

For restart recovery, call `mw, err := bot.FileDeduplicate(path, botID, time.Hour)`
and handle the error before passing mw to Chain. Use one instance per file
and a separate path from FSM state. Each successful update rewrites the
active receipt snapshot. Existing receipts keep their original expiration.
The file holds IDs and expiry times only. Failed saves return an error.
A crash between a side effect and saving its receipt can cause replay.

Workers process one fetched batch at a time. Equal keys run in order.
ChatKey groups events without message chats under zero. Checkpoints advance
only through the successful prefix after workers finish. Later successes
can replay after an error, cancellation or restart. Keep effects idempotent.
Use concurrency-safe handlers and wrap them in Recover for panic handling.

- `fsm.Open(path)` implements fsm.Store with atomic JSON snapshot replacement.
  Share one instance per local file. Each successful CompareAndSwap rewrites
  all sessions. Empty next state removes a session.
- `bot.Albums.Add(msg)` buffers media groups in memory. Periodically call
  `Drain(time.Second)` and flush with Drain(0) during shutdown. Late items can
  start another group. Persist before acknowledgment if loss is unacceptable.
- `broadcast.Send` takes recipients, a positive interval limiter and a send
  callback. Check both the returned error and report.Failures. Duplicate
  recipients are attempted separately.
- `miniapp.Auth(token, time.Minute, next)` expects Authorization with scheme
  `tma` and raw initData. Use miniapp.UserFromContext after validation.
  This authenticates the user only. Check permissions and replay separately.

- `fsm.Memory` stores one step per chat/user/thread key. Call
  `Transition(key, "", "name")` to start, check its boolean result and
  transition to the empty string to finish. Restarting clears all sessions.
- Share a `ratelimit.Limiter{Interval: 100 * time.Millisecond}` and call
  `Wait(ctx)` before each send. Stop on error. The interval is application policy.
- Chain `bot.Logging(logger)`, `bot.Recover` and `bot.Authorize(bot.FromUser(id))`
  in that order. Denied updates are acknowledged. Use `bot.Serve(ctx, server,
  timeout)` for plain HTTP behind a TLS proxy. Cancellation drains requests.
  Polling already stops via its context.
- `keyboard.Page(rows, 0, 5, "page")` displays five rows. Read the next index
  with `bot.CallbackInt64(query, "page")` and validate it against the user's data.
- `deeplink.Start` and `StartGroup` accept a username and a 1–64 character
  payload. Treat the received payload as untrusted.
- Verify raw Telegram Mini App initData on the server using
  `miniapp.Validate(raw, token, 5*time.Minute)`. Check the error before using
  returned fields. Enforce authorization and replay protection separately.
- `botmock.New` accepts a function returning HTTP status and Telegram JSON.
  See [optional_test.go](optional_test.go) for an offline example.

### Localized replies

Compile a trusted translation catalog once at startup. Share it across handlers.

```go
catalog, err := i18n.New("en", i18n.Messages{
    "en": {"hello": "Hello, {{.Name}}!"},
    "es": {"hello": "¡Hola, {{.Name}}!"},
})
if err != nil { return err }
welcome := bot.Bind(client, func(c *bot.Context) error {
    msg := c.Update.Message
    if msg == nil || msg.From == nil { return nil }
    text, err := catalog.Text(c.LanguageCode(), "hello", map[string]string{
        "Name": msg.From.FirstName,
    })
    if err != nil { return err }
    return c.Reply(text)
})
```

Use `i18n.Load("en", reader)` for a JSON object with the same language/key
structure. Pass nil as template data for static messages. Lookup tries the
requested tag, successively shorter tags and the configured default for each
key. Tags ignore case and accept underscores. Missing keys return an error
wrapping i18n.ErrMissing. Callback handlers use the pressing user's language.
Templates use Go text/template and produce plain text. Do not interpret
untrusted values as HTML or Markdown.

### Channel membership and administrator permissions

Use a fixed target chat for a subscription gate. Telegram only guarantees
[getChatMember](https://core.telegram.org/bots/api#getchatmember) for other
users when the bot is an administrator in that chat.

```go
channel := models.NumericChatID(-1001234567890)
gate := bot.RequireMember(client, channel, models.ChatMember.IsMember, denied)
handle := bot.Chain(router.Handle, gate)
```

The denied handler runs for nonmembers and missing user identities, including
messages sent on behalf of chats. Pass nil to acknowledge these silently.
Callbacks use the pressing user's ID. Restricted members count only when
is_member is true. This checks membership, not a payment or subscription tier.

Use models.ChatMember.IsAdmin for owners and administrators. Check specific
privileges directly with a trusted chat ID and the acting user's ID:

```go
ok, err := client.CheckMember(ctx, chat, userID, func(m models.ChatMember) bool {
    return m.HasAdminRights(func(a *models.ChatMemberAdministrator) bool {
        return a.CanDeleteMessages
    })
})
```

Owners pass explicit rights checks. Each lookup makes one API request.
Unknown roles, mismatched identities and API failures return errors. The
middleware invokes neither handler on lookup failure.

### Multi-step conversations

Wrap an existing router with a conversation handler. Use a dedicated store
per bot and conversation. The default key includes chat, sender and topic.
New messages and callbacks attached to accessible messages can advance a
session. Other updates go to the router. Override Key for custom routing.

```go
flow := bot.Conversation{
    Store: new(fsm.Memory),
    Start: bot.Command("register", username),
    Cancel: bot.Command("cancel", username),
    Begin: func(ctx context.Context, u *models.Update) (string, error) {
        _, err := client.ReplyText(ctx, u.Message, "What is your name?")
        return "name", err
    },
    Steps: map[string]bot.Step{
        "name": func(ctx context.Context, u *models.Update) (string, error) {
            if u.Message == nil || u.Message.Text == nil {
                return "name", nil
            }
            _, err := client.WithoutParseMode().ReplyText(ctx, u.Message, "Hello, "+*u.Message.Text)
            return "", err
        },
    },
}
handle, err := flow.Handler(router.Handle)
if err != nil { return err }
_, err = updates.Poll(ctx, client, 0, updates.PollOptions{}, handle)
return err
```

Return the current step to wait for more input or an empty name to finish.
Start restarts an active session. OnCancel optionally runs before clearing it.
Errors leave the previous step intact. Use fsm.Open for restart recovery.
Only the step name is persisted. Store application data separately and make
side effects idempotent. Share one handler across requests. Concurrent calls
for a key are serialized without guaranteeing webhook arrival order.

### Read a message and reply to its chat

This example uses an existing `client` from the setup above and a
cancellable `ctx`. It echoes incoming text to the same chat:

```go
// Import context and the SDK packages models and updates.
handle := func(ctx context.Context, update *models.Update) error {
    msg := update.Message
    if msg == nil || msg.Chat == nil || msg.Text == nil {
        return nil
    }

    chatID := models.NumericChatID(msg.Chat.ID)
    _, err := client.SendMessage(ctx, &gotelegrambotapi.SendMessageParams{
        ChatID: &chatID,
        Text:   "You wrote: " + *msg.Text,
    })
    return err
}

_, err = updates.Poll(ctx, client, 0, updates.PollOptions{
    AllowedUpdates: updates.Allow(updates.Message),
}, handle)
```

`msg.Chat.ID` is the ID of the chat, not the sender. `SendMessage`
returns the sent message and an error; this example ignores the message.
The same handler can also be passed to `updates.Webhook`.
When no message options are needed, use
`client.SendText(ctx, models.NumericChatID(msg.Chat.ID), "Hello!")`.
It returns the same typed result as `SendMessage`.
To reply to the source message instead of merely sending to its chat, call
`client.ReplyText(ctx, msg, "Got it!")`. It keeps the message's topic and
business connection when present.
For formatting, set `SendMessageParams.ParseMode` to
`models.Ptr(models.ParseModeHTML)` (or use `ParseModeMarkdownV2`).
For a typing indicator, pass `models.ChatActionTyping` as
`SendChatActionParams.Action`.
Use `models.PollTypeQuiz` for quizzes, `models.StickerFormatStatic` for
static sticker uploads, and compare `msg.Chat.Type` with
`models.ChatTypePrivate` for private chats.
Use `models.MessageEntityBotCommand` to identify a command entity,
`models.StickerTypeCustomEmoji` for a custom emoji sticker set, and
`models.CallbackQueryModeInline` to request inline message IDs from
`SetMySettings`. Leave optional modes nil to omit them.
Use `entity.TextFrom(text)` to read a span described by Telegram's
UTF-16 offsets without splitting an emoji or indexing a Go string by UTF-16.
To build formatted text without HTML, use an entity builder:

```go
var builder models.EntityBuilder
text, entities := builder.Text("Hello, ").Bold("friend").
    Text("! ").Link("Docs", "https://example.com").Build()
_, err = client.SendMessage(ctx, &gotelegrambotapi.SendMessageParams{
    ChatID: &chatID, Text: text, Entities: &entities,
})
```
Use `updates.Allow(updates.Message, updates.CallbackQuery)` to select
multiple events. The same helper works with `SetWebhookParams.AllowedUpdates`.
Use `nil` to omit the filter; `updates.Allow()` sends an empty array.

### Delivery and recovery

The optional `updates` package handles long polling and webhook delivery.
`updates.Poll` processes one update at a time and returns the next offset
on cancellation or failure. Telegram acknowledges an update when a later
`getUpdates` request uses a higher offset. Persist the returned offset and
make handlers idempotent if your application needs restart recovery.
Use `updates.DefaultPollOptions()` for up to three retries on transient
transport errors, HTTP 502–504 and eligible rate limits. To retry only rate
limits, set `updates.PollOptions{RetryAfterLimit: 30 * time.Second}` to retry
`getUpdates` on a 429 with an explicit positive `retry_after` of at most
30 seconds. A longer or missing delay returns the error, and cancellation
interrupts any wait. The client does not retry message sends or handlers.

For restart recovery, prefer `updates.PollFromCursor`. Persist both the
offset and the last successful handling time using its save callback.
If saving fails, polling stops before acknowledging that update. After
48 hours without processing an update, the helper restarts with a zero
offset instead of reusing an old ID. This is based on Telegram's documented
24-hour retention and its ability to choose a new ID after a week of
inactivity. The integer-only `Poll` cannot recover the timestamp from a
previous run.

`updates.Webhook` is an `http.Handler`. Pass the same secret used in your
`SetWebhook` call. Invalid or oversized requests are rejected and handler
errors return HTTP 500. The application still owns listener configuration,
webhook registration, and any queue or retry policy.

`models.Update.UnknownFields()` exposes a copy of unrecognized top-level
update fields. Re-encoding the update preserves those fields, so a proxy
can forward a future update without upgrading first.

For ordered dispatch, the optional `bot` package provides
`bot.NewRouter(bot.Route{Match: filter, Handle: handler}, ...)`.
Pass `router.Handle` to polling or webhook setup. The first matching route
wins; a route without a filter is a fallback and must come last. Handlers
and filters shared by webhook requests must be safe to run concurrently.
Use `bot.Command("start", username)` for a leading Telegram command and
`bot.CallbackData("page:2")` for an exact inline button callback.
For dynamic payloads such as `order:confirm:42`, match with
`bot.CallbackPrefix("order:confirm")` and read the payload with
`bot.CallbackArgs(update.CallbackQuery, "order:confirm")`. Check the
argument count and validate values in the handler.
Inside a command handler, `bot.ParseCommand(msg)` returns the command name,
optional username, and argument text without splitting the arguments into words.
Compose filters with `bot.All`, `bot.Any`, and `bot.Not`. For example,
`bot.All(bot.InChat(models.ChatTypePrivate), bot.Command("start", username))`
matches the command only in private chats. `InChat` requires a message
or a callback that includes a message with chat information.
Use `bot.Chain(router.Handle, logging, authorization)` to wrap dispatch
once before starting delivery. The first middleware is the outermost.
Use the same helper on an individual route handler for route-specific logic.

### Runnable examples

The [example index](examples/README.md) maps SDK features to runnable programs
and offline scenarios. Try `go test -v ./examples/guide ./examples/patterns`
without credentials. For an interactive private-chat bot, set BOT_TOKEN
and run `go run ./examples/guide`.

From the module directory, set `BOT_TOKEN` to a dedicated test bot's token:

The commands below run the examples without editing their source. For
`CHAT_ID`, use the numeric ID of a chat where your bot can post. For
`FILE_ID`, use a file ID received by the same bot.

```sh
export BOT_TOKEN='your-test-bot-token'
go run ./examples/send-poll 123456789
go run ./examples/send-formatted 123456789 'Sam & Alex'
go run ./examples/download-file 'your-file-id' downloaded.bin
```

The formatted message uses entities rather than HTML or Markdown, so user
input needs no markup escaping. The download example refuses to overwrite an
existing destination and removes incomplete downloads.

Run the [personal to-do bot](examples/todo-bot/) with
`go run ./examples/todo-bot` after setting `BOT_TOKEN`. Use a test bot with
no webhook or other poller running. Open its private chat, send `/start`,
then `/add Buy milk` and try **Done**, **Undo**, or **Delete**. Use `/tasks`
to reopen the list. The example stores tasks locally in `todo-tasks.json`;
set `TODO_FILE` to choose another path. Run only one instance per task file.

The [external welcome bot](examples/external-bot/) is a separate Go module
that imports only public SDK packages. It can be compiled without a token.

- `go run ./examples/send-reply` shows polling and `ReplyText`, without
  routing or keyboards. Run it with no webhook registered.
- `BOT_TOKEN=... go run ./examples/send-album CHAT_ID photo.jpg PHOTO_FILE_ID`
  streams a local JPEG alongside a photo already stored in Telegram. Use a
  photo file ID obtained by the same bot.
- [Testable usage patterns](examples/patterns/examples_test.go) cover formatted
  entities with UTF-16 offsets and handling Telegram's rate-limit delay. Run
  them with `go test ./examples/patterns`; no token is needed.

The two examples below share a router and timeout middleware. Send the bot a
text message, then press **Acknowledge** under its reply to try callback routing.
Press **Details** and **Back** to edit the same message instead of sending
another one. The example uses `client.AnswerCallback(ctx, query, text, alert)`:
empty text with `false` clears the spinner, nonempty text with `false` shows
a notification, and `true` shows a dialog.
After answering, call `client.EditCallbackText(ctx, query, text, markup)`
to edit the target message. It chooses the chat/message IDs or inline message
ID and returns `ErrCallbackMessageUnavailable` if there is no usable target.
The shared demo handler accepts a three-method interface. Applications can
define their own small interfaces where they consume the SDK, so handler tests
need not depend on HTTP.

- `go run ./examples/echo-polling` receives messages and echoes text. It
  leaves offset persistence out of the example and does not delete a webhook.
- `BOT_CURSOR_FILE=/path/to/bot-cursor.json go run ./examples/polling-cursor`
  uses the same handler with `PollFromCursor`. Choose a separate checkpoint
  for each test bot in an existing writable directory. The file is replaced
  atomically after successful handling. A crash between a handler's side
  effect and the checkpoint save can still replay that update.
- `go run ./examples/webhook` listens on `127.0.0.1:8080` by default
  (`LISTEN_ADDR` overrides it). Set `WEBHOOK_SECRET` and register the
  public HTTPS URL ending in `/telegram` with that secret separately.
  Include `message` and `callback_query` in the webhook's allowed updates.

Run only one delivery mode per token. These are echo examples, so they
send replies; use the read-only smoke test below for a non-mutating check.

## Live smoke test

Set `TELEGRAMBOTAPI_TEST_TOKEN` in your environment to a dedicated test bot
token and run:

```sh
go test -tags telegram_live -run '^TestTelegramSmoke$' -count=1
```

The test calls only `getMe` and `getWebhookInfo`. It does not consume updates,
send messages, or register a webhook. Optionally set
`TELEGRAMBOTAPI_TEST_BASE_URL` to test a self-hosted Bot API server. Without
a token, the smoke test is skipped.

## Roadmap

See [RELEASE.md](RELEASE.md) for the preview checklist, file round-trip test,
and isolated polling and webhook verification.

See [ROADMAP.md](ROADMAP.md) for the current SDK status, release gates, and
the boundary between the SDK and the optional framework. See
[COMPATIBILITY.md](COMPATIBILITY.md) and [CHANGELOG.md](CHANGELOG.md) before
upgrading.

Run the standalone suite with `go test ./...` from this directory.

Generated methods, parameter structs, and models link to their matching
Telegram references. Use `go doc ./models` for the SDK conventions or
`go doc ./models.InlineQueryResult` for a specific model.
See [API_METHODS.md](API_METHODS.md) for all Telegram methods and the
mapping from the JSON `result` field to the SDK's Go return type.

## Repository layout

| Path | What it contains |
| --- | --- |
| Root package | The Bot API client, generated methods, request transport, file uploads and downloads, and API error helpers. |
| [`models/`](models/) | Telegram types, including messages, updates, keyboards, and typed variants. Method parameter structs are in the root package. |
| [`bot/`](bot/) | Optional update routing, command parsing, callback filters, and middleware. |
| [`keyboard/`](keyboard/) | Builders for inline and reply keyboards. |
| [`updates/`](updates/) | Long polling and webhook delivery helpers. |
| [`examples/`](examples/) | Runnable examples, including polling, webhooks, media uploads, and a personal to-do bot. |
| [`cmd/`](cmd/) | Maintainer tools: `botapi-inventory` records the API index, `botapi-schema` extracts a schema from saved documentation, and `botapi-gen` generates Go code from the pinned schema. |
| [`internal/`](internal/) | Private implementations for the maintainer tools and shared example code. These packages cannot be imported by applications outside this module. |

To write a bot, import the root package and whichever public packages you
need. The generated Go files are checked into the repository, so you do not
need to build or run anything in `cmd/` to use the SDK.

## Updating the API inventory

`inventory-10.5.json` pins the public surface of the release by name and path.
It records SHA-256 digests of the official methods index, types index,
Rich Messages index, and changelog. It does not contain Telegram's documentation prose.

With the official Markdown indexes downloaded locally, run:

```sh
go run ./cmd/botapi-inventory -version 10.5 \
  -methods /path/to/api.md -types /path/to/types.md -rich /path/to/rich-messages.md \
  -changelog /path/to/api-changelog.md -check inventory-10.5.json
```

Use `-out` instead of `-check` when pinning a new release. Regeneration is
explicit; building the module does not download the documentation.
SDK-specific mappings from wire strings to named types live in
`internal/generate/field_overrides.go`. Generation rejects rules that
no longer match a scalar string field in the pinned schema.

## Extracting a schema

`botapi-schema` reads individual Markdown pages from an offline directory
that mirrors paths such as `bots/api/methods/getme.md`. It validates type
references against the pinned inventory and emits method parameters and
return types, object fields, and union variants. Ambiguous return prose
requires an explicit entry in `schema-overrides-10.5.json`.

```sh
go run ./cmd/botapi-schema -pages /path/to/snapshot \
  -overrides schema-overrides-10.5.json \
  -only getMe,answerInlineQuery,editMessageText,ResponseParameters,InlineQueryResult
```

`-only` marks a preview incomplete. Without it, the audit reports all
failed declarations and writes nothing unless the entire inventory parses.
Use `-out schema-10.5.json` to refresh the pinned full schema after review;
each declaration records the SHA-256 digest of its source page. Run
`go run ./cmd/botapi-gen` to regenerate the client and models, or pass
`-check` to detect stale generated files without editing them.
