// Package models contains the Telegram Bot API request and response objects.
//
// Optional scalar fields use pointers. A nil pointer omits an input field;
// Ptr(false), Ptr(int64(0)), and Ptr("") explicitly send those values.
// For optional lists, use Ptr([]T{}) to send an empty JSON array. Do not
// assume a field accepts JSON null: check the Telegram reference.
//
// NumericChatID keeps numeric chat identifiers as int64. Use UsernameChatID
// only for parameters that allow a public username.
//
// Wrap a concrete alternative in the corresponding New constructor for a
// union. For decoded unions, Variant returns the typed object; RawVariant
// retains the original JSON for an unknown or ambiguous variant. The Update
// model also preserves unknown top-level fields through UnknownFields.
//
// See https://core.telegram.org/bots/api#available-types for the wire contract.
package models
