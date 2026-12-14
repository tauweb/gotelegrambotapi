// Webhook replies to text messages delivered to an authenticated HTTP route.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/internal/exampleecho"
	"github.com/tauweb/gotelegrambotapi/updates"
)

func main() {
	client, err := gotelegrambotapi.New(gotelegrambotapi.Config{Token: os.Getenv("BOT_TOKEN")})
	if err != nil {
		log.Fatal(err)
	}
	handler, err := exampleecho.Handler(client)
	if err != nil {
		log.Fatal(err)
	}
	webhook, err := updates.Webhook(updates.WebhookOptions{
		SecretToken: os.Getenv("WEBHOOK_SECRET"),
	}, handler)
	if err != nil {
		log.Fatal(err)
	}
	addr := os.Getenv("LISTEN_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	mux := http.NewServeMux()
	mux.Handle("/telegram", webhook)
	server := &http.Server{
		Addr: addr, Handler: mux,
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second,
		WriteTimeout: 20 * time.Second, IdleTimeout: 30 * time.Second,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := serve(ctx, server); err != nil {
		log.Fatal(err)
	}
}

func serve(ctx context.Context, server *http.Server) error {
	done := make(chan error, 1)
	go func() { done <- server.ListenAndServe() }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
	}
	drain, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	if err := server.Shutdown(drain); err != nil {
		_ = server.Close()
		<-done
		return err
	}
	if err := <-done; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
