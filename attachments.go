package gotelegrambotapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
)

// Attachment names a multipart upload, either a top-level method parameter
// or an attachment referenced through attach:// in a nested object.
type Attachment struct {
	Name string
	File Upload
}

func missingParams(method string) error {
	return fmt.Errorf("telegrambotapi: %s requires parameters", method)
}

func (c *Client) callWithAttachments(ctx context.Context, method string, params any, result any, attachments []Attachment) error {
	if len(attachments) == 0 {
		return c.Call(ctx, method, params, result)
	}
	payload, err := json.Marshal(params)
	if err != nil {
		return fmt.Errorf("telegrambotapi: encode %s parameters: %w", method, err)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(payload, &raw); err != nil {
		return fmt.Errorf("telegrambotapi: prepare %s multipart fields: %w", method, err)
	}
	files := make(map[string]Upload, len(attachments))
	for _, upload := range attachments {
		if _, ok := files[upload.Name]; ok {
			return fmt.Errorf("telegrambotapi: duplicate attachment %q", upload.Name)
		}
		files[upload.Name] = upload.File
	}
	fields := make(map[string]any, len(raw))
	for key, value := range raw {
		if bytes.HasPrefix(value, []byte{'"'}) {
			var str string
			if err := json.Unmarshal(value, &str); err != nil {
				return err
			}
			fields[key] = str
		} else {
			fields[key] = value
		}
	}
	return c.CallMultipart(ctx, method, fields, files, result)
}
