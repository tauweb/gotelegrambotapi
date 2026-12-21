# v0.2.0 release checklist

Target: `github.com/tauweb/gotelegrambotapi@v0.2.0`.
Confirm repository ownership and approval of the included MIT license before
publishing. Do not tag a dirty checkout or a commit missing new source files.

## Local checks

From the SDK directory:

```sh
go test -race ./...
go vet ./...
go run ./cmd/botapi-gen -check
go test -C examples/external-bot ./...
go test -C tools/apicheck ./...
git diff --check
git status --short
```

The schema and generation checks confirm inventory coverage and reproducible
output. They do not establish that every method works on live Telegram.
Wire tests check, among other cases, omitted versus explicit optional values
and edit responses that can return a message or `true`.

## Dedicated test bot

Before live verification, compare a clean prior SDK directory with this
checkout. From the SDK root, run
`go run -C tools/apicheck . /absolute/path/to/old-sdk ../..`.
The separate tool module uses x/exp/apidiff and exits nonzero on incompatible
public API changes. Both trees must build on the current platform.
Run its regression tests with `go test -C tools/apicheck ./...`.

For a bounded fuzz run, use `go test -run '^$' -fuzz '^FuzzMultipart$' -fuzztime=1m .`.
Repeat for FuzzUnknownVariant, FuzzVariant, FuzzEntity and FuzzResponse.
Use ./updates for FuzzWebhookUpdate.

Never use a production token or a production chat. Set
`TELEGRAMBOTAPI_TEST_TOKEN` to a separate bot token. For the file test, also
set `TELEGRAMBOTAPI_TEST_CHAT_ID` to a numeric test chat where that bot can
send and delete messages. Open a private chat with the bot first if using one.

```sh
go test -tags telegram_live -run '^TestTelegram(Smoke|FileRoundTrip)$' -count=1 -v
```

1. Check that the read-only identity and webhook-status test passes.
2. Check that the file test uploads one document, downloads identical bytes,
   and removes the test message. An unset chat ID skips only the file test.
3. Use the README polling example with no webhook registered. Send text and
   press **Acknowledge** under the reply. Check the echoed text and callback
   answer, then stop polling.
4. Run the webhook example. Register its public HTTPS URL with the configured
   secret and both allowed update types from the README. Repeat the text and
   button test, then unregister the webhook. Do not run both modes together.

An opt-in test reported as skipped is not a live pass.

## Publish and pilot

After live verification and license approval, review all new files, finalize
the release date and status in CHANGELOG.md and README.md, and commit the
reviewed sources. Require a clean checkout and passing SDK checks for that
commit. Verify the tag is unused on the remote. Tag only the standalone SDK
commit. After publication, verify from a fresh module without a replace:

```sh
go mod init example.com/sdk-check
go get github.com/tauweb/gotelegrambotapi@v0.2.0
go build github.com/tauweb/gotelegrambotapi/...
```

Pilot in BotBender with a read-only `getMe` check on a test deployment.
Compare identity fields against the existing client, leave update delivery
and message sending on the existing client, then decide whether to migrate
another operation. Do not switch production polling as part of the preview.
