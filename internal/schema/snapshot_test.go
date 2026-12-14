package schema

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"

	"github.com/tauweb/gotelegrambotapi/internal/inventory"
)

func TestPinnedSchemaMatchesInventory(t *testing.T) {
	var index inventory.Inventory
	readSnapshot(t, "../../inventory-10.5.json", &index)
	var snapshot struct {
		Version     string
		Complete    bool
		Definitions []Definition
	}
	readSnapshot(t, "../../schema-10.5.json", &snapshot)
	if !snapshot.Complete || snapshot.Version != index.Version {
		t.Fatal("snapshot must match the pinned API version and represent the full inventory")
	}
	expected := make(map[string]bool)
	for _, entry := range index.Methods {
		expected["method/"+entry.Name] = true
	}
	for _, entry := range index.Types {
		expected["type/"+entry.Name] = true
	}
	for _, def := range snapshot.Definitions {
		key := def.Kind + "/" + def.Name
		if !expected[key] {
			t.Errorf("unexpected or duplicate declaration: %s", key)
		}
		delete(expected, key)
		digest, err := hex.DecodeString(def.SHA256)
		if err != nil || len(digest) != 32 {
			t.Errorf("missing page digest for %s", key)
		}
	}
	for key := range expected {
		t.Errorf("missing declaration: %s", key)
	}
}

func readSnapshot(t *testing.T, path string, target any) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, target); err != nil {
		t.Fatal(err)
	}
}
