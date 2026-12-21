package models

import "strings"

// FullName joins available name parts, returning an empty string for a missing user.
func (u *User) FullName() string {
	if u == nil {
		return ""
	}
	name := strings.TrimSpace(u.FirstName)
	if u.LastName != nil {
		name = strings.TrimSpace(name + " " + strings.TrimSpace(*u.LastName))
	}
	return name
}

// FullName returns the member's display name, if available.
func (m ChatMember) FullName() string { return m.User().FullName() }
