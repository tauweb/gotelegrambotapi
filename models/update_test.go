package models_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/tauweb/gotelegrambotapi/models"
)

func TestUpdatePreservesUnknownFieldsAcrossRoundTrip(t *testing.T) {
	var update models.Update
	wire := `{"update_id":42,"future_update":{"data":[1,2]}}`
	if err := json.Unmarshal([]byte(wire), &update); err != nil {
		t.Fatal(err)
	}
	unknown := update.UnknownFields()
	if update.UpdateID != 42 || len(unknown) != 1 || string(unknown["future_update"]) != `{"data":[1,2]}` {
		t.Fatalf("unexpected decoded update: %v, %s", update.UpdateID, unknown)
	}
	unknown["future_update"][0] = ' '
	delete(unknown, "future_update")
	encoded, err := json.Marshal(update)
	if err != nil || !strings.Contains(string(encoded), `"future_update":{"data":[1,2]}`) {
		t.Fatalf("unknown field was lost or mutable: %s (%v)", encoded, err)
	}
	if err := json.Unmarshal([]byte(`{"update_id":43,"message":{"message_id":7}}`), &update); err != nil {
		t.Fatal(err)
	}
	if update.Message == nil || update.Message.MessageID != 7 || update.UnknownFields() != nil {
		t.Fatalf("known field was lost or stale extras were retained: %+v", update)
	}
}
