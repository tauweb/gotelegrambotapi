package models

import "testing"

func TestFullName(t *testing.T) {
	u := &User{FirstName: " Ada ", LastName: Ptr(" Lovelace ")}
	if NewChatMember(&ChatMemberMember{User: u}).FullName() != "Ada Lovelace" || (ChatMember{}).FullName() != "" {
		t.Fatal("member name")
	}
	u.LastName = nil
	if u.FullName() != "Ada" {
		t.Fatal(u.FullName())
	}
}
