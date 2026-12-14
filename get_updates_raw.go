package gotelegrambotapi

import (
	"context"
	"encoding/json"
)

// GetUpdatesRaw polls Telegram once and returns each update as its original
// JSON. Use it instead of GetUpdates when an existing decoder or dispatcher
// needs fields that the SDK models do not expose, including nested fields.
// The caller manages offsets just as it does with GetUpdates.
func (c *Client) GetUpdatesRaw(ctx context.Context, params *GetUpdatesParams) ([]json.RawMessage, error) {
	if params == nil {
		params = new(GetUpdatesParams)
	}
	var result []json.RawMessage
	if err := c.Call(ctx, "getUpdates", params, &result); err != nil {
		return nil, err
	}
	return result, nil
}
