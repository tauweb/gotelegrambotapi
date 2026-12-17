package updates

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"regexp"
	"time"

	"github.com/tauweb/gotelegrambotapi/models"
)

const webhookSecretHeader = "X-Telegram-Bot-Api-Secret-Token"

var webhookSecretPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,256}$`)

type WebhookOptions struct {
	// SecretToken must match the secret passed to setWebhook.
	SecretToken string
	// MaxBodyBytes defaults to 2 MiB.
	MaxBodyBytes   int64
	RequireJSON    bool
	HandlerTimeout time.Duration
	// OnError receives decode or handler errors. Treat application errors as sensitive.
	OnError func(stage string, err error)
}

// Webhook returns a POST-only handler authenticated by Telegram's secret
// header. Register the URL with SetWebhook separately. Handler failures
// produce a non-2xx response without exposing error details.
func Webhook(options WebhookOptions, handle Handler) (http.Handler, error) {
	if handle == nil {
		return nil, errors.New("telegrambotapi: webhook requires a handler")
	}
	if !webhookSecretPattern.MatchString(options.SecretToken) {
		return nil, errors.New("telegrambotapi: invalid webhook secret token")
	}
	limit := options.MaxBodyBytes
	if options.HandlerTimeout < 0 {
		return nil, errors.New("telegrambotapi: invalid handler timeout")
	}
	if limit < 0 {
		return nil, errors.New("telegrambotapi: invalid webhook body limit")
	}
	if limit == 0 {
		limit = 2 << 20
	}
	secret := []byte(options.SecretToken)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		values := r.Header.Values(webhookSecretHeader)
		if len(values) != 1 || subtle.ConstantTimeCompare([]byte(values[0]), secret) != 1 {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		if options.RequireJSON {
			kind, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
			if err != nil || kind != "application/json" {
				http.Error(w, "expected JSON", 415)
				return
			}
		}
		body := http.MaxBytesReader(w, r.Body, limit)
		defer body.Close()
		update, err := decodeUpdate(body)
		if err != nil {
			var tooLarge *http.MaxBytesError
			if options.OnError != nil {
				options.OnError("decode", err)
			}
			if errors.As(err, &tooLarge) {
				http.Error(w, "update too large", http.StatusRequestEntityTooLarge)
				return
			}
			http.Error(w, "invalid update", http.StatusBadRequest)
			return
		}
		ctx := r.Context()
		if options.HandlerTimeout > 0 {
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(ctx, options.HandlerTimeout)
			defer cancel()
		}
		if err := handle(ctx, update); err != nil {
			if options.OnError != nil {
				options.OnError("handler", err)
			}
			http.Error(w, "update handling failed", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}), nil
}

func decodeUpdate(body io.Reader) (*models.Update, error) {
	decoder := json.NewDecoder(body)
	var update models.Update
	if err := decoder.Decode(&update); err != nil {
		return nil, err
	}
	var extra json.RawMessage
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err != nil {
			return nil, err
		}
		return nil, errors.New("multiple JSON values in update")
	}
	if !validUpdateID(update.UpdateID) {
		return nil, errors.New("invalid update id")
	}
	return &update, nil
}
