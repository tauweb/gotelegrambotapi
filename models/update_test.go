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

func TestCommonUpdateMatchesGeneralDecoder(t *testing.T) {
	// Whitespace before the first key forces the generic path on the same JSON.
	for _, wire := range []string{
		`{"update_id":0,"message":null}`,
		`{"update_id": 123, "message":{"text":"a,b}","from":{"id":8}}}`,
		`{"update_id":9223372036854775807,"callback_query":{"id":"a","data":"x:42"}}`,
		`{"update_id":7,"message":{"text":"first"},"message":{"message_id":2}}`,
		`{"update_id":7,"message":{},"extra":{"a":1}}`,
		`{"update_id":7,"callback_query":{},"update_id":9}`,
		`{"update_id":7,"message":{"message_id":"wrong"}}`,
		`{"update_id":7,"callback_query":[]}`,
		`{"update_id":9223372036854775808,"message":{}}`,
	} {
		var a, b models.Update
		a.UpdateID = 55
		b.UpdateID = 55
		errA := a.UnmarshalJSON([]byte(wire))
		errB := b.UnmarshalJSON([]byte("{ " + wire[1:]))
		if (errA == nil) != (errB == nil) || errA != nil && (errA.Error() != errB.Error() || a.UpdateID != 55) {
			t.Fatalf("%s: %v / %v", wire, errA, errB)
		}
		x, err := json.Marshal(a)
		if err != nil {
			t.Fatal(err)
		}
		y, err := json.Marshal(b)
		if err != nil || string(x) != string(y) {
			t.Fatalf("%s: %s vs %s (%v)", wire, x, y, err)
		}
	}
}
