package main

import (
	"bytes"
	"context"
	"testing"

	"github.com/tauweb/gotelegrambotapi/bot"
)

func TestPurchase(t *testing.T) {
	var out bytes.Buffer
	if err := simulate(&out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "Checkout approved: false\nCheckout approved: true\nNew entitlement: true\nNew entitlement: false\n" {
		t.Fatal(out.String())
	}
}
func TestSecondCharge(t *testing.T) {
	s := &store{charges: map[string]bot.StarReceipt{}, orders: map[string]string{}}
	r := bot.StarReceipt{StarOrder: bot.StarOrder{Payload: "order"}, ChargeID: "first"}
	if ok, err := s.FulfillOnce(context.Background(), r); !ok || err != nil {
		t.Fatal(ok, err)
	}
	r.ChargeID = "second"
	if ok, err := s.FulfillOnce(context.Background(), r); ok || err == nil {
		t.Fatal("second charge was not flagged")
	}
}
