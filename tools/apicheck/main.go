// Command apicheck compares two SDK source directories.
package main

import (
	"bytes"
	"fmt"
	"go/importer"
	"go/token"
	"go/types"
	"golang.org/x/exp/apidiff"
	"io"
	"log"
	"os"
	"os/exec"
	"slices"
	"strings"
)

func load(dir string) map[string]*types.Package {
	cmd := exec.Command("go", "list", "-buildvcs=false", "-deps", "-export", "-f", `{{.ImportPath}}|{{.Export}}|{{if not .DepOnly}}{{.Name}}{{end}}`, "./...")
	cmd.Dir = dir
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		log.Fatal(err)
	}
	files := map[string]string{}
	packages := map[string]*types.Package{}
	imp := importer.ForCompiler(token.NewFileSet(), "gc", func(path string) (io.ReadCloser, error) { return os.Open(files[path]) })
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		p := strings.Split(line, "|")
		files[p[0]] = p[1]
		if p[2] == "" || p[2] == "main" || strings.Contains(p[0], "/internal/") || strings.Contains(p[0], "/examples/") {
			continue
		}
		pkg, err := imp.Import(p[0])
		if err != nil {
			log.Fatal(err)
		}
		packages[p[0]] = pkg
	}
	if len(packages) == 0 {
		log.Fatal("no public packages")
	}
	return packages
}

func main() {
	if len(os.Args) != 3 {
		log.Fatal("usage: apicheck OLD_DIR NEW_DIR")
	}
	old, next := load(os.Args[1]), load(os.Args[2])
	var names []string
	for name := range old {
		names = append(names, name)
	}
	slices.Sort(names)
	var report bytes.Buffer
	for _, name := range names {
		if next[name] == nil {
			fmt.Fprintln(&report, "removed package", name)
			continue
		}
		var changes bytes.Buffer
		r := apidiff.Changes(old[name], next[name])
		if err := r.TextIncompatible(&changes, false); err != nil {
			log.Fatal(err)
		}
		if changes.Len() > 0 {
			fmt.Fprintln(&report, name)
			report.Write(changes.Bytes())
		}
	}
	if report.Len() > 0 {
		fmt.Print(report.String())
		os.Exit(1)
	}
}
