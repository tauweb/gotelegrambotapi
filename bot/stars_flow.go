package bot

import (
	"context"
	"errors"
	"strings"

	api "github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/models"
)

// StarOrder must come from the merchant's trusted order store.
type StarOrder struct {
	UserID       int64
	Payload      string
	Amount       int64
	Subscription bool
}

func (o StarOrder) matches(user *models.User, currency, payload string, amount int64) bool {
	return user != nil && o.UserID > 0 && user.ID == o.UserID && currency == "XTR" &&
		o.Amount > 0 && amount == o.Amount && o.Payload != "" && len(o.Payload) <= 128 && payload == o.Payload && (!o.Subscription || amount <= 10000)
}

// CheckStars answers pre-checkout. A nil order rejects the request.
// The result is true only for an acknowledged approval. Never deliver here.
func (c *Context) CheckStars(order *StarOrder, rejection string) (bool, error) {
	if c.Update == nil || c.Update.PreCheckoutQuery == nil || c.Update.PreCheckoutQuery.ID == "" {
		return false, errors.New("bot: missing pre-checkout query")
	}
	q := c.Update.PreCheckoutQuery
	valid := order != nil && order.matches(q.From, q.Currency, q.InvoicePayload, q.TotalAmount)
	p := &api.AnswerPreCheckoutQueryParams{PreCheckoutQueryID: q.ID, Ok: valid}
	if !valid {
		if strings.TrimSpace(rejection) == "" {
			rejection = "Order unavailable"
		}
		p.ErrorMessage = &rejection
	}
	ok, err := c.Client.AnswerPreCheckoutQuery(c.Context, p)
	return valid && ok && err == nil, err
}

// StarReceipt identifies a verified charge. ExpiresAt is a Unix timestamp for subscriptions.
type StarReceipt struct {
	StarOrder
	ChargeID       string
	ExpiresAt      int64
	FirstRecurring bool
}

// StarFulfillment must atomically deduplicate charges and one-time orders
// while granting the purchase. Return false,nil for a completed duplicate.
type StarFulfillment interface {
	FulfillOnce(context.Context, StarReceipt) (bool, error)
}

// FulfillStars accepts only a new message carrying successful_payment.
func (c *Context) FulfillStars(o StarOrder, store StarFulfillment) (bool, error) {
	if store == nil || c.Update == nil || c.Update.Message == nil || c.Update.Message.SuccessfulPayment == nil {
		return false, errors.New("bot: missing payment or fulfillment store")
	}
	m := c.Update.Message
	p := m.SuccessfulPayment
	recurring := p.IsRecurring != nil && *p.IsRecurring
	first := p.IsFirstRecurring != nil && *p.IsFirstRecurring
	if !o.matches(m.From, p.Currency, p.InvoicePayload, p.TotalAmount) || strings.TrimSpace(p.TelegramPaymentChargeID) == "" || recurring != o.Subscription ||
		(recurring && (p.SubscriptionExpirationDate == nil || *p.SubscriptionExpirationDate <= 0)) ||
		(!recurring && (first || p.SubscriptionExpirationDate != nil)) {
		return false, errors.New("bot: payment does not match order")
	}
	r := StarReceipt{StarOrder: o, ChargeID: p.TelegramPaymentChargeID, FirstRecurring: first}
	if recurring {
		r.ExpiresAt = *p.SubscriptionExpirationDate
	}
	return store.FulfillOnce(c.Context, r)
}

// SubscriptionLink creates a recurring 30-day invoice link.
func (b *StarsInvoiceBuilder) SubscriptionLink(ctx context.Context, client *api.Client) (string, error) {
	if client == nil || b == nil || b.amount > 10000 {
		return "", errors.New("bot: missing client or invalid Stars subscription")
	}
	p, err := b.Build(models.ChatID{})
	if err != nil {
		return "", err
	}
	return client.CreateInvoiceLink(ctx, &api.CreateInvoiceLinkParams{
		Title: p.Title, Description: p.Description, Payload: p.Payload, ProviderToken: p.ProviderToken,
		Currency: p.Currency, Prices: p.Prices, SubscriptionPeriod: models.Ptr(int64(2592000)),
	})
}

// Refund requests a full refund. Only call after merchant authorization.
func (r StarReceipt) Refund(ctx context.Context, client *api.Client) error {
	if client == nil || r.UserID <= 0 || strings.TrimSpace(r.ChargeID) == "" {
		return errors.New("bot: invalid Stars refund target")
	}
	_, err := client.RefundStarPayment(ctx, &api.RefundStarPaymentParams{UserID: r.UserID, TelegramPaymentChargeID: r.ChargeID})
	return err
}

// SetRenewal uses the initial subscription receipt. Enabling allows the user to resume.
func (r StarReceipt) SetRenewal(ctx context.Context, client *api.Client, enabled bool) error {
	if client == nil || !r.Subscription || !r.FirstRecurring || r.UserID <= 0 || strings.TrimSpace(r.ChargeID) == "" {
		return errors.New("bot: initial subscription receipt required")
	}
	_, err := client.EditUserStarSubscription(ctx, &api.EditUserStarSubscriptionParams{UserID: r.UserID, TelegramPaymentChargeID: r.ChargeID, IsCanceled: !enabled})
	return err
}
