# Telegram Bot API for Go roadmap

The current preview is `github.com/tauweb/gotelegrambotapi@v0.2.0`.
Follow [the release checklist](RELEASE.md) before publishing.

## v0.2.0 — high-level bot API

Implemented using the existing client, router
and delivery packages. See the [menu example](examples/app/main.go).

1. Expose message, sender, chat, command, callback and payment data through
   Context. Support typed per-update values for middleware.
2. Add menu editing with send or reply fallback, message actions, explicit
   callback alerts and optional automatic acknowledgement.
3. Add validated command, callback, keyboard and media registration through
   bot.New. Support both a reusable webhook handler and polling with hooks.
4. Verify routing precedence, callback deduplication, error propagation,
   cancellation and concurrency using local fixtures. Document a working bot.
5. Support keyboard pagination, escaped formatting, grouped middleware,
   file shortcuts, command synchronization and additional event handlers.
6. Build validated menus with reusable actions, grid layout, styled buttons
   and exact reply text routing. Support callback fallbacks and per-route middleware.
7. Answer inline, shipping and pre-checkout queries. Route membership,
   topic, channel, poll and boost updates.
8. Provide short in-memory dialogs with cancellation, automatic language
   selection, a bilingual tgkit starter and offline botmock scenarios.
   See the [cookbook](COOKBOOK.md) for tested examples.

## v0.3.0 — production support

- Evaluate optional Redis storage for FSM, metrics and diagnostics.
- Improve localization and multi-step conversations in App.
- Coordinate startup and graceful shutdown of background work.

## What exists

| Area | Status |
| --- | --- |
| SDK transport | JSON and streaming multipart, custom HTTP client and endpoint, typed API errors, no implicit retries |
| Schema | Bot API 10.5, 194 methods and 426 official types, source digests and reviewed overrides |
| Go generation | Offline regeneration, inventory coverage checks, tagged and shape-based variants, unknown update fields preserved |
| Update delivery | Sequential or keyed parallel polling and synchronous authenticated webhooks |
| Bot helpers | Routing, middleware, keyboards, formatted edits, albums, localization, Stars and conversations |
| Scheduling | Priority queue and optional single-process JSON schedule |
| Verification | HTTP wire fixtures, race tests, and an opt-in live smoke test for read-only methods |
| Public release | Not published; live verification, release checks, and license still pending |

Generated coverage means the declared API surface is represented. It does
not mean every operation has been verified against live Telegram.

## SDK preview

1. **Close transport gaps.** Sanitized transport, protocol, and Telegram
   errors are implemented, including 429 and timeout classification.
   Upload reader ownership and cancellation limits are documented.
   Bounded HTTP downloads via `getFile` are implemented; they do not
   follow redirects or open local filesystem paths. Verify the download
   path on a dedicated test bot.
2. **Verify the wire contract.** Audit required fields, explicit zero values,
   and fields that actually accept JSON null. Prefer pointers for ordinary
   optional values; add tri-state values only where the API needs them.
   The wire fixtures cover multipart attachment paths, a representative
   widget call, and polymorphic responses. Continue auditing required and
   nullable fields before the public preview.
3. **Verify delivery and restart behavior.** The polling helper can persist
   a time-stamped checkpoint and retire stale offsets. Tests cover gaps,
   duplicate IDs, cancellation after fetch, handler and checkpoint failures,
   and long idle periods. A webhook test verifies that concurrent requests
   are acknowledged independently. Verify live delivery on a dedicated test bot.
4. **Prepare the release.** SDK CI checks formatting, tests with the
   race detector, vet, and generated-file drift. Runnable polling and
   webhook examples, the changelog, and compatibility guidance are in place.
   Confirm the license
   and repository name with the owner, and run smoke tests on a dedicated
   test bot before tagging a public `0.x` preview.

## Delivery decisions

- Polling acknowledges processed updates on a later `getUpdates` call with
  a higher offset. An in-memory queue is not an acknowledgement boundary.
  If parallel processing is introduced, advance only past the completed
  prefix of the fetched batch, not across unfinished updates.
- The default webhook acknowledges only after its handler succeeds. Separate
  requests may run concurrently even in synchronous mode. An asynchronous
  mode may acknowledge only after a durable handoff; do not promise
  exactly-once delivery for either mode.
- Consumers own retry policy, persisted offsets, deduplication, and business
  state. The SDK must not silently retry non-idempotent methods.

## Shared storage (deferred, optional)

The SDK provides in-memory and single-instance JSON file implementations
of `fsm.Store`. Keep the SDK and its default tests dependency-free.
Shared storage is optional.

Revisit adapters when several bot instances need shared state or rewriting
the full JSON snapshot becomes too costly. Choose one backend based on the
deployment.

- Redis: atomic state transitions and optional session expiration.
- SQL: transactional state transitions with a unique session key.
- Shared update deduplication: scope IDs by bot, coordinate concurrent
  claims, release failures and expire abandoned claims.

Isolate drivers and integration tests in optional modules. Test concurrent
transitions, restart recovery, bot isolation and storage outages.

## Local release checks

```sh
go test -race ./...
go vet ./...
go run ./cmd/botapi-gen -check
```

The regular suite must run without a Telegram token. Live smoke testing is an
explicit follow-up; see the README.
