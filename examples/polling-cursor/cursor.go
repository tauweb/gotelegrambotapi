package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/tauweb/gotelegrambotapi/updates"
)

func loadCursor(path string) (updates.PollCursor, error) {
	var cursor updates.PollCursor
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return cursor, nil
	}
	if err != nil {
		return cursor, err
	}
	// Require a checkpoint object; null or a missing offset is not a fresh run.
	var saved struct {
		NextOffset    int64     `json:"next_offset"`
		LastHandledAt time.Time `json:"last_handled_at"`
	}
	if err := json.Unmarshal(data, &saved); err != nil {
		return cursor, err
	}
	if saved.NextOffset <= 0 || saved.LastHandledAt.IsZero() {
		return cursor, errors.New("invalid saved polling checkpoint")
	}
	return updates.PollCursor{NextOffset: saved.NextOffset, LastHandledAt: saved.LastHandledAt}, nil
}

func saveCursor(path string, cursor updates.PollCursor) error {
	// Create the replacement beside the original so rename stays on one filesystem.
	file, err := os.CreateTemp(filepath.Dir(path), ".poll-cursor-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())

	err = json.NewEncoder(file).Encode(cursor)
	if err == nil {
		err = file.Sync()
	}
	if err := errors.Join(err, file.Close()); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}
