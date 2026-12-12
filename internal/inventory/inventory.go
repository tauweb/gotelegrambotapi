// Package inventory extracts the public Bot API surface from Telegram's indexes.
package inventory

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

type Source struct {
	URL    string `json:"url"`
	SHA256 string `json:"sha256"`
}

type Entry struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

type Inventory struct {
	Version string   `json:"version"`
	Sources []Source `json:"sources"`
	Methods []Entry  `json:"methods"`
	Types   []Entry  `json:"types"`
}

var (
	releaseHeading = regexp.MustCompile(`(?m)^\*\*Bot API ([0-9]+\.[0-9]+(?:\.[0-9]+)?)\*\*\r?$`)
	catalogLink    = regexp.MustCompile(`^- \[([A-Za-z][A-Za-z0-9]*)\]\((/bots/api/(methods|types)/([a-z0-9]+)\.md)\)`)
)

// Parse checks that both catalogs have the expected format and that the
// changelog currently documents the requested API release.
func Parse(version string, methods, types, rich, changelog []byte) (Inventory, error) {
	release := releaseHeading.FindSubmatch(changelog)
	if len(release) != 2 || string(release[1]) != version {
		return Inventory{}, fmt.Errorf("changelog does not identify %s as its latest Bot API release", version)
	}
	if len(bytes.TrimSpace(rich)) == 0 {
		return Inventory{}, fmt.Errorf("rich messages index is missing")
	}
	methodItems, err := entries(bytes.Join([][]byte{methods, rich}, []byte("\n")), "methods")
	if err != nil {
		return Inventory{}, err
	}
	typeItems, err := entries(bytes.Join([][]byte{types, rich}, []byte("\n")), "types")
	if err != nil {
		return Inventory{}, err
	}
	return Inventory{
		Version: version,
		Sources: []Source{
			source("https://core.telegram.org/bots/api.md", methods),
			source("https://core.telegram.org/bots/api/types.md", types),
			source("https://core.telegram.org/bots/api/rich-messages.md", rich),
			source("https://core.telegram.org/bots/api-changelog.md", changelog),
		},
		Methods: methodItems,
		Types:   typeItems,
	}, nil
}

func source(url string, data []byte) Source {
	return Source{URL: url, SHA256: fmt.Sprintf("%x", sha256.Sum256(data))}
}

func entries(data []byte, kind string) ([]Entry, error) {
	prefix := "/bots/api/" + kind + "/"
	var result []Entry
	seen := make(map[string]bool)
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for lineNo := 1; scanner.Scan(); lineNo++ {
		line := strings.TrimSpace(scanner.Text())
		// Only primary list links define entries; incidental references occur
		// throughout the index and must not be mistaken for declarations.
		if !strings.HasPrefix(line, "- [") {
			continue
		}
		_, link, ok := strings.Cut(line, "](")
		if !ok || !strings.HasPrefix(link, prefix) {
			continue
		}
		match := catalogLink.FindStringSubmatch(line)
		if len(match) != 5 || match[3] != kind || strings.ToLower(match[1]) != match[4] {
			return nil, fmt.Errorf("%s:%d: malformed declaration link", kind, lineNo)
		}
		if seen[match[4]] {
			return nil, fmt.Errorf("%s:%d: duplicate declaration %s", kind, lineNo, match[1])
		}
		seen[match[4]] = true
		result = append(result, Entry{Name: match[1], Path: match[2]})
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(result) == 0 {
		return nil, fmt.Errorf("no %s found in catalog", kind)
	}
	slices.SortFunc(result, func(a, b Entry) int { return strings.Compare(a.Name, b.Name) })
	return result, nil
}
