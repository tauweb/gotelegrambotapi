package updates

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sync"

	"github.com/tauweb/gotelegrambotapi/models"
)

// Record writes one JSON line before dispatch. Logs contain sensitive data.
// Share a single wrapper per writer. A nil next records without dispatch.
func Record(w io.Writer, next Handler) Handler {
	var mu sync.Mutex
	return func(ctx context.Context, u *models.Update) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if w == nil || u == nil || !validUpdateID(u.UpdateID) {
			return errors.New("updates: invalid recording input")
		}
		line, err := json.Marshal(u)
		if err != nil {
			return err
		}
		line = append(line, '\n')
		mu.Lock()
		n, err := w.Write(line)
		mu.Unlock()
		if err != nil {
			return err
		}
		if n != len(line) {
			return io.ErrShortWrite
		}
		if next != nil {
			return next(ctx, u)
		}
		return nil
	}
}

// Replay processes JSON lines in file order. Zero limit defaults to 2 MiB
// per line. Use a mock handler to avoid repeating live side effects.
func Replay(ctx context.Context, r io.Reader, maxLine int, h Handler) error {
	if r == nil || h == nil || maxLine < 0 {
		return errors.New("updates: invalid replay options")
	}
	if maxLine == 0 {
		maxLine = 2 << 20
	}
	s := bufio.NewScanner(r)
	s.Buffer(nil, maxLine)
	for i := 1; ; i++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		if !s.Scan() {
			if err := s.Err(); err != nil {
				return fmt.Errorf("replay line %d: %w", i, err)
			}
			return nil
		}
		u, err := decodeUpdate(bytes.NewReader(s.Bytes()))
		if err == nil {
			err = ctx.Err()
		}
		if err == nil {
			err = h(ctx, u)
		}
		if err != nil {
			return fmt.Errorf("replay line %d: %w", i, err)
		}
	}
}
