package schema

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

var discriminatorLiteral = regexp.MustCompile(`\b(?:must be|always) [*"“]([a-z0-9_]+)[*"”]`)

func parseFields(lines []string, method bool) ([]Field, bool, error) {
	header := []string{"Field", "Type", "Description"}
	if method {
		header = []string{"Parameter", "Type", "Required", "Description"}
	}
	for i, line := range lines {
		if !slices.Equal(tableCells(line), header) {
			continue
		}
		if i+1 >= len(lines) || !isSeparator(lines[i+1]) {
			return nil, false, fmt.Errorf("field table lacks separator")
		}
		var fields []Field
		seen := map[string]bool{}
		for j := i + 2; j < len(lines); j++ {
			line := strings.TrimSpace(lines[j])
			if !strings.HasPrefix(line, "|") {
				break
			}
			for !strings.HasSuffix(line, "|") {
				j++
				if j >= len(lines) || strings.TrimSpace(lines[j]) == "" || strings.HasPrefix(strings.TrimSpace(lines[j]), "|") {
					return nil, false, fmt.Errorf("unterminated field table row")
				}
				line += " " + strings.TrimSpace(lines[j])
			}
			row := tableCells(line)
			if len(row) != len(header) || !jsonName.MatchString(row[0]) {
				return nil, false, fmt.Errorf("invalid field row %q", line)
			}
			if seen[row[0]] {
				return nil, false, fmt.Errorf("duplicate field %s", row[0])
			}
			seen[row[0]] = true
			field := Field{Name: row[0], Optional: strings.HasPrefix(row[2], "*Optional*")}
			if !method && (field.Name == "type" || field.Name == "status" || field.Name == "source") {
				if match := discriminatorLiteral.FindStringSubmatch(row[2]); len(match) == 2 {
					field.Literal = match[1]
				}
			}
			if method {
				switch row[2] {
				case "Yes":
					field.Optional = false
				case "Optional":
					field.Optional = true
				default:
					return nil, false, fmt.Errorf("%s: unknown requirement %q", row[0], row[2])
				}
			}
			var err error
			field.Types, err = parseTypes(row[1])
			if err != nil {
				return nil, false, fmt.Errorf("%s: %w", row[0], err)
			}
			fields = append(fields, field)
		}
		if len(fields) == 0 {
			return nil, false, fmt.Errorf("empty field table")
		}
		return fields, true, nil
	}
	return nil, false, nil
}

func tableCells(line string) []string {
	line = strings.TrimSpace(line)
	if len(line) < 2 || line[0] != '|' || line[len(line)-1] != '|' {
		return nil
	}
	var result []string
	var cell strings.Builder
	escaped := false
	for _, ch := range line[1 : len(line)-1] {
		switch {
		case ch == '|' && !escaped:
			result = append(result, strings.TrimSpace(cell.String()))
			cell.Reset()
		default:
			cell.WriteRune(ch)
		}
		escaped = ch == '\\' && !escaped
	}
	return append(result, strings.TrimSpace(cell.String()))
}

func isSeparator(line string) bool {
	cells := tableCells(line)
	if len(cells) == 0 {
		return false
	}
	for _, cell := range cells {
		if !strings.Contains(cell, "-") || strings.Trim(cell, "-: ") != "" {
			return false
		}
	}
	return true
}
