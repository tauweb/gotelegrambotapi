// Command botapi-schema extracts a reviewed schema from locally saved API pages.
package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/tauweb/gotelegrambotapi/internal/inventory"
	"github.com/tauweb/gotelegrambotapi/internal/schema"
)

func main() {
	log.SetFlags(0)
	if len(os.Args) == 4 && os.Args[1] == "diff" {
		diff(os.Args[2], os.Args[3])
		return
	}
	indexFile := flag.String("inventory", "inventory-10.5.json", "pinned inventory JSON")
	pages := flag.String("pages", "", "root of local documentation files (retaining bots/api/... paths)")
	overrideFile := flag.String("overrides", "", "optional reviewed overrides JSON")
	only := flag.String("only", "", "comma-separated names for an explicitly incomplete preview")
	out := flag.String("out", "", "output schema path (default stdout)")
	flag.Parse()
	if *pages == "" {
		flag.Usage()
		os.Exit(2)
	}

	var index inventory.Inventory
	readJSON(*indexFile, &index)
	overrides := make(map[string]schema.Override)
	if *overrideFile != "" {
		readJSON(*overrideFile, &overrides)
	}
	selected := make(map[string]bool)
	if *only != "" {
		for _, name := range strings.Split(*only, ",") {
			selected[strings.TrimSpace(name)] = true
		}
	}
	typeNames := map[string]bool{"Integer": true, "String": true, "Boolean": true, "True": true, "Float": true}
	known := make(map[string]bool)
	for _, entry := range index.Types {
		typeNames[entry.Name] = true
	}
	var definitions []schema.Definition
	var problems []error
	attempted := 0
	for _, group := range []struct {
		kind    string
		entries []inventory.Entry
	}{{"method", index.Methods}, {"type", index.Types}} {
		for _, entry := range group.entries {
			known[entry.Name] = true
			if *only != "" && !selected[entry.Name] {
				continue
			}
			attempted++
			def, err := readDefinition(*pages, group.kind, entry, overrides[entry.Name], typeNames)
			if err != nil {
				problems = append(problems, fmt.Errorf("%s %s: %w", group.kind, entry.Name, err))
				continue
			}
			definitions = append(definitions, def)
		}
	}
	for _, names := range []map[string]bool{selected, overrideNames(overrides)} {
		for name := range names {
			if !known[name] {
				log.Fatalf("unknown inventory entry %q", name)
			}
		}
	}
	if len(problems) != 0 {
		for _, problem := range problems {
			log.Print(problem)
		}
		log.Fatalf("schema audit: %d of %d declarations extracted; %d need attention (no schema emitted)",
			len(definitions), attempted, len(problems))
	}
	if len(definitions) == 0 {
		log.Fatal("no definitions extracted")
	}
	dst := os.Stdout
	if *out != "" {
		file, err := os.Create(*out)
		if err != nil {
			log.Fatal(err)
		}
		dst = file
	}
	if err := writeSchema(dst, index.Version, *only == "", definitions); err != nil {
		log.Fatal(err)
	}
	if dst != os.Stdout {
		if err := dst.Close(); err != nil {
			log.Fatal(err)
		}
	}
}

// Keep each declaration on a single line so API updates are easy to diff.
func writeSchema(dst io.Writer, version string, complete bool, definitions []schema.Definition) error {
	out := bufio.NewWriter(dst)
	encodedVersion, err := json.Marshal(version)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(out, "{\n  \"version\": %s,\n  \"complete\": %t,\n  \"definitions\": [\n", encodedVersion, complete); err != nil {
		return err
	}
	for i, def := range definitions {
		data, err := json.Marshal(def)
		if err != nil {
			return err
		}
		suffix := ","
		if i == len(definitions)-1 {
			suffix = ""
		}
		if _, err := fmt.Fprintf(out, "    %s%s\n", data, suffix); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprint(out, "  ]\n}\n"); err != nil {
		return err
	}
	return out.Flush()
}

func readDefinition(root, kind string, entry inventory.Entry, override schema.Override, typeNames map[string]bool) (schema.Definition, error) {
	expectedPath := "/bots/api/" + kind + "s/" + strings.ToLower(entry.Name) + ".md"
	relative := filepath.FromSlash(strings.TrimPrefix(entry.Path, "/"))
	if entry.Path != expectedPath || !filepath.IsLocal(relative) {
		return schema.Definition{}, fmt.Errorf("invalid inventory path")
	}
	raw, err := os.ReadFile(filepath.Join(root, relative))
	if err != nil {
		return schema.Definition{}, err
	}
	def, err := schema.Parse(entry.Name, kind, raw, override)
	if err != nil {
		return schema.Definition{}, err
	}
	if err := validateReferences(references(def), typeNames); err != nil {
		return schema.Definition{}, err
	}
	def.SHA256 = fmt.Sprintf("%x", sha256.Sum256(raw))
	return def, nil
}

func validateReferences(refs []schema.TypeRef, typeNames map[string]bool) error {
	for _, ref := range refs {
		if ref.Name != "" && !typeNames[ref.Name] {
			return fmt.Errorf("type %s is missing from inventory", ref.Name)
		}
		if err := validateReferences(ref.Variants, typeNames); err != nil {
			return err
		}
	}
	return nil
}

func references(def schema.Definition) []schema.TypeRef {
	refs := append([]schema.TypeRef(nil), def.Returns...)
	refs = append(refs, def.Variants...)
	for _, field := range def.Fields {
		refs = append(refs, field.Types...)
	}
	return refs
}

func overrideNames(overrides map[string]schema.Override) map[string]bool {
	out := make(map[string]bool, len(overrides))
	for name := range overrides {
		out[name] = true
	}
	return out
}

func readJSON(path string, value any) {
	f, err := os.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	d := json.NewDecoder(f)
	d.DisallowUnknownFields()
	if err := d.Decode(value); err != nil {
		log.Fatal(fmt.Errorf("%s: %w", path, err))
	}
}
