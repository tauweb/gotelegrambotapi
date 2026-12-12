package models

import (
	"encoding/json"
	"errors"
)

// ButtonStyle is a color supported by inline and reply keyboard buttons.
// Leave the button's Style field nil for the Telegram client's default.
type ButtonStyle string

const (
	ButtonStyleDanger  ButtonStyle = "danger"
	ButtonStyleSuccess ButtonStyle = "success"
	ButtonStylePrimary ButtonStyle = "primary"
)

// MarshalJSON rejects styles outside the supported set.
func (s ButtonStyle) MarshalJSON() ([]byte, error) {
	switch s {
	case ButtonStyleDanger, ButtonStyleSuccess, ButtonStylePrimary:
		return json.Marshal(string(s))
	default:
		return nil, errors.New("telegrambotapi: invalid button style")
	}
}
