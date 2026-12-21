# Short dialogs

Run `go test -v ./examples/dialogs` offline from the SDK root.
For live testing set BOT_TOKEN for a dedicated polling bot and run
`go run ./examples/dialogs`. In a private chat send /plan, a project name,
then a number from 1 to 30. Invalid input repeats the current question.
Use /cancel during a step. Each question expires after two minutes.

[Handlers](main.go) use English and Spanish templates. Other languages
fall back to English. [Tests](main_test.go) include regional fallback.
Ask stores pending callbacks in memory. For restart recovery see the
[file-backed conversation](../patterns/delivery_test.go).
