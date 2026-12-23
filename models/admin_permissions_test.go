package models

import "testing"

func TestAdminPermissions(t *testing.T) {
	need := AdminPermissions{CanPinMessages: true, CanDeleteMessages: true}
	for _, tc := range []struct {
		m    ChatMember
		want bool
	}{
		{NewChatMember(&ChatMemberOwner{}), true},
		{NewChatMember(&ChatMemberAdministrator{CanDeleteMessages: true, CanPinMessages: Ptr(true)}), true},
		{NewChatMember(&ChatMemberAdministrator{CanDeleteMessages: true}), false},
		{NewChatMember(&ChatMemberMember{}), false},
		{ChatMember{}, false},
	} {
		if tc.m.Allows(need) != tc.want || tc.m.Allows(AdminPermissions{}) != tc.m.IsAdmin() {
			t.Fatal(tc.m.Status())
		}
	}
	if need.Allows(ChatMemberStatusMember, need) {
		t.Fatal("flags without administrator role")
	}
}
