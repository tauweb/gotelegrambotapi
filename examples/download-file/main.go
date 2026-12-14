// Command download-file streams a Telegram file to a new local file.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/tauweb/gotelegrambotapi"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func run(args []string) error {
	if len(args) != 2 {
		return errors.New("usage: download-file FILE_ID OUTPUT_PATH")
	}
	client, err := gotelegrambotapi.New(gotelegrambotapi.Config{Token: os.Getenv("BOT_TOKEN")})
	if err != nil {
		return err
	}
	file, err := os.OpenFile(args[1], os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	n, err := client.DownloadFile(ctx, args[0], file, gotelegrambotapi.DownloadOptions{MaxBytes: 20 << 20})
	if err := errors.Join(err, file.Close()); err != nil {
		return errors.Join(err, os.Remove(args[1]))
	}
	fmt.Printf("Downloaded %d bytes to %s\n", n, args[1])
	return nil
}
