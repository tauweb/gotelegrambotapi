# Messages

From the SDK root run `go test -v ./examples/messages` offline.
For live use set BOT_TOKEN for a dedicated polling bot, run
`go run ./examples/messages` and open a private chat.

- /card builds a silent message with entities and an inline button.
  Mark as read edits that message and acknowledges the callback.
- /html and /markdown interpolate a name into trusted markup with escaping.
- /prompt asks for a reply and handles the resulting message.
- /file uploads a small document from memory.

See [handlers](main.go), [mocked replies](main_test.go) and
[more message actions](../patterns/client_test.go).
