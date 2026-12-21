package main

func starterFiles() map[string]string {
	return map[string]string{
		".env":          "BOT_TOKEN=\n",
		".env.example":  "BOT_TOKEN=\n",
		".gitignore":    ".env\n/mybot\n/vendor/\n",
		".dockerignore": ".env\n.git\nmybot\n",
		"locales/en.json": `{"start":"Hello, {{.}}!","help":"Use /start to begin."}
`,
		"locales/es.json": `{"start":"¡Hola, {{.}}!","help":"Empieza con /start."}
`,
		"handlers/start.go": `package handlers

import "github.com/tauweb/gotelegrambotapi/bot"

func Start(c *bot.Context) error {
	name := ""
	if user := c.Sender(); user != nil {
		name = user.FullName()
	}
	return c.ReplyT("start", name)
}
`,
		"handlers/help.go": `package handlers

import "github.com/tauweb/gotelegrambotapi/bot"

func Help(c *bot.Context) error {
	return c.ReplyT("help")
}
`,
		"main.go": `package main

import (
	"context"
	"embed"
	"encoding/json"
	"log"
	"os"

	"example.com/mybot/handlers"
	tg "github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/bot"
	"github.com/tauweb/gotelegrambotapi/i18n"
)

//go:embed locales/*.json
var locales embed.FS

func configure(client *tg.Client) (*bot.App, error) {
	messages := i18n.Messages{}
	for _, lang := range []string{"en", "es"} {
		data, err := locales.ReadFile("locales/" + lang + ".json")
		if err != nil {
			return nil, err
		}
		var entries map[string]string
		if err := json.Unmarshal(data, &entries); err != nil {
			return nil, err
		}
		messages[lang] = entries
	}
	catalog, err := i18n.New("en", messages)
	if err != nil {
		return nil, err
	}
	app := bot.New(client)
	app.Use(bot.Recover, i18n.Auto(catalog))
	app.Command("start", handlers.Start)
	app.Command("help", handlers.Help)
	return app, nil
}

func main() {
	client, err := tg.New(tg.Config{Token: os.Getenv("BOT_TOKEN")})
	if err != nil {
		log.Fatal(err)
	}
	app, err := configure(client)
	if err != nil {
		log.Fatal(err)
	}
	if err := app.Start(context.Background()); err != nil {
		log.Fatal(err)
	}
}
`,
		"main_test.go": `package main

import (
	"testing"

	"github.com/tauweb/gotelegrambotapi/botmock"
	"github.com/tauweb/gotelegrambotapi/models"
)

func TestStart(t *testing.T) {
	mock := botmock.NewBot(t)
	app, err := configure(mock.Client)
	if err != nil {
		t.Fatal(err)
	}
	mock.Bind(app.Handler())
	mock.SendCommand("/start")
	mock.ExpectReply("Hello, Test!")
	mock.User.LanguageCode = models.Ptr("es-ES")
	mock.SendCommand("/help")
	mock.ExpectReply("Empieza con /start.")
}
`,
		"Dockerfile": `FROM golang:1.23-alpine AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -mod=vendor -o /mybot .

FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /mybot /mybot
USER 65532:65532
ENTRYPOINT ["/mybot"]
`,
		"README.md": `# My bot

Run go test ./... offline. Edit the embedded translations under locales.
The module name is example.com/mybot. Update the handlers import if renaming it.

Set BOT_TOKEN in the process environment before running go run .
The local .env file is ignored by Git and is not loaded automatically.
Use a dedicated polling bot.

Run go mod vendor before docker build -t mybot . to include local SDK sources.
Set BOT_TOKEN in .env and run docker run --rm --env-file .env mybot.
`,
	}
}
