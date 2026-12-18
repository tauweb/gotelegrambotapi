package bot

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/tauweb/gotelegrambotapi"
	"github.com/tauweb/gotelegrambotapi/botmock"
	"github.com/tauweb/gotelegrambotapi/models"
)

func TestStarsInvoiceLimits(t *testing.T) {
	chat := models.NumericChatID(1)
	title, desc, payload := strings.Repeat("⭐", 32), strings.Repeat("я", 255), strings.Repeat("я", 64)
	if _, err := StarsInvoice(title, payload, 1).Description(desc).Build(chat); err != nil {
		t.Fatal(err)
	}
	for i, b := range []*StarsInvoiceBuilder{
		nil, StarsInvoice("a", "b", 1), StarsInvoice(title+"x", "b", 1).Description(desc),
		StarsInvoice(title, payload+"x", 1).Description(desc), StarsInvoice(title, payload, 1).Description(desc + "x"),
		StarsInvoice(title, payload, 0).Description(desc), StarsInvoice(title, payload, -1).Description(desc),
		StarsInvoice(title, "", 1).Description(desc), StarsInvoice("", "b", 1).Description(desc),
		StarsInvoice(title, "\xff", 1).Description(desc),
	} {
		if _, err := b.Build(chat); err == nil {
			t.Fatalf("accepted invalid case %d", i)
		}
	}
}

func TestSendStarsInvoice(t *testing.T) {
	calls := 0
	client, err := botmock.New(func(method string, r *http.Request) (int, string) {
		calls++
		var p gotelegrambotapi.SendInvoiceParams
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			t.Fatal(err)
		}
		if method != "sendInvoice" || p.Currency != "XTR" || p.ProviderToken == nil || *p.ProviderToken != "" || len(p.Prices) != 1 || p.Prices[0].Amount != 50 || p.Prices[0].Label != "Book" || p.Payload != "order-1" || p.Description != "PDF" || p.MessageThreadID == nil || *p.MessageThreadID != 8 || p.DisableNotification == nil || !*p.DisableNotification {
			t.Fatal(method, p)
		}
		return 200, `{"ok":true,"result":{"message_id":1}}`
	})
	if err != nil {
		t.Fatal(err)
	}
	c := &Context{context.Background(), client, &models.Update{Message: &models.Message{Chat: &models.Chat{ID: 7}, MessageThreadID: models.Ptr(int64(8))}}}
	if c.SendInvoice(nil) == nil || calls != 0 {
		t.Fatal("invalid invoice reached transport")
	}
	if err := c.SendInvoice(StarsInvoice("Book", "order-1", 50).Description("PDF").Silent()); err != nil || calls != 1 {
		t.Fatal(err, calls)
	}
}
