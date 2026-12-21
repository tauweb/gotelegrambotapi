# Keyboard lab

Run from the SDK root. Offline tests need no credentials.

```sh
go test -v ./examples/keyboards
go run ./examples/keyboards
```

For the second command, set BOT_TOKEN in the environment for a dedicated
test bot with no other poller or webhook. Open a private chat and send
/start. The demo uses long polling for messages and callback queries.
It does not change the published command menu. Stop with Ctrl+C.

## Choose a lesson

| Command | Source | Try this |
| --- | --- | --- |
| /inline | [Inline actions](inline.go) | Press Say hello for a notification. Close removes just this message's buttons. |
| /reply | [Reply keyboard](reply.go) | Press Colors or type the same label. Hide dismisses the keyboard. |
| /builder | [Inline builder](builder.go) | Compare Show code, Copy code and the URL. Only Show code sends a callback. |
| /dynamic | [Dynamic rows](dynamic.go) | Split a catalog into rows and select an item by stable ID. |
| /grid | [Grid](dynamic.go) | Lay out the same items in pairs with a separate Close row. |
| /callbacks | [Arguments](callbacks.go) | Compare two numeric arguments with a single encoded value containing a colon. |
| /styles | [Styles](styles.go) | Reuse an action with Primary, Success and Danger. Appearance depends on the client. |
| /pagination | [Pages](pagination.go) | Go to page three, select Water and return to page one. The message updates in place. |
| /special | [Special buttons](special.go) | Inspect URL, Web App, contact and location buttons. Sharing is optional. |
| /navigation | [Nested menus](navigation.go) | Follow Settings → About → Back → Home. Each button encodes its destination. |
| /remove | [Removal](reply.go) | Send a new message that removes the reply keyboard. |

The Web App button points to a placeholder. Replace demoURL with your
own HTTPS app to test an integration. Contact and location handlers only
acknowledge receipt. Use synthetic updates in the tests to avoid sharing
personal data with the bot.

## Follow a click

1. [Dynamic rows](dynamic.go) registers one action with ID `pick`. Each
   copy sets its own label and numeric argument. Tea sends `pick:101`.
2. [App setup](main.go) limits the routes to private chats. The registered
   action takes precedence over the unknown callback handler.
3. The handler checks the argument count, parses the ID and looks it up.
   Validate permissions separately before changing any real account.
4. Answer displays a notification. Alert displays a dialog. AutoRespond
   clears the spinner when a handler edits the message without answering.
5. [Offline tests](keyboards_test.go) exercise normal, malformed and expired
   callbacks and check the outgoing markup removal request.

The high-level menu validates action data on Build. Use BuildChecked for
mixed inline and reply builders. Encoded payloads still have a 64-byte
limit. Reply labels arrive as ordinary text and are never proof of identity.

For login, inline search, user and chat requests or publishing a scoped
command menu, see [additional examples](../patterns/keyboards_test.go).
