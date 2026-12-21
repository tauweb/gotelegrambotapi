# SDK examples

Run these commands from the SDK root. Start with the offline scenarios to
explore the API without credentials, external requests or real payments.

```sh
go test -v ./examples/guide ./examples/patterns
go test -race ./examples/...
go test -C examples/external-bot ./...
```

## Focused tutorials

Each directory contains a runnable program, an offline test and its own
instructions. Run one polling demo at a time with a dedicated test bot.

| Tutorial | Start here |
| --- | --- |
| [Keyboards](keyboards/README.md) | Eleven commands covering builders, callbacks, grids, navigation, pagination and reply keyboards |
| [Messages](messages/README.md) | Entities, escaped text, editing, forced replies and documents |
| [Middleware](middleware/README.md) | Typed data, owner-only routes, deduplication and throttling |
| [Dialogs](dialogs/README.md) | Localized questions, validation, cancellation and timeouts |
| [Payments](payments/README.md) | Offline Stars invoice, checkout validation and duplicate fulfillment protection |

## Interactive guide

Set BOT_TOKEN in the process environment for a dedicated test bot. Stop any
other poller for that token and use a bot without an active webhook. Starting
the guide requests message, callback and inline query updates. It consumes
real updates and sends replies. It does not publish the command menu.

```sh
go run ./examples/guide
```

Open a private chat with the bot. See [route setup](guide/main.go),
[catalog handlers](guide/shop.go) and the [offline conversation](guide/main_test.go).

| Try | What to observe |
| --- | --- |
| /start | Localized greeting in English or Spanish, with parent language fallback |
| /menu, then Catalog | Text reply button opens a paginated inline keyboard |
| Select another page, then About | Edit the existing message, validate callback arguments and show an alert |
| /hide | Remove the reply keyboard |
| /register | Answer two questions. Try /cancel between steps or wait two minutes for expiration |
| /report | Receive a CSV generated in memory |
| Send text, a photo or a document | Route by content and escape user data for MarkdownV2 or HTML |
| /help or an unknown command | Reuse a registered handler through Trigger |

With inline mode enabled, type the bot username preceded by @ and a space
in a chat to request a public catalog result. Stop polling with Ctrl+C.
Registration data is held only for the current dialog.

## Offline scenarios by task

Each name below is a runnable test. To run one scenario, use its name in
the filter. For example, this exercises a rejected checkout, an approved
checkout and a repeated payment delivery.

```sh
go test -v -run '^TestStarsCheckout$' ./examples/patterns
```

| Source | Scenario | SDK features |
| --- | --- | --- |
| [Client](patterns/client_test.go) | TestRawUpdatesAndFormatting | Unknown update fields, hooks, default parse mode and literal text |
| [Client](patterns/client_test.go) | TestMessageActions | Acknowledge, typing, edit, copy, forward, stream a document, pin and delete |
| [Formatting](patterns/examples_test.go) | Example_messageEntities | UTF-16 offsets and message entities |
| [Errors](patterns/examples_test.go) | Example_rateLimit | Read a retry delay without duplicating a send |
| [Keyboards](patterns/keyboards_test.go) | TestKeyboardGallery | Styled actions, grids, encoded arguments and button clicks |
| [Keyboards](patterns/keyboards_test.go) | TestSpecialButtons | Login, search, copy, Web App and structured reply requests |
| [Keyboards](patterns/keyboards_test.go) | TestMenuPublication | Publish described commands to a scoped language menu using a mock client |
| [Permissions](patterns/access_test.go) | TestAdminGroup | Group middleware, typed context keys and fresh administrator rights |
| [Mini Apps](patterns/access_test.go) | TestMiniAppAndStartLink | Start links, launch buttons and rejection of unauthenticated requests |
| [Events](patterns/events_test.go) | TestCommunityEvents | Membership, join requests, forum topics, reactions, posts and boosts |
| [Events](patterns/events_test.go) | TestQuiz | Build a quiz and route a poll answer |
| [Events](patterns/events_test.go) | TestReceiptAfterRestart | File-backed update deduplication across restarts |
| [Events](patterns/events_test.go) | TestInlineAndShipping | Answer an empty inline search and quote shipping |
| [Media](patterns/media_test.go) | TestAlbumLifecycle | Collect, deduplicate and sort albums, drain on shutdown and build an outgoing album |
| [Stars](patterns/commerce_test.go) | TestStarsCheckout | Verify the amount against a stored order and guard fulfillment with a journal |
| [Stars](patterns/commerce_test.go) | TestSubscriptionManagement | Subscription links, renewal changes and refunds with synthetic receipts |
| [Delivery](patterns/delivery_test.go) | TestWebhookReplay | Authenticated HTTP requests, recording, replay and deduplication |
| [Delivery](patterns/delivery_test.go) | TestWorkerPolling | Parallel polling with ordered delivery per chat |
| [Delivery](patterns/delivery_test.go) | TestResumeConversation | Restore a named dialog step from a local FSM file |
| [Delivery](patterns/delivery_test.go) | TestClientLimits | Response limits, service failure and circuit breaker |
| [Notifications](patterns/notifications_test.go) | TestBroadcast | Rate limiting and individual recipient failures |
| [Notifications](patterns/notifications_test.go) | TestScheduledDelivery | Delayed jobs, recurring tasks, persisted schedule and shutdown |

The examples use synthetic identities, orders and file references. Keep
real tokens and recorded updates private. Use server-side order records,
authorization and durable fulfillment storage for real purchases.

## Focused programs

All paths below are relative to the SDK root. Set BOT_TOKEN first, except
for the smaller app demo which uses TELEGRAM_BOT_TOKEN.

| Program | Command or configuration |
| --- | --- |
| [Two-page menu](app/main.go) | `go run ./examples/app` |
| [Simple reply](send-reply/main.go) | `go run ./examples/send-reply` |
| [Echo with router](echo-polling/main.go) | `go run ./examples/echo-polling` |
| [Polling checkpoint](polling-cursor/main.go) | `BOT_CURSOR_FILE=./cursor.json go run ./examples/polling-cursor` |
| [Private tasks](todo-bot/main.go) | `go run ./examples/todo-bot` writes a local task file |
| [Webhook](webhook/main.go) | Set WEBHOOK_SECRET and optionally LISTEN_ADDR, then run `go run ./examples/webhook`. Register the HTTPS URL ending in /telegram separately |
| [Formatted text](send-formatted/main.go) | `go run ./examples/send-formatted CHAT_ID NAME` |
| [Anonymous poll](send-poll/main.go) | `go run ./examples/send-poll CHAT_ID` |
| [Media group](send-album/main.go) | `go run ./examples/send-album CHAT_ID photo.jpg PHOTO_FILE_ID` |
| [Download](download-file/main.go) | `go run ./examples/download-file FILE_ID output.bin` |
| [Separate module](external-bot/README.md) | `go run -C examples/external-bot .` |

Replace CHAT_ID with a numeric test chat ID and use file IDs received by
the same bot. For a new project run `go run ./cmd/tgkit init ../mybot`.
See the [cookbook](../COOKBOOK.md) for short snippets and the
[method index](../API_METHODS.md) for the generated API surface.
