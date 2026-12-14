package gotelegrambotapi

import (
	"errors"
	"fmt"
	"testing"
)

func TestIsMessageNotModified(t *testing.T) {
	for _, tt := range []struct {
		err  error
		want bool
	}{
		{nil, false},
		{errors.New("message is not modified"), false},
		{&APIError{ErrorCode: 400, Description: "Bad Request: message to edit not found"}, false},
		{&APIError{ErrorCode: 400, Description: "Bad Request: unrelated: message is not modified"}, false},
		{&APIError{ErrorCode: 429, Description: "message is not modified"}, false},
		{&APIError{ErrorCode: 400, Description: "message is not modified"}, true},
		{fmt.Errorf("edit menu: %w", &APIError{ErrorCode: 400, Description: "Bad Request: Message is not modified: identical markup"}), true},
	} {
		if got := IsMessageNotModified(tt.err); got != tt.want {
			t.Errorf("IsMessageNotModified(%v) = %t, want %t", tt.err, got, tt.want)
		}
	}
}
