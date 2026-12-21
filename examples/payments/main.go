// Command payments simulates a Stars purchase entirely in memory.
// It never reads a bot token or communicates with Telegram.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"sync"

	"github.com/tauweb/gotelegrambotapi/bot"
	"github.com/tauweb/gotelegrambotapi/botmock"
	"github.com/tauweb/gotelegrambotapi/models"
)

// This store represents one digital entitlement per order, for this process only.
// Use a durable transaction covering both unique keys and the grant in production.
type store struct {
	mu      sync.Mutex
	charges map[string]bot.StarReceipt
	orders  map[string]string
}

func (s *store) FulfillOnce(ctx context.Context, r bot.StarReceipt) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return false, err
	}
	if prior, seen := s.charges[r.ChargeID]; seen {
		if prior != r {
			return false, errors.New("conflicting receipt")
		}
		return false, nil
	}
	if _, exists := s.orders[r.Payload]; exists {
		return false, errors.New("second charge for completed order requires review")
	}
	s.charges[r.ChargeID] = r
	s.orders[r.Payload] = r.ChargeID
	return true, nil
}

func main() {
	if err := simulate(os.Stdout); err != nil {
		log.Fatal(err)
	}
}

func simulate(w io.Writer) error {
	// Only the merchant defines the price, order ID and intended buyer.
	order := bot.StarOrder{UserID: 42, Amount: 10, Payload: "guide-42"}
	user := &models.User{ID: 42}
	receiptStore := &store{charges: map[string]bot.StarReceipt{}, orders: map[string]string{}}
	client, err := botmock.New(func(method string, r *http.Request) (int, string) {
		switch method {
		case "sendInvoice":
			return 200, `{"ok":true,"result":{"message_id":1}}`
		case "answerPreCheckoutQuery":
			var p struct {
				OK bool `json:"ok"`
			}
			if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
				return 400, `{"ok":false}`
			}
			fmt.Fprintln(w, "Checkout approved:", p.OK)
			return 200, `{"ok":true,"result":true}`
		default:
			return 400, `{"ok":false,"description":"unexpected method"}`
		}
	})
	if err != nil {
		return err
	}
	app := bot.New(client)
	app.OnPreCheckout(func(c *bot.Context) error {
		// Reject a mismatch. Approval alone must never grant the product.
		_, err := c.CheckStars(&order, "Order unavailable")
		return err
	})
	app.OnPayment(func(c *bot.Context) error {
		granted, err := c.FulfillStars(order, receiptStore)
		if err != nil {
			return err
		}
		fmt.Fprintln(w, "New entitlement:", granted)
		return nil
	})
	handle, err := app.Handler()
	if err != nil {
		return err
	}
	ctx := context.Background()
	chat := &models.Chat{ID: user.ID, Type: models.ChatTypePrivate}
	buyer := &bot.Context{Context: ctx, Client: client, Update: &models.Update{Message: &models.Message{Chat: chat, From: user}}}
	if err := buyer.SendInvoice(bot.StarsInvoice("Guide", order.Payload, order.Amount).Description("Digital guide")); err != nil {
		return err
	}

	// Simulate a mismatched amount followed by a valid checkout.
	for i, amount := range []int64{9, 10} {
		q := &models.PreCheckoutQuery{ID: fmt.Sprint(i + 1), From: user, Currency: "XTR", InvoicePayload: order.Payload, TotalAmount: amount}
		if err := handle(ctx, &models.Update{UpdateID: int64(i + 1), PreCheckoutQuery: q}); err != nil {
			return err
		}
	}
	payment := &models.SuccessfulPayment{Currency: "XTR", InvoicePayload: order.Payload, TotalAmount: 10, TelegramPaymentChargeID: "charge-1"}
	for _, id := range []int64{3, 4} {
		// Distinct update IDs can refer to the same charge.
		if err := handle(ctx, &models.Update{UpdateID: id, Message: &models.Message{Chat: chat, From: user, SuccessfulPayment: payment}}); err != nil {
			return err
		}
	}
	return nil
}
