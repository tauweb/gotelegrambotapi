# External welcome bot

This is a separate Go module using only public SDK packages. It replies to
`/start` in a private chat, then shows a dialog when **Say hello** is pressed.

From this directory, compile without a Telegram token:

```sh
GOWORK=off go test ./...
```

Set `BOT_TOKEN` to a test bot's token and run `GOWORK=off go run .`.
Stop any other polling instance and make sure this bot has no active webhook.
Send `/start` in a private chat, then press **Say hello**.
Send `/colors` to try red, blue, and green inline buttons. Each button
shows a notification with its label when pressed.

The local `replace` in `go.mod` points to the SDK checkout. Once the SDK is
published, replace the placeholder version with the public tag and remove
the local `replace`. This example does not persist the polling cursor.
