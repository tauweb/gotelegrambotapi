package patterns_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	tg "github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/bot"
	"github.com/tauweb/gotelegrambotapi/botmock"
	"github.com/tauweb/gotelegrambotapi/models"
)

// No network or real currency. In production load the order by payload from a trusted store.
func TestStarsCheckout(t *testing.T) {
	order := bot.StarOrder{UserID: 42, Payload: "order-42", Amount: 10}
	user := &models.User{ID: order.UserID}
	invoice, err := bot.StarsInvoice("Guide", order.Payload, order.Amount).Description("Digital guide").Build(models.NumericChatID(user.ID))
	if err != nil {
		t.Fatal(err)
	}
	if invoice.Currency != "XTR" || invoice.Payload != order.Payload {
		t.Fatal(invoice)
	}
	var decisions []bool
	client, err := botmock.New(func(method string, r *http.Request) (int, string) {
		var p tg.AnswerPreCheckoutQueryParams
		if method != "answerPreCheckoutQuery" || json.NewDecoder(r.Body).Decode(&p) != nil {
			t.Fatal(method)
		}
		decisions = append(decisions, p.Ok)
		return 200, `{"ok":true,"result":true}`
	})
	if err != nil {
		t.Fatal(err)
	}
	// StarJournal guards a single host. Use durable private storage outside tests.
	grants := 0
	journal := bot.StarJournal{Dir: t.TempDir(), Grant: func(ctx context.Context, r bot.StarReceipt) error {
		grants++
		return nil
	}}
	app := bot.New(client)
	app.OnPreCheckout(func(c *bot.Context) error {
		_, err := c.CheckStars(&order, "Order unavailable")
		return err
	})
	app.OnPayment(func(c *bot.Context) error {
		_, err := c.FulfillStars(order, journal)
		return err
	})
	h, err := app.Handler()
	if err != nil {
		t.Fatal(err)
	}
	for _, amount := range []int64{9, 10} {
		q := &models.PreCheckoutQuery{ID: "checkout", From: user, Currency: "XTR", TotalAmount: amount, InvoicePayload: order.Payload}
		if err = h(context.Background(), &models.Update{PreCheckoutQuery: q}); err != nil {
			t.Fatal(err)
		}
	}
	if len(decisions) != 2 || decisions[0] || !decisions[1] || grants != 0 {
		t.Fatal(decisions, grants)
	}
	payment := &models.SuccessfulPayment{InvoicePayload: order.Payload, TotalAmount: 10, Currency: "XTR", TelegramPaymentChargeID: "charge-42"}
	paid := &models.Update{Message: &models.Message{From: user, SuccessfulPayment: payment}}
	for range 2 {
		if err = h(context.Background(), paid); err != nil {
			t.Fatal(err)
		}
	}
	if grants != 1 {
		t.Fatal(grants)
	}
}

// These operations use a mock transport only. Authorize each real request separately.
func TestSubscriptionManagement(t *testing.T) {
	var calls []string
	client, err := botmock.New(func(method string, r *http.Request) (int, string) {
		calls = append(calls, method)
		if method == "createInvoiceLink" {
			return 200, `{"ok":true,"result":"https://example.org/invoice"}`
		}
		return 200, `{"ok":true,"result":true}`
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	link, err := bot.StarsInvoice("Monthly", "subscription-7", 25).Description("Monthly access").SubscriptionLink(ctx, client)
	if err != nil || link == "" {
		t.Fatal(link, err)
	}
	// Load the original verified receipt from storage, never from callback arguments.
	receipt := bot.StarReceipt{StarOrder: bot.StarOrder{UserID: 7, Payload: "subscription-7", Amount: 25, Subscription: true}, ChargeID: "first-charge", FirstRecurring: true}
	if err = receipt.SetRenewal(ctx, client, false); err != nil {
		t.Fatal(err)
	}
	if err = receipt.Refund(ctx, client); err != nil {
		t.Fatal(err)
	}
	if len(calls) != 3 || calls[1] != "editUserStarSubscription" || calls[2] != "refundStarPayment" {
		t.Fatal(calls)
	}
}
