package bot

import (
	"encoding/json"
	"errors"
	"os"
	"time"

	"github.com/tauweb/gotelegrambotapi/internal/snapshot"
)

type receipts struct {
	BotID   int64               `json:"bot_id"`
	Expires map[int64]time.Time `json:"expires"`
}

// FileDeduplicate remembers successful updates across restarts. Share one
// middleware instance per file. A failed save leaves the update retryable.
func FileDeduplicate(path string, botID int64, ttl time.Duration) (Middleware, error) {
	if path == "" || botID <= 0 || ttl <= 0 {
		return nil, errors.New("bot: invalid deduplication settings")
	}
	seen := map[int64]*entry{}
	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if err == nil {
		var r receipts
		if err = json.Unmarshal(data, &r); err != nil {
			return nil, err
		}
		if r.BotID != botID || r.Expires == nil {
			return nil, errors.New("bot: invalid or mismatched receipt file")
		}
		now := time.Now()
		for id, until := range r.Expires {
			if id <= 0 || until.IsZero() {
				return nil, errors.New("bot: invalid receipt")
			}
			if until.After(now) {
				seen[id] = &entry{until: until}
			}
		}
	} else if err = snapshot.Save(path, receipts{botID, map[int64]time.Time{}}); err != nil {
		return nil, err
	}
	return deduplicator(ttl, seen, func(entries map[int64]*entry) error {
		r := receipts{botID, make(map[int64]time.Time, len(entries))}
		now := time.Now()
		for id, e := range entries {
			if e.done == nil && e.until.After(now) {
				r.Expires[id] = e.until
			}
		}
		return snapshot.Save(path, r)
	}), nil
}
