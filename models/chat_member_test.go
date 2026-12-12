package models

import (
	"encoding/json"
	"testing"
)

func TestChatMemberAccessors(t *testing.T) {
	for _, status := range []ChatMemberStatus{
		ChatMemberStatusOwner, ChatMemberStatusAdministrator, ChatMemberStatusMember,
		ChatMemberStatusRestricted, ChatMemberStatusLeft, ChatMemberStatusBanned,
	} {
		var member ChatMember
		if err := json.Unmarshal([]byte(`{"status":"`+string(status)+`","user":{"id":7}}`), &member); err != nil {
			t.Fatal(err)
		}
		if member.Status() != status || member.User() == nil || member.User().ID != 7 {
			t.Fatalf("status %q: got %q and user %+v", status, member.Status(), member.User())
		}
	}
	var unknown ChatMember
	if err := json.Unmarshal([]byte(`{"status":"future","user":{"id":7}}`), &unknown); err != nil {
		t.Fatal(err)
	}
	if unknown.Status() != "" || unknown.User() != nil || len(unknown.RawVariant()) == 0 {
		t.Fatal("unknown membership must remain raw without exposing a known role")
	}
}
