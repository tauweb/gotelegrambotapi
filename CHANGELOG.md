# Changelog

## Unreleased

- Added `format.SplitHTML` and `format.UTF16Length` for Telegram message pages.
- Added `keyboard.Navigation` and `keyboard.Window` for paged queries without total counts.

## v0.2.0 (2026-12-21)

### Routing performance

- Indexed callback actions and exact reply labels at handler construction.
  See [the SDK audit](AUDIT.md) for measurements and migration notes.

### High-level bot API

- Added `bot.New`, command and media handlers, callback actions, fallback
  routes, lifecycle hooks and error observation. See the [example](examples/app).
- Added typed per-update keys, Context accessors, message actions and
  edit-or-send and edit-or-reply helpers.
- Added `Ack`, `Alert` and optional `AutoRespond` for bound handlers.
- Added nested middleware groups, event handlers and optional command menu
  synchronization with scope and language settings.
- Added keyboard pagination, escaped HTML and MarkdownV2 text arguments,
  and photo, video and document uploads from paths, bytes and readers.
- Added keyboard menus, grids, row splitting, action styles, copy and query
  buttons, reply requests and optional validation for both builders.
- Added exact reply text matching, callback fallbacks, per-route middleware,
  command triggering, typed arguments and inline and checkout responses.
- Added media, poll, channel, membership, topic and boost handlers.
- Added Ask conversations, automatic catalog selection, literal translated
  replies, offline botmock scenarios and the bilingual tgkit starter.
- Fixed premature automatic acknowledgements inside Trigger and exempted
  checkout and shipping queries from sender throttling.

### Client and polling

- Added `Config.ParseMode` for top-level message text and captions. Explicit
  modes and entities take precedence. Use `Client.WithoutParseMode()` for
  literal text. Raw markup is sent in one piece to preserve formatting.
- Added `Config.HTTPTimeout` and `Config.PollTimeout`. A finite HTTP timeout
  must exceed the effective long poll wait. Check custom HTTP clients with
  timeouts of 30 seconds or less before upgrading.
- Added `updates.DefaultPollOptions()` for up to three retries on transient
  polling errors and eligible rate limits. Zero-value options still disable retries.

### Bot helpers

- Added `Context.SendHTML`, `SendMarkdownV2`, `ReplyHTML` and `ReplyMarkdownV2`.
- Added `ReplyTo(msg, text)` to build editable reply parameters with the
  source chat, topic and business connection.
- Added `User.FullName()` and `ChatMember.FullName()`.
- Added `bot.NewAlbumCollector` for automatic grouping, ordered delivery
  and a final flush on shutdown.

- Added `InlineBuilder.WebApp` and `ReplyBuilder.RequestContact` with matching
  standalone helpers in the keyboard package.

### Generator

- Added a contract test for method parameter optionality against the pinned
  Bot API 10.5 schema. Existing chat ID field types are unchanged.

## v0.1.0

This first preview targets Bot API 10.5 and Go 1.23+. The runtime has no
third-party dependencies. Delivery, routing, storage and scheduling are optional.

### Bot helpers

- Fluent inline and reply keyboards, formatted message edits, route logs,
  per-sender throttling, admin checks and signal-driven shutdown hooks.

- Optional single-process JSON schedule for one-shot and recurring outbox tasks.

- In-memory outbox scheduling with ScheduleAt, ScheduleAfter and context cancellation.

- Stars checkout, verified receipts, single-host fulfillment journal, refunds and subscription links and renewal controls.

- One-time Telegram Stars invoices with bot.StarsInvoice and Context.SendInvoice.

- Context.Send and Context.SendText split long messages while preserving formatting.

- Outgoing album builder with formatted captions, group validation and Context.SendAlbum.

- MessageBuilder now supports NewLine, Silent, Protect, NoPreview and ReplyTo.

- SendTyping, context typing refresh, plain text and media shortcuts,
  formatted captions, and callback topic preservation in Context.Send.

- Optional i18n catalogs with language fallback, JSON loading, plain-text
  templates and bot.Context.LanguageCode.

- Plain-text poll and quiz builder with local validation and multiple correct answers.

- Membership and admin permission checks with optional route middleware.

- Optional circuit breaker and JSON response size limit.
- Bounded priority outbox with send spacing, per-job results and shutdown.
- JSON Lines recording and replay for updates, plus update benchmarks.

- bot.Conversation adds per-session dialog steps, cancellation, restart and
  fallback routing over fsm.Store.

- CommandMenu builds command routes and Telegram menu parameters together.
- Generic keyboard pagination renders only visible items.
- The format package escapes HTML and MarkdownV2 text, code and link destinations.

### Transport and API

- Independent Go SDK generated from the pinned Telegram Bot API 10.5 schema.
- JSON and streaming multipart requests, bounded downloads, context-aware
  cancellation, and typed API, transport, and protocol errors.
- Typed Telegram variants that preserve unknown JSON and an update model
  that preserves unrecognized top-level fields.
- Optional sequential polling, saved cursor support, and authenticated HTTP
  webhook handling.
- `GetUpdatesRaw` returns the original JSON of each update for existing dispatchers.
- `MaybeInaccessibleMessage.MessageIDs` exposes the target IDs for either message variant.
- Optional command and callback routing, middleware, and keyboard helpers.
- Reproducible generation, wire-level fixtures, runnable examples, and
  opt-in live tests for read-only methods and a file round trip.

### Operational limits

- The file schedule and Stars journal each require one owner. Reconcile
  uncertain grants before retrying. Scheduled sends can be lost after a crash.
- Multipart text delivery can partially succeed. Retrying the entire message
  can duplicate earlier parts.

No public version has been tagged.
