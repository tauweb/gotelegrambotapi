# Changelog

## Unreleased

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
- Reproducible generation, wire-level fixtures, runnable examples, and an
  opt-in live tests for read-only methods and a file round trip.

No public version has been tagged.
