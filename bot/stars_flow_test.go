package bot

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/tauweb/gotelegrambotapi/botmock"
	"github.com/tauweb/gotelegrambotapi/models"
)

func TestStarsFlow(t *testing.T) {
	var name string
	var body map[string]any
	client, err := botmock.New(func(method string, r *http.Request) (int, string) {
		name, body = method, nil
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if method == "createInvoiceLink" {
			return 200, `{"ok":true,"result":"link"}`
		}
		return 200, `{"ok":true,"result":true}`
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	user := &models.User{ID: 7}
	q := &models.PreCheckoutQuery{ID: "q", From: user, InvoicePayload: "o", TotalAmount: 10, Currency: "XTR"}
	c := &Context{ctx, client, &models.Update{PreCheckoutQuery: q}}
	o := StarOrder{UserID: 7, Amount: 10, Payload: "o"}
	if ok, err := c.CheckStars(&o, ""); !ok || err != nil || name != "answerPreCheckoutQuery" || body["ok"] != true || body["error_message"] != nil {
		t.Fatal(err, body)
	}
	for _, bad := range []*StarOrder{nil, {UserID: 8, Amount: 10, Payload: "o"}, {UserID: 7, Amount: 11, Payload: "o"}, {UserID: 7, Amount: 10, Payload: "x"}} {
		if ok, err := c.CheckStars(bad, "no"); ok || err != nil || body["ok"] != false || body["error_message"] != "no" {
			t.Fatal(err, body)
		}
	}
	b := StarsInvoice("Plan", "o", 10).Description("Monthly")
	if link, err := b.SubscriptionLink(ctx, client); err != nil || link != "link" || body["subscription_period"] != float64(2592000) || body["currency"] != "XTR" {
		t.Fatal(err, body)
	}
	if _, err := StarsInvoice("Plan", "o", 10001).Description("x").SubscriptionLink(ctx, client); err == nil {
		t.Fatal("over limit")
	}
	var got StarReceipt
	j := StarJournal{Dir: t.TempDir(), Grant: func(_ context.Context, r StarReceipt) error { got = r; return nil }}
	if _, err := c.FulfillStars(o, j); err == nil {
		t.Fatal("precheckout delivered")
	}
	p := &models.SuccessfulPayment{Currency: "USD", InvoicePayload: "o", TotalAmount: 10, TelegramPaymentChargeID: "id"}
	c.Update = &models.Update{Message: &models.Message{From: user, SuccessfulPayment: p}}
	if _, err := c.FulfillStars(o, j); err == nil {
		t.Fatal("wrong currency")
	}
	p.Currency = "XTR"
	if ok, err := c.FulfillStars(o, j); !ok || err != nil {
		t.Fatal(err)
	}
	if err := got.Refund(ctx, client); err != nil || name != "refundStarPayment" || body["user_id"] != float64(7) || body["telegram_payment_charge_id"] != "id" {
		t.Fatal(err, body)
	}
	o.Subscription = true
	o.Payload = "sub"
	p.InvoicePayload = "sub"
	p.IsRecurring = models.Ptr(true)
	p.IsFirstRecurring = models.Ptr(true)
	p.SubscriptionExpirationDate = models.Ptr(int64(123))
	p.TelegramPaymentChargeID = "first"
	if ok, err := c.FulfillStars(o, j); !ok || err != nil || got.ExpiresAt != 123 {
		t.Fatal(err, got)
	}
	for _, enabled := range []bool{false, true} {
		if err := got.SetRenewal(ctx, client, enabled); err != nil || name != "editUserStarSubscription" || body["is_canceled"] != !enabled {
			t.Fatal(err, body)
		}
	}
	p.IsFirstRecurring = nil
	p.TelegramPaymentChargeID = "next"
	p.SubscriptionExpirationDate = models.Ptr(int64(456))
	if ok, err := c.FulfillStars(o, j); !ok || err != nil || got.ExpiresAt != 456 {
		t.Fatal(err, got)
	}
}

func TestStarJournal(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	var grants atomic.Int32
	grant := func(context.Context, StarReceipt) error { grants.Add(1); return nil }
	r := StarReceipt{StarOrder: StarOrder{UserID: 7, Amount: 10, Payload: "order"}, ChargeID: "a"}
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := (StarJournal{dir, grant}).FulfillOnce(ctx, r)
			if err != nil && !errors.Is(err, ErrStarReview) {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	j := StarJournal{dir, grant}
	if ok, err := j.FulfillOnce(ctx, r); ok || err != nil || grants.Load() != 1 {
		t.Fatal(ok, err, grants.Load())
	}
	r.ChargeID = "b"
	if _, err := j.FulfillOnce(ctx, r); !errors.Is(err, ErrStarReview) || grants.Load() != 1 {
		t.Fatal(err)
	}
	r.ChargeID = "c"
	r.Payload = "new"
	failed := StarJournal{dir, func(context.Context, StarReceipt) error { return errors.New("unknown outcome") }}
	if _, err := failed.FulfillOnce(ctx, r); !errors.Is(err, ErrStarReview) {
		t.Fatal(err)
	}
	if _, err := j.FulfillOnce(ctx, r); !errors.Is(err, ErrStarReview) || grants.Load() != 1 {
		t.Fatal(err)
	}
}
