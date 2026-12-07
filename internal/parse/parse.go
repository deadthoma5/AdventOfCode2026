// Package parse splits puzzle input into lines, blocks of lines, and
// whitespace-delimited fields.
package parse

import "strings"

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
