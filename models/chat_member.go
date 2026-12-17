package models

// ChatMemberStatus identifies a documented Telegram membership status.
type ChatMemberStatus string

const (
	ChatMemberStatusOwner         ChatMemberStatus = "creator"
	ChatMemberStatusAdministrator ChatMemberStatus = "administrator"
	ChatMemberStatusMember        ChatMemberStatus = "member"
	ChatMemberStatusRestricted    ChatMemberStatus = "restricted"
	ChatMemberStatusLeft          ChatMemberStatus = "left"
	ChatMemberStatusBanned        ChatMemberStatus = "kicked"
)

// Status returns the known variant's status, or an empty string for a zero
// or unknown variant. Unknown payloads remain available through RawVariant.
func (u ChatMember) Status() ChatMemberStatus {
	if u.value == nil {
		return ""
	}
	return ChatMemberStatus(u.value.telegramChatMemberType())
}

// User returns the user from a known variant, or nil if it is unavailable.
func (u ChatMember) User() *User {
	switch v := u.value.(type) {
	case *ChatMemberOwner:
		if v != nil {
			return v.User
		}
	case *ChatMemberAdministrator:
		if v != nil {
			return v.User
		}
	case *ChatMemberMember:
		if v != nil {
			return v.User
		}
	case *ChatMemberRestricted:
		if v != nil {
			return v.User
		}
	case *ChatMemberLeft:
		if v != nil {
			return v.User
		}
	case *ChatMemberBanned:
		if v != nil {
			return v.User
		}
	}
	return nil
}

// IsMember reports current membership. Unknown variants fail closed.
func (u ChatMember) IsMember() bool {
	switch v := u.Variant().(type) {
	case *ChatMemberMember:
		return v != nil
	case *ChatMemberRestricted:
		return v != nil && v.IsMember
	default:
		return u.IsAdmin()
	}
}

// IsAdmin includes the chat owner.
func (u ChatMember) IsAdmin() bool {
	switch v := u.Variant().(type) {
	case *ChatMemberOwner:
		return v != nil
	case *ChatMemberAdministrator:
		return v != nil
	}
	return false
}

// HasAdminRights grants the owner all rights and checks the requested
// privileges on administrators. A nil predicate grants no access.
func (u ChatMember) HasAdminRights(check func(*ChatMemberAdministrator) bool) bool {
	if check == nil {
		return false
	}
	switch v := u.Variant().(type) {
	case *ChatMemberOwner:
		return v != nil
	case *ChatMemberAdministrator:
		return v != nil && check(v)
	}
	return false
}
