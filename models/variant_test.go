package models_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/tauweb/gotelegrambotapi/models"
)

func TestInlineQueryResultSelectsCachedAndRemoteVariants(t *testing.T) {
	var variants []models.InlineQueryResult
	err := json.Unmarshal([]byte(`[
		{"type":"photo","id":"cached","photo_file_id":"file"},
		{"type":"photo","id":"remote","photo_url":"https://example.test/photo","thumbnail_url":"https://example.test/thumb"}
	]`), &variants)
	if err != nil {
		t.Fatal(err)
	}
	cached, ok := variants[0].Variant().(*models.InlineQueryResultCachedPhoto)
	if !ok || cached.PhotoFileID != "file" {
		t.Fatalf("unexpected cached variant: %#v", variants[0].Variant())
	}
	remote, ok := variants[1].Variant().(*models.InlineQueryResultPhoto)
	if !ok || remote.PhotoURL != "https://example.test/photo" {
		t.Fatalf("unexpected remote variant: %#v", variants[1].Variant())
	}
}

func TestInlineQueryResultPreservesUnknownOrAmbiguousObjects(t *testing.T) {
	for _, wire := range []string{
		`{"type":"future","metadata":{"id":7}}`,
		`{"type":"photo","photo_url":"https://example.test","photo_file_id":"file"}`,
	} {
		var variant models.InlineQueryResult
		if err := json.Unmarshal([]byte(wire), &variant); err != nil {
			t.Fatal(err)
		}
		raw := variant.RawVariant()
		if variant.Variant() != nil || string(raw) != wire {
			t.Fatalf("unknown variant was lost: %s", raw)
		}
		raw[0] = ' '
		encoded, err := json.Marshal(variant)
		if err != nil || string(encoded) != wire {
			t.Fatalf("unknown variant changed: %s, %v", encoded, err)
		}
	}
}

func TestTypedReactionAddsItsDiscriminator(t *testing.T) {
	value := models.NewReactionType(&models.ReactionTypeEmoji{Emoji: "👍"})
	encoded, err := json.Marshal(value)
	if err != nil || !strings.Contains(string(encoded), `"type":"emoji"`) {
		t.Fatalf("incorrect reaction: %s, %v", encoded, err)
	}
	var decoded models.ReactionType
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatal(err)
	}
	emoji, ok := decoded.Variant().(*models.ReactionTypeEmoji)
	if !ok || emoji.Emoji != "👍" {
		t.Fatalf("incorrectly decoded reaction: %#v", decoded.Variant())
	}
	if _, err := json.Marshal(models.NewReactionType(&models.ReactionTypeEmoji{Type: "paid"})); err == nil {
		t.Fatal("allowed a conflicting reaction discriminator")
	}
}

func TestChatMemberUsesStatusDiscriminator(t *testing.T) {
	value := models.NewChatMember(&models.ChatMemberOwner{User: &models.User{ID: 7}})
	wire, err := json.Marshal(value)
	if err != nil || !strings.Contains(string(wire), `"status":"creator"`) {
		t.Fatalf("incorrect member discriminator: %s, %v", wire, err)
	}
	var decoded models.ChatMember
	if err := json.Unmarshal(wire, &decoded); err != nil {
		t.Fatal(err)
	}
	owner, ok := decoded.Variant().(*models.ChatMemberOwner)
	if !ok || owner.User == nil || owner.User.ID != 7 {
		t.Fatalf("unexpected member: %#v", decoded.Variant())
	}
}

func TestMediaGroupRejectsAnimationAsTypedItem(t *testing.T) {
	if _, ok := any(&models.InputMediaAnimation{}).(models.MediaGroupItemVariant); ok {
		t.Fatal("sendMediaGroup must not accept InputMediaAnimation")
	}
	group := models.NewMediaGroupItem(&models.InputMediaPhoto{Media: "attach://picture"})
	wire, err := json.Marshal(group)
	if err != nil || !strings.Contains(string(wire), `"type":"photo"`) {
		t.Fatalf("bad group item: %s, %v", wire, err)
	}
}

