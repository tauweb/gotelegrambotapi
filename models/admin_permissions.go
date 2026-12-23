package models

// AdminPermissions lists common moderation and channel grants. Set each
// required field to true. A zero requirement still requires an administrator.
type AdminPermissions struct {
	CanRestrictMembers, CanDeleteMessages, CanPinMessages bool
	CanPostMessages, CanEditMessages                      bool
}

// AdministratorPermissions returns explicit grants. Owners have no explicit
// administrator flags. Use Allows for checks that include owners.
func (m ChatMember) AdministratorPermissions() AdminPermissions {
	a, ok := m.Variant().(*ChatMemberAdministrator)
	if !ok || a == nil {
		return AdminPermissions{}
	}
	return AdminPermissions{CanRestrictMembers: a.CanRestrictMembers, CanDeleteMessages: a.CanDeleteMessages,
		CanPinMessages:  a.CanPinMessages != nil && *a.CanPinMessages,
		CanPostMessages: a.CanPostMessages != nil && *a.CanPostMessages,
		CanEditMessages: a.CanEditMessages != nil && *a.CanEditMessages}
}

// Allows checks all requested grants against a cached role and permissions.
func (p AdminPermissions) Allows(role ChatMemberStatus, need AdminPermissions) bool {
	if role == ChatMemberStatusOwner {
		return true
	}
	return role == ChatMemberStatusAdministrator &&
		(!need.CanRestrictMembers || p.CanRestrictMembers) &&
		(!need.CanDeleteMessages || p.CanDeleteMessages) &&
		(!need.CanPinMessages || p.CanPinMessages) &&
		(!need.CanPostMessages || p.CanPostMessages) &&
		(!need.CanEditMessages || p.CanEditMessages)
}

// Allows includes owners and rejects unknown roles.
func (m ChatMember) Allows(need AdminPermissions) bool {
	return m.IsAdmin() && m.AdministratorPermissions().Allows(m.Status(), need)
}
