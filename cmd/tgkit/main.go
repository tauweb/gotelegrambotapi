// Command tgkit creates and checks local bot projects.
package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/tauweb/gotelegrambotapi"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func run(args []string) error {
	if len(args) > 0 && args[0] == "doctor" && (len(args) == 1 || len(args) == 2 && args[1] == "--live") {
		client, err := gotelegrambotapi.New(gotelegrambotapi.Config{Token: os.Getenv("BOT_TOKEN")})
		if err != nil {
			return err
		}
		if len(args) == 2 {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			return liveDoctor(ctx, client, os.Stdout)
		}
		fmt.Println("BOT_TOKEN format OK (offline)")
		return nil
	}
	if (len(args) != 2 && len(args) != 3) || args[0] != "init" {
		return errors.New("usage: tgkit init NEW_DIRECTORY [SDK_DIRECTORY] | tgkit doctor [--live]")
	}
	dir := args[1]
	const module = "github.com/tauweb/gotelegrambotapi"
	mod := "module example.com/mybot\n\ngo 1.23\n\nrequire " + module + " v0.2.0\n"
	var sdk string
	if len(args) == 3 {
		sdk = args[2]
	} else if _, source, _, ok := runtime.Caller(0); ok && filepath.IsAbs(source) {
		sdk = filepath.Join(filepath.Dir(source), "../..")
	}
	if sdk != "" {
		path, err := filepath.Abs(sdk)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(filepath.Join(path, "go.mod"))
		if err == nil && strings.HasPrefix(string(data), "module "+module+"\n") {
			mod += "\nreplace " + module + " => " + strconv.Quote(filepath.ToSlash(path)) + "\n"
		} else if len(args) == 3 {
			return errors.New("tgkit: invalid SDK module directory")
		}
	}
	if err := os.Mkdir(dir, 0755); err != nil {
		return err
	}
	files := starterFiles()
	files["go.mod"] = mod
	for name, data := range files {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0755); err != nil {
			return err
		}
		mode := os.FileMode(0644)
		if name == ".env" {
			mode = 0600
		}
		f, err := os.OpenFile(filepath.Join(dir, name), os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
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

func liveDoctor(ctx context.Context, c *gotelegrambotapi.Client, w io.Writer) error {
	me, err := c.GetMe(ctx)
	if err != nil {
		return fmt.Errorf("getMe: %w", err)
	}
	if me == nil || !me.IsBot || me.ID <= 0 {
		return errors.New("getMe: invalid bot identity")
	}
	info, err := c.GetWebhookInfo(ctx)
	if err != nil {
		return fmt.Errorf("getWebhookInfo: %w", err)
	}
	if info == nil {
		return errors.New("getWebhookInfo: missing result")
	}
	_, err = fmt.Fprintf(w, "Bot ID %d, webhook configured=%t, pending updates=%d, recorded webhook error=%t\n", me.ID, info.URL != "", info.PendingUpdateCount, info.LastErrorDate != nil)
	return err
}
