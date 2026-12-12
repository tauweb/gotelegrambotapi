package models

import (
	"encoding/json"
	"errors"
)

// PollType identifies an ordinary poll or a quiz.
type PollType string

const (
	PollTypeRegular PollType = "regular"
	PollTypeQuiz    PollType = "quiz"
)

// MarshalJSON serializes a documented poll type.
func (p PollType) MarshalJSON() ([]byte, error) {
	switch p {
	case PollTypeRegular, PollTypeQuiz:
		return json.Marshal(string(p))
	default:
		return nil, errors.New("telegrambotapi: invalid poll type")
	}
}

// StickerFormat identifies how a sticker file is encoded.
type StickerFormat string

const (
	StickerFormatStatic   StickerFormat = "static"
	StickerFormatAnimated StickerFormat = "animated"
	StickerFormatVideo    StickerFormat = "video"
)

// MarshalJSON serializes a documented sticker format.
func (s StickerFormat) MarshalJSON() ([]byte, error) {
	switch s {
	case StickerFormatStatic, StickerFormatAnimated, StickerFormatVideo:
		return json.Marshal(string(s))
	default:
		return nil, errors.New("telegrambotapi: invalid sticker format")
	}
}

// StickerType describes what a sticker is used for, independent of its format.
type StickerType string

const (
	StickerTypeRegular     StickerType = "regular"
	StickerTypeMask        StickerType = "mask"
	StickerTypeCustomEmoji StickerType = "custom_emoji"
)

// MarshalJSON serializes a documented sticker type.
func (s StickerType) MarshalJSON() ([]byte, error) {
	switch s {
	case StickerTypeRegular, StickerTypeMask, StickerTypeCustomEmoji:
		return json.Marshal(string(s))
	default:
		return nil, errors.New("telegrambotapi: invalid sticker type")
	}
}

// ChatType identifies the type of a chat received from Telegram.
type ChatType string

const (
	ChatTypePrivate    ChatType = "private"
	ChatTypeGroup      ChatType = "group"
	ChatTypeSupergroup ChatType = "supergroup"
	ChatTypeChannel    ChatType = "channel"
)
