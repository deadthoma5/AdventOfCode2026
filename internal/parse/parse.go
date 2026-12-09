// Package parse splits puzzle input into lines, blocks of lines,
// whitespace-delimited fields, and "Key: value" pairs.
package parse

import (
	"fmt"
	"strings"
)

// Lines splits input into lines, dropping any \r and leading/trailing blank
// lines. Blank lines in the middle are kept as empty strings.
func Lines(input string) []string {
	input = strings.Trim(strings.ReplaceAll(input, "\r\n", "\n"), "\n")
	if input == "" {
		return nil
	}
	return strings.Split(input, "\n")
}

// Blocks splits input into blocks of lines separated by one or more blank
// lines. Leading and trailing blank lines are ignored, and every returned
// block is non-empty. A single-block input returns one block.
func Blocks(input string) [][]string {
	var blocks [][]string
	var cur []string
	for _, line := range strings.Split(strings.ReplaceAll(input, "\r\n", "\n"), "\n") {
		if line == "" {
			if cur != nil {
				blocks = append(blocks, cur)
				cur = nil
			}
			continue
		}
		cur = append(cur, line)
	}
	if cur != nil {
		blocks = append(blocks, cur)
	}
	return blocks
}

// Fields splits input into lines (see Lines) and then splits each line into
// whitespace-delimited chunks. Blank inner lines yield empty slices.
func Fields(input string) [][]string {
	lines := Lines(input)
	if lines == nil {
		return nil
	}
	out := make([][]string, len(lines))
	for i, l := range lines {
		out[i] = strings.Fields(l)
	}
	return out
}

// KeyValues parses lines of the form "Key: value" into a map, splitting each
// line at its first colon and trimming spaces around key and value. Blank
// lines are skipped. A line without a colon, an empty key, or a repeated key
// is an error.
func KeyValues(input string) (map[string]string, error) {
	out := map[string]string{}
	for _, line := range Lines(input) {
		if strings.TrimSpace(line) == "" {
			continue
		}
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			return nil, fmt.Errorf("no colon in line %q", line)
		}
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		if k == "" {
			return nil, fmt.Errorf("empty key in line %q", line)
		}
		if _, dup := out[k]; dup {
			return nil, fmt.Errorf("duplicate key %q", k)
		}
		out[k] = v
	}
	return out, nil
}
