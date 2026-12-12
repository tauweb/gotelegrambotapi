package inventory

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

func TestParseSeparatesDeclarationsFromReferences(t *testing.T) {
	methods := []byte("# Telegram Bot API\nSee [stray](/bots/api/methods/stray.md).\n" +
		"- [sendMessage](/bots/api/methods/sendmessage.md): send a message.\n" +
		"- [getMe](/bots/api/methods/getme.md): get information.\n")
	types := []byte("- [BotFullInfo](/bots/api/types/botfullinfo.md): bot info.\n")
	rich := []byte("- [InputRichMessage](/bots/api/types/inputrichmessage.md): rich message.\n")
	changelog := []byte("**Bot API 10.5**\n**Bot API 10.4**\n")
	got, err := Parse("10.5", methods, types, rich, changelog)
	if err != nil {
		t.Fatal(err)
	}
	want := []Entry{
		{Name: "getMe", Path: "/bots/api/methods/getme.md"},
		{Name: "sendMessage", Path: "/bots/api/methods/sendmessage.md"},
	}
	if !reflect.DeepEqual(got.Methods, want) || len(got.Types) != 2 || len(got.Sources) != 4 {
		t.Fatalf("unexpected inventory: %+v", got)
	}
	if _, err := Parse("10.4", methods, types, rich, changelog); err == nil {
		t.Fatal("accepted the wrong release")
	}
}

func TestEntriesRejectBrokenIndexRows(t *testing.T) {
	for _, input := range []string{
		"- [getMe](/bots/api/methods/getme.md)\n- [getMe](/bots/api/methods/getme.md)\n",
		"- [getMe](/bots/api/methods/getme-renamed.md)\n",
		"- [getMe](/bots/api/methods/getchat.md)\n",
		"- [getMe](/bots/api/types/getme.md)\n",
	} {
		if _, err := entries([]byte(input), "methods"); err == nil {
			t.Errorf("accepted broken index: %q", input)
		}
	}
}

func TestPinnedInventory(t *testing.T) {
	raw, err := os.ReadFile("../../inventory-10.5.json")
	if err != nil {
		t.Fatal(err)
	}
	var pinned Inventory
	if err := json.Unmarshal(raw, &pinned); err != nil {
		t.Fatal(err)
	}
	if pinned.Version != "10.5" || len(pinned.Methods) != 194 || len(pinned.Types) != 426 {
		t.Fatalf("unexpected coverage baseline: release %s, %d methods, %d types",
			pinned.Version, len(pinned.Methods), len(pinned.Types))
	}
}
