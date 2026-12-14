package gotelegrambotapi

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net"
	"strings"
	"time"
)

// IsMessageNotModified reports Telegram's rejection of an edit that would
// leave the message unchanged. The caller decides whether that is success.
func IsMessageNotModified(err error) bool {
	var api *APIError
	if !errors.As(err, &api) || api == nil || api.ErrorCode != 400 {
		return false
	}
	description := strings.ToLower(strings.TrimSpace(api.Description))
	description = strings.TrimSpace(strings.TrimPrefix(description, "bad request:"))
	const message = "message is not modified"
	return description == message || strings.HasPrefix(description, message+":")
}

// TransportError reports a failed HTTP exchange without exposing the URL
// or the underlying transport error, either of which may contain the token.
type TransportError struct {
	Method string
	cause  error
}

func (e *TransportError) Error() string {
	if e.cause == context.DeadlineExceeded {
		return fmt.Sprintf("telegrambotapi: %s transport timed out", e.Method)
	}
	if e.cause == context.Canceled {
		return fmt.Sprintf("telegrambotapi: %s transport canceled", e.Method)
	}
	return fmt.Sprintf("telegrambotapi: %s transport failed", e.Method)
}

// Unwrap exposes only a safe context sentinel, never the original URL error.
func (e *TransportError) Unwrap() error { return e.cause }

func transportError(ctx context.Context, method string, err error) *TransportError {
	cause := ctx.Err()
	if cause == nil {
		var network net.Error
		switch {
		case errors.Is(err, context.Canceled):
			cause = context.Canceled
		case errors.Is(err, context.DeadlineExceeded), errors.As(err, &network) && network.Timeout():
			cause = context.DeadlineExceeded
		}
	}
	return &TransportError{Method: method, cause: cause}
}

// ProtocolError reports an invalid Bot API response without including its body.
type ProtocolError struct {
	Method     string
	StatusCode int
	Reason     string
}

func (e *ProtocolError) Error() string {
	return fmt.Sprintf("telegrambotapi: invalid %s response (HTTP %d): %s", e.Method, e.StatusCode, e.Reason)
}

// IsRateLimited reports an HTTP or Telegram API 429 response.
func IsRateLimited(err error) bool {
	var api *APIError
	if errors.As(err, &api) && api != nil {
		return api.StatusCode == 429 || api.ErrorCode == 429
	}
	var response *ProtocolError
	return errors.As(err, &response) && response != nil && response.StatusCode == 429
}

// RetryAfter returns the positive delay requested by Telegram, if present.
// The SDK does not retry the operation itself.
func RetryAfter(err error) (time.Duration, bool) {
	var api *APIError
	if !errors.As(err, &api) || api == nil || api.Parameters.RetryAfter <= 0 ||
		int64(api.Parameters.RetryAfter) > math.MaxInt64/int64(time.Second) {
		return 0, false
	}
	return time.Duration(api.Parameters.RetryAfter) * time.Second, true
}
