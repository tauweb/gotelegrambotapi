package bot

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// ErrStarReview means a prior attempt is pending or conflicts with this receipt.
// Reconcile with the merchant's records before taking any further action.
var ErrStarReview = errors.New("bot: Stars fulfillment requires review")

// StarJournal is a single-host, at-most-once fulfillment guard. Use a private,
// persistent directory per bot on a local filesystem supporting directory sync.
// Keep the receipt files for the lifetime of the orders.
type StarJournal struct {
	Dir   string
	Grant func(context.Context, StarReceipt) error
}

func (j StarJournal) FulfillOnce(ctx context.Context, r StarReceipt) (bool, error) {
	if j.Dir == "" || j.Grant == nil || r.ChargeID == "" || r.Payload == "" {
		return false, errors.New("bot: incomplete Stars journal configuration or receipt")
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}
	dir, err := os.Open(j.Dir)
	if err != nil {
		return false, err
	}
	defer dir.Close()
	path := filepath.Join(j.Dir, fmt.Sprintf("charge-%x", sha256.Sum256([]byte(r.ChargeID))))
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if errors.Is(err, os.ErrExist) {
		if _, err := os.Stat(path + ".done"); err != nil {
			return false, ErrStarReview
		}
		data, err := os.ReadFile(path)
		var old StarReceipt
		if err != nil || json.Unmarshal(data, &old) != nil || old != r {
			return false, ErrStarReview
		}
		return false, nil
	}
	if err != nil {
		return false, err
	}
	// A crash from here on must never cause an automatic second grant.
	if err = json.NewEncoder(f).Encode(r); err == nil {
		err = f.Sync()
	}
	err = errors.Join(err, f.Close())
	if err != nil {
		return false, errors.Join(ErrStarReview, err)
	}
	if !r.Subscription {
		order := filepath.Join(j.Dir, fmt.Sprintf("order-%x", sha256.Sum256([]byte(r.Payload))))
		if err = os.Link(path, order); err != nil {
			return false, errors.Join(ErrStarReview, err)
		}
	}
	if err = dir.Sync(); err != nil {
		return false, errors.Join(ErrStarReview, err)
	}
	if err = j.Grant(ctx, r); err != nil {
		return false, errors.Join(ErrStarReview, err)
	}
	if err = os.Link(path, path+".done"); err != nil {
		return true, errors.Join(ErrStarReview, err)
	}
	if err = dir.Sync(); err != nil {
		return true, errors.Join(ErrStarReview, err)
	}
	return true, nil
}
