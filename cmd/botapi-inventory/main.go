// Command botapi-inventory snapshots the official Bot API indexes.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"log"
	"os"

	"github.com/tauweb/gotelegrambotapi/internal/inventory"
)

func main() {
	log.SetFlags(0)
	version := flag.String("version", "", "expected latest Bot API version in the supplied changelog")
	methods := flag.String("methods", "", "path to the official api.md")
	types := flag.String("types", "", "path to the official api/types.md")
	rich := flag.String("rich", "", "path to the official api/rich-messages.md")
	changelog := flag.String("changelog", "", "path to the official api-changelog.md")
	out := flag.String("out", "", "write the generated inventory to this file (default stdout)")
	check := flag.String("check", "", "check the supplied inventory for drift instead of writing it")
	flag.Parse()
	if *version == "" || *methods == "" || *types == "" || *rich == "" || *changelog == "" || (*check != "" && *out != "") {
		flag.Usage()
		os.Exit(2)
	}
	doc, err := inventory.Parse(*version, read(*methods), read(*types), read(*rich), read(*changelog))
	if err != nil {
		log.Fatal(err)
	}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	data = append(data, '\n')
	switch {
	case *check != "":
		if !bytes.Equal(read(*check), data) {
			log.Fatal("inventory differs from the supplied source indexes")
		}
	case *out != "":
		if err := os.WriteFile(*out, data, 0o644); err != nil {
			log.Fatal(err)
		}
	default:
		if _, err := os.Stdout.Write(data); err != nil {
			log.Fatal(err)
		}
	}
}

func read(path string) []byte {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}
	return data
}
