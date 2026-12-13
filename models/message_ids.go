package models

// MessageIDs returns the chat and message IDs for either documented variant.
// It returns ok=false for a nil receiver, an unknown variant, or missing IDs.
// Use Variant when the caller needs to know whether the message is accessible.
func (u *MaybeInaccessibleMessage) MessageIDs() (chatID, messageID int64, ok bool) {
	if u == nil {
		return 0, 0, false
	}
	var chat *Chat
	switch message := u.Variant().(type) {
	case *Message:
		if message != nil {
			chat, messageID = message.Chat, message.MessageID
		}
	case *InaccessibleMessage:
		if message != nil {
			chat, messageID = message.Chat, message.MessageID
		}
	}
	if chat == nil || chat.ID == 0 || messageID <= 0 {
		return 0, 0, false
	}
	return chat.ID, messageID, true
}
