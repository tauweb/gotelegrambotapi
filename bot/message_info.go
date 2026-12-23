package bot

import "github.com/tauweb/gotelegrambotapi/models"

// MessageInfo is a value snapshot of common message fields. Presence flags
// distinguish channel posts and anonymous replies from ordinary user messages.
type MessageInfo struct {
	ChatID, SenderID, Date, MessageID int64
	ReplyMessageID                    int64
	MediaGroupID                      string
	HasReply, HasSenderChat, HasPhoto bool
	ChatType                          models.ChatType
	HasSender, SenderIsBot            bool
	Text, Caption, SenderLanguage     string
}

// InspectMessage accepts messages and channel posts with a chat.
func InspectMessage(m *models.Message) (MessageInfo, bool) {
	if m == nil || m.Chat == nil {
		return MessageInfo{}, false
	}
	info := MessageInfo{ChatID: m.Chat.ID, ChatType: m.Chat.Type, MessageID: m.MessageID, Date: m.Date,
		HasPhoto: m.Photo != nil && len(*m.Photo) > 0, HasSenderChat: m.SenderChat != nil,
		MediaGroupID: stringValue(m.MediaGroupID), Text: stringValue(m.Text), Caption: stringValue(m.Caption)}
	if r := m.ReplyToMessage; r != nil {
		info.HasReply = true
		info.ReplyMessageID = r.MessageID
	}
	if u := m.From; u != nil {
		info.HasSender = true
		info.SenderID = u.ID
		info.SenderIsBot = u.IsBot
		info.SenderLanguage = stringValue(u.LanguageCode)
	}
	return info, true
}

func stringValue(s *string) string {
	if s != nil {
		return *s
	}
	return ""
}

// TextOrCaption prefers nonempty text.
func (m MessageInfo) TextOrCaption() string {
	if m.Text != "" {
		return m.Text
	}
	return m.Caption
}

// ReplySender returns the replied-to user and whether a sender chat was present.
// Anonymous messages can have a sender chat without a user.
func ReplySender(m *models.Message) (*models.User, bool) {
	if m == nil || m.ReplyToMessage == nil {
		return nil, false
	}
	return m.ReplyToMessage.From, m.ReplyToMessage.SenderChat != nil
}

// MessageInfo inspects the current context message.
func (c *Context) MessageInfo() (MessageInfo, bool) { return InspectMessage(c.Message()) }
