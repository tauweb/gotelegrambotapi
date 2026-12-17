// Command tgkit creates and checks local bot projects.
package main

import (
	"errors"
	"fmt"
	"github.com/tauweb/gotelegrambotapi"
	"os"
	"path/filepath"
	"strconv"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func run(args []string) error {
	if len(args) == 1 && args[0] == "doctor" {
		if _, err := gotelegrambotapi.New(gotelegrambotapi.Config{Token: os.Getenv("BOT_TOKEN")}); err != nil {
			return err
		}
		fmt.Println("BOT_TOKEN format OK (offline)")
		return nil
	}
	if len(args) != 3 || args[0] != "init" {
		return errors.New("usage: tgkit init NEW_DIRECTORY SDK_DIRECTORY | tgkit doctor")
	}
	dir := args[1]
	sdk, err := filepath.Abs(args[2])
	if err != nil {
		return err
	}
	if _, err = os.Stat(filepath.Join(sdk, "go.mod")); err != nil {
		return err
	}
	if err = os.Mkdir(dir, 0755); err != nil {
		return err
	}
	mod := "module example.com/mybot\n\ngo 1.23\n\nrequire github.com/tauweb/gotelegrambotapi v0.0.0\n\nreplace github.com/tauweb/gotelegrambotapi => " + strconv.Quote(filepath.ToSlash(sdk)) + "\n"
	for name, data := range map[string]string{"go.mod": mod, "main.go": starter} {
		f, err := os.OpenFile(filepath.Join(dir, name), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
		if err != nil {
			return err
		}
		_, err = f.WriteString(data)
		if e := f.Close(); err == nil {
			err = e
		}
		if err != nil {
			return err
		}
	}
	return nil
}

const starter = `package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/bot"
	"github.com/tauweb/gotelegrambotapi/updates"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	client, err := gotelegrambotapi.New(gotelegrambotapi.Config{Token: os.Getenv("BOT_TOKEN")})
	if err != nil {
		log.Fatal(err)
	}
	router, err := bot.NewRouter(bot.Route{
		Match: bot.Command("start", ""),
		Handle: bot.Bind(client, func(c *bot.Context) error {
			return c.Reply("Hello!")
		}),
	})
	if err != nil {
		log.Fatal(err)
	}
	_, err = updates.Poll(ctx, client, 0, updates.PollOptions{}, router.Handle)
	if err != nil && !errors.Is(err, context.Canceled) {
		log.Fatal(err)
	}
}
`
