# SDK audit for v0.2.0

21 December 2026 · Go 1.25.3 · darwin/arm64 · Apple M1 Pro · 10 logical CPUs

The working tree based on b088c4d was compared with v0.1.0 (ad21820).
All checks used local fixtures. No live bot, credentials or Telegram requests
were involved. The audit covers the SDK module, including local development
files that still need to be included in the release commit.

## Findings and changes

- App previously walked every registered callback or reply button on a late
  match. Handler now snapshots both indexes alongside the command index.
  Command names, callback IDs and exact reply labels use separate maps.
  General event filters retain ordered first-match routing. The public
  low-level Router still evaluates arbitrary filters in order.
- Empty callback payloads such as `buy:` still fall through to OnCallback.
  A callback named `buyer` cannot match `buy`. A built handler ignores
  later registrations. The regression test covers all three cases.
- Dialog continuations retain their original group and route middleware.
  Expiration removes inactive entries without waiting for another update.
  Captured application objects can increase retained memory substantially.
- There is no process-wide exactly-once guarantee. In-memory deduplication
  and pending Ask steps disappear on restart. Use a durable idempotency key
  for external effects and a saved cursor for polling recovery.

## Compatibility with v0.1.0

Compared compiled package exports for 15 public packages using
golang.org/x/exp/apidiff (20250620022241-b7579e27df2b) outside the SDK module.
No incompatible export changes were reported. The original v0.1.0 test files
were also run in an isolated copy of the new sources, replacing current test
files. All 22 packages containing tests passed on the tag and in the replay.

### Migration checks

1. Use keyed literals such as `tg.Config{Token: token}`. The three additional
   Config fields break positional struct literals. The export comparison
   considers adding fields compatible under Go's keyed-literal convention.
2. A finite client HTTP timeout must exceed the effective polling wait.
   The default wait is 30 seconds. A custom 10-second HTTP client that was
   previously accepted by Poll needs a shorter poll wait or a longer HTTP
   timeout. Zero HTTP timeout on a supplied client still means unlimited.
3. Existing zero-value PollOptions remain fail-fast. The new App opts into
   DefaultPollOptions. The global parse mode remains opt-in.
4. Sender and chat helpers now recognize more update types. Review filters
   that previously relied on missing sender or chat data to skip events.
   Reply buttons match typed text and are not an authorization boundary.

## Routing measurements

Median ns per update over three 150 ms benchmark runs. Setup, registration,
JSON decoding, network I/O and user work are excluded. Each benchmark invokes
the last registered action through App.Handler. Both versions use the same
in-memory input and a counting handler. The baseline is the pre-audit v0.2.0
working tree because v0.1.0 did not provide App.

| Registered handlers | Command before → after | Callback before → after | Reply text before → after |
| ---: | ---: | ---: | ---: |
| 100 | 686 → 587 | 1,835 → 510 | 912 → 508 |
| 1,000 | 704 → 617 | 13,132 → 556 | 4,626 → 555 |
| 10,000 | 790 → 707 | 126,397 → 663 | 37,785 → 630 |

At 10,000 registrations the measured callback path was about 191 times
faster and reply routing about 60 times faster. The resulting benchmarks
used 568 B and 13 allocations per update. Map snapshots cost memory at
construction. Build one handler and share it across webhook requests.

## Dialog memory and concurrency

- Measured changes in live Go heap after two GCs before and after opening
  a batch of Ask sessions with a mock client and a minimal continuation.
  Median of three single-batch runs was 436 B/session at 1,000 sessions
  and 435 B/session at 10,000 (about 4.15 MiB total). The 1,000-session
  samples ranged from 430 to 785 B/session. Runtime caches and timer
  allocation affect this estimate. Process RSS was not measured.
- Verified expiration of 1,000 pending entries without subsequent traffic
  and checked that per-session locks were released. Concurrent answers
  retried a failed step and completed it once.
- With Deduplicate enabled, 64 concurrent deliveries of the same callback
  update reached the action once. Targeted race tests passed ten runs.
- A separate race-enabled probe repeated two-worker polling cancellation
  and AlbumCollector shutdown 1,000 times. Goroutines settled at 1 before
  and 1 after. This sample cannot exclude leaks in untested paths.
- With DefaultPollOptions, 429 with a positive one-second retry hint and
  HTTP 502, 503 and 504 entered retry handling. HTTP 500 propagated.
  Canceling the wait preserved offset 7. Existing tests cover actual 429
  delay and cancellation after fetch.
- Existing client tests checked transport and API error token redaction.
  A synthetic token placed in both message text and the handler error was
  absent from the default Logging middleware output. Custom loggers and
  application hooks remain the caller's responsibility.

## Statement coverage

Cross-package instrumentation includes helpers exercised by other packages.
Each source block counts once if any test executed it. The public handwritten
subset excludes files ending in _gen.go and the cmd, examples and internal
trees. Only statements recorded in the coverage profile are counted.

| Scope | Covered / total | Coverage |
| --- | ---: | ---: |
| Entire module | 3,366 / 6,570 | 51.2% |
| Generated files | 315 / 2,146 | 14.7% |
| All handwritten files | 3,051 / 4,424 | 69.0% |
| Handwritten public packages | 2,682 / 3,154 | 85.0% |
| Root client, handwritten | 319 / 360 | 88.6% |
| bot | 1,199 / 1,515 | 79.1% |
| botmock | 72 / 89 | 80.9% |
| keyboard | 246 / 262 | 93.9% |
| updates | 209 / 230 | 90.9% |
| fsm | 46 / 53 | 86.8% |
| i18n | 47 / 51 | 92.2% |

The largest gap is generated wire code. Schema checks and generator
reproducibility cannot establish live API interoperability. Prioritize
wire fixtures for less-used generated variants and rejection paths in bot.

## Reproduction

Run from the SDK checkout. All commands below passed. Timings vary by host.

```sh
go test -coverpkg=./... -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
go test -race -count=1 ./...
go vet ./...
go run ./cmd/botapi-gen -check
go test -C examples/external-bot ./...
go test ./bot -run '^$' -bench BenchmarkAppRoutes -benchtime=150ms -count=3
go test ./bot -run '^$' -bench BenchmarkAskSessions -benchtime=1x -count=3
```

On Go 1.23.12, the minimum supported minor release, the full offline test
suite, generator check and external example build also passed.
Live Telegram checks still require a dedicated bot. See [RELEASE.md](RELEASE.md).
