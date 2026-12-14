// Command botapi-gen generates the Go client surface from the pinned schema.
package main

import (
	"encoding/json"
	"flag"
	"log"
	"os"
	"path/filepath"

	"github.com/tauweb/gotelegrambotapi/internal/generate"
	"github.com/tauweb/gotelegrambotapi/internal/inventory"
)

func main() {
	log.SetFlags(0)
	schemaPath := flag.String("schema", "schema-10.5.json", "complete schema JSON")
	indexPath := flag.String("inventory", "inventory-10.5.json", "pinned inventory JSON")
	out := flag.String("out", ".", "module root for generated Go files")
	check := flag.Bool("check", false, "check generated files without writing")
	flag.Parse()
	var snapshot generate.Snapshot
	read(*schemaPath, &snapshot)
	var index inventory.Inventory
	read(*indexPath, &index)
	files, err := generate.Render(snapshot, index)
	if err != nil {
		log.Fatal(err)
	}
	for _, file := range files {
		path := filepath.Join(*out, file.Path)
		if *check {
			got, err := os.ReadFile(path)
			if err != nil || string(got) != string(file.Data) {
				log.Fatalf("%s needs regeneration", path)
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			log.Fatal(err)
		}
		if err := os.WriteFile(path, file.Data, 0o644); err != nil {
			log.Fatal(err)
		}
	}
}

func read(path string, value any) {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}
	if err := json.Unmarshal(data, value); err != nil {
		log.Fatalf("%s: %v", path, err)
	}
}