func TestRichTextSupportsPlainNestedAndUnknownValues(t *testing.T) {
	value := models.SequenceRichText(
		models.PlainRichText("Hello"),
		models.NewRichText(&models.RichTextBold{Text: models.PlainRichText("world")}),
	)
	wire, err := json.Marshal(value)
	if err != nil || string(wire) != `["Hello",{"text":"world","type":"bold"}]` {
		t.Fatalf("unexpected rich text: %s %v", wire, err)
	}
	var decoded models.RichText
	if err := json.Unmarshal([]byte(`["Hello",{"type":"future","value":1}]`), &decoded); err != nil {
		t.Fatal(err)
	}
	sequence, ok := decoded.Variant().(*models.RichTextSequence)
	if !ok || len(*sequence) != 2 || string((*sequence)[1].RawVariant()) != `{"type":"future","value":1}` {
		t.Fatalf("rich text lost a nested variant: %#v", decoded.Variant())
	}
}

func TestInputMessageContentDoesNotGuessBetweenShapes(t *testing.T) {
	var content models.InputMessageContent
	for _, wire := range []string{
		`{"latitude":1,"longitude":2,"title":"Venue","address":"Street"}`,
		`{"message_text":"text","latitude":1,"longitude":2}`,
	} {
		if err := json.Unmarshal([]byte(wire), &content); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(wire, "address") {
			if _, ok := content.Variant().(*models.InputVenueMessageContent); !ok {
				t.Fatalf("venue matched the less specific location shape: %#v", content.Variant())
			}
		} else if content.Variant() != nil || string(content.RawVariant()) != wire {
			t.Fatal("ambiguous content was not preserved")
		}
	}
}

func TestMaybeInaccessibleMessageDistinguishesZeroDate(t *testing.T) {
	for _, tc := range []struct {
		wire         string
		inaccessible bool
	}{
		{`{"chat":{"id":8},"message_id":7,"date":0}`, true},
		{`{"chat":{"id":8},"message_id":7,"date":1730000000}`, false},
	} {
		var message models.MaybeInaccessibleMessage
		if err := json.Unmarshal([]byte(tc.wire), &message); err != nil {
			t.Fatal(err)
		}
		_, isInaccessible := message.Variant().(*models.InaccessibleMessage)
		_, isAccessible := message.Variant().(*models.Message)
		if isInaccessible != tc.inaccessible || isAccessible == tc.inaccessible {
			t.Fatalf("unexpected message type: %#v", message.Variant())
		}
	}
}

func TestReplyMarkupPreservesUnrecognizedShape(t *testing.T) {
	var markup models.ReplyMarkup
	for _, wire := range []string{
		`{"inline_keyboard":[]}`,
		`{"inline_keyboard":[],"keyboard":[]}`,
	} {
		if err := json.Unmarshal([]byte(wire), &markup); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(wire, `"keyboard"`) {
			if markup.Variant() != nil || string(markup.RawVariant()) != wire {
				t.Fatal("ambiguous markup was not preserved")
			}
		} else if _, ok := markup.Variant().(*models.InlineKeyboardMarkup); !ok {
			t.Fatalf("unexpected markup: %#v", markup.Variant())
		}
	}
}

func TestRichMessageMediaItemAllowsVoiceNotesNotLivePhotos(t *testing.T) {
	if _, ok := any(&models.InputMediaLivePhoto{}).(models.RichMessageMediaItemVariant); ok {
		t.Fatal("rich message media must not accept live photos")
	}
	item := models.NewRichMessageMediaItem(&models.InputMediaVoiceNote{Media: "voice-id"})
	wire, err := json.Marshal(item)
	if err != nil || !strings.Contains(string(wire), `"type":"voice_note"`) {
		t.Fatalf("unexpected rich message media: %s (%v)", wire, err)
	}
}
