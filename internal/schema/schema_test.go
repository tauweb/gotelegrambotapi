package schema

import (
	"reflect"
	"strings"
	"testing"
)

func TestMethodParametersAndReturn(t *testing.T) {
	page := `# answerInlineQuery

On success, *True* is returned.

|Parameter|Type|Required|Description|
|----|
|inline_query_id|String|Yes|ID|
|results|Array of [InlineQueryResult](/bots/api/types/inlinequeryresult.md)|Yes|Results|
|cache_time|Integer|Optional|Can be zero \| omitted|
`
	got, err := Parse("answerInlineQuery", "method", []byte(page), Override{})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Fields) != 3 || got.Fields[0].Optional || !got.Fields[2].Optional ||
		!reflect.DeepEqual(got.Fields[1].Types, []TypeRef{{Name: "InlineQueryResult", Array: 1}}) ||
		!reflect.DeepEqual(got.Returns, []TypeRef{{Name: "True"}}) {
		t.Fatalf("unexpected method: %+v", got)
	}
}

func TestAmbiguousReturnRequiresReviewedOverride(t *testing.T) {
	page := []byte("# editMessageText\n\nOn success, the Message is returned; otherwise, True is returned.\n\n" +
		"|Parameter|Type|Required|Description|\n|---|\n|chat_id|Integer or String|Optional|Chat ID|\n")
	if _, err := Parse("editMessageText", "method", page, Override{}); err == nil || !strings.Contains(err.Error(), "ambiguous return") {
		t.Fatalf("expected ambiguity, got %v", err)
	}
	got, err := Parse("editMessageText", "method", page, Override{Returns: "Message or True"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Returns) != 2 || len(got.Fields[0].Types) != 2 {
		t.Fatalf("lost union: %+v", got)
	}
}

func TestObjectAndVariantShapes(t *testing.T) {
	fields := []byte("# ResponseParameters\n\n|Field|Type|Description|\n|---|\n|retry_after|Integer|*Optional*. Retry window.|\n")
	object, err := Parse("ResponseParameters", "type", fields, Override{})
	if err != nil || len(object.Fields) != 1 || !object.Fields[0].Optional {
		t.Fatalf("unexpected object %+v: %v", object, err)
	}
	variants := []byte("# SomeUnion\n\n* [Message](/bots/api/types/message.md)\n* [User](/bots/api/types/user.md)\n")
	union, err := Parse("SomeUnion", "type", variants, Override{})
	if err != nil || len(union.Variants) != 2 || union.Opaque {
		t.Fatalf("unexpected union %+v: %v", union, err)
	}
}

func TestMultilineDescriptionAndHeterogeneousArray(t *testing.T) {
	page := []byte("# sendMediaGroup\n\n|Parameter|Type|Required|Description|\n|---|\n" +
		"|media|Array of InputMediaPhoto, InputMediaVideo and InputMediaAudio|Yes|First line\\\n" +
		"Second line. |\n|chat_id|Integer or String|Yes|Chat ID|\n")
	got, err := Parse("sendMediaGroup", "method", page, Override{Returns: "Array of Message"})
	if err != nil {
		t.Fatal(err)
	}
	element := got.Fields[0].Types[0]
	if len(got.Fields) != 2 || element.Array != 1 || len(element.Variants) != 3 || got.Returns[0].Array != 1 {
		t.Fatalf("unexpected media group schema: %+v", got)
	}
}

func TestDocumentedDiscriminatorLiteral(t *testing.T) {
	for _, description := range []string{"Type of result, must be *photo*", `Type of reaction, always "photo"`} {
		page := []byte("# Example\n\n|Field|Type|Description|\n|---|\n|type|String|" + description + "|\n")
		def, err := Parse("Example", "type", page, Override{})
		if err != nil || len(def.Fields) != 1 || def.Fields[0].Literal != "photo" {
			t.Fatalf("discriminator missing from %+v: %v", def, err)
		}
	}
}
