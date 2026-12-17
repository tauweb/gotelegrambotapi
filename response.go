package gotelegrambotapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

// ResponseParameters contains Telegram's structured recovery information.
type ResponseParameters struct {
	MigrateToChatID int64 `json:"migrate_to_chat_id,omitempty"`
	RetryAfter      int   `json:"retry_after,omitempty"`
}

// APIError represents an unsuccessful Telegram response.
// Inspect Parameters to decide whether retrying or migrating a chat is safe.
type APIError struct {
	Method      string
	StatusCode  int
	ErrorCode   int
	Description string
	Parameters  ResponseParameters
}

func (e *APIError) Error() string {
	return fmt.Sprintf("telegrambotapi: %s failed (HTTP %d, API %d): %s",
		e.Method, e.StatusCode, e.ErrorCode, e.Description)
}

type envelope struct {
	OK          *bool              `json:"ok"`
	Result      json.RawMessage    `json:"result"`
	ErrorCode   int                `json:"error_code"`
	Description string             `json:"description"`
	Parameters  ResponseParameters `json:"parameters"`
}

func (c *Client) decodeResponse(ctx context.Context, method string, response *http.Response, result any) error {
	invalid := func(reason string) error {
		return &ProtocolError{Method: method, StatusCode: response.StatusCode, Reason: reason}
	}
	decodeError := func(err error) error {
		var limit *http.MaxBytesError
		if errors.As(err, &limit) {
			return ErrResponseTooLarge
		}
		if failure := transportError(ctx, method, err); failure.cause != nil {
			return failure
		}
		return invalid("malformed JSON envelope")
	}
	decoder := json.NewDecoder(response.Body)
	var body envelope
	if err := decoder.Decode(&body); err != nil {
		return decodeError(err)
	}
	if body.OK == nil {
		return invalid("missing ok flag")
	}
	var extra json.RawMessage
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err != nil {
			return decodeError(err)
		}
		return invalid("multiple JSON values")
	}
	if !*body.OK || response.StatusCode < 200 || response.StatusCode >= 300 {
		return &APIError{Method: method, StatusCode: response.StatusCode, ErrorCode: body.ErrorCode,
			Description: c.redact.Replace(body.Description), Parameters: body.Parameters}
	}
	if len(body.Result) == 0 {
		return invalid("missing result")
	}
	if result == nil {
		return nil
	}
	if err := json.Unmarshal(body.Result, result); err != nil {
		return invalid("incompatible result")
	}
	return nil
}
