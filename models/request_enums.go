package models

import (
	"encoding/json"
	"errors"
	"strings"
)

// ParseMode selects how Telegram parses message formatting.
type ParseMode string

const (
	ParseModeHTML       ParseMode = "HTML"
	ParseModeMarkdownV2 ParseMode = "MarkdownV2"
	ParseModeMarkdown   ParseMode = "Markdown"
)

// MarshalJSON serializes a supported formatting mode.
func (m ParseMode) MarshalJSON() ([]byte, error) {
	switch strings.ToLower(string(m)) {
	case "html":
		return json.Marshal(string(ParseModeHTML))
	case "markdownv2":
		return json.Marshal(string(ParseModeMarkdownV2))
	case "markdown":
		return json.Marshal(string(ParseModeMarkdown))
	default:
		return nil, errors.New("telegrambotapi: invalid parse mode")
	}
}

// ChatAction selects the status shown by sendChatAction.
type ChatAction string

const (
	ChatActionTyping          ChatAction = "typing"
	ChatActionUploadPhoto     ChatAction = "upload_photo"
	ChatActionRecordVideo     ChatAction = "record_video"
	ChatActionUploadVideo     ChatAction = "upload_video"
	ChatActionRecordVoice     ChatAction = "record_voice"
	ChatActionUploadVoice     ChatAction = "upload_voice"
	ChatActionUploadDocument  ChatAction = "upload_document"
	ChatActionChooseSticker   ChatAction = "choose_sticker"
	ChatActionFindLocation    ChatAction = "find_location"
	ChatActionRecordVideoNote ChatAction = "record_video_note"
	ChatActionUploadVideoNote ChatAction = "upload_video_note"
)

// MarshalJSON serializes a supported chat action.
func (a ChatAction) MarshalJSON() ([]byte, error) {
	switch a {
	case ChatActionTyping, ChatActionUploadPhoto, ChatActionRecordVideo,
		ChatActionUploadVideo, ChatActionRecordVoice, ChatActionUploadVoice,
		ChatActionUploadDocument, ChatActionChooseSticker, ChatActionFindLocation,
		ChatActionRecordVideoNote, ChatActionUploadVideoNote:
		return json.Marshal(string(a))
	default:
		return nil, errors.New("telegrambotapi: invalid chat action")
	}
}

// CallbackQueryMode controls whether callbacks contain a message or inline ID.
type CallbackQueryMode string

const (
	CallbackQueryModeDefault CallbackQueryMode = "default"
	CallbackQueryModeAuto    CallbackQueryMode = "auto"
	CallbackQueryModeInline  CallbackQueryMode = "inline"
)

// MarshalJSON serializes a documented callback query mode.
func (m CallbackQueryMode) MarshalJSON() ([]byte, error) {
	switch m {
	case CallbackQueryModeDefault, CallbackQueryModeAuto, CallbackQueryModeInline:
		return json.Marshal(string(m))
	default:
		return nil, errors.New("telegrambotapi: invalid callback query mode")
	}
}
