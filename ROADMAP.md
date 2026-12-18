# Telegram Bot API for Go roadmap

The first preview targets `github.com/tauweb/gotelegrambotapi@v0.1.0`.
Follow [the release checklist](RELEASE.md) before publishing.
BotBender integration requires separate approval.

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
Shared storage is not required for the first preview.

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
