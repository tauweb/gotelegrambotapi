# Middleware

Run `go test -v ./examples/middleware` from the SDK root. To try the bot
set BOT_TOKEN for a dedicated polling bot and run
`go run ./examples/middleware 123456789` with your own numeric user ID.

In a private chat /whoami reads the sender ID from a typed context key.
Only the configured owner can open /panel. Repeat /panel within ten seconds
to trigger the per-route limit. Other users receive no panel response.

[Setup](main.go) shows the order of global, group and route middleware.
[Tests](main_test.go) cover allowed, throttled and denied requests.
For live role checks see [RequireAdmin](../patterns/access_test.go).
