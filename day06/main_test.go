package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/deadthoma5/aocd-go"

	"github.com/deadthoma5/AdventOfCode2026/internal/graph"
)

func sample(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	// aocd.Input strips trailing newlines, so do the same here.
	return strings.TrimRight(string(b), "\n")
}

// checkLines runs fn on each line of testdata/<file> and compares the results
// with want, in line order.
func checkLines[T comparable](t *testing.T, file string, fn func(string) T, want []T) {
	t.Helper()
	text := sample(t, file)
	if text == "" {
		t.Fatalf("testdata/%s is empty: paste the puzzle examples", file)
	}
	lines := strings.Split(text, "\n")
	if len(lines) != len(want) {
		t.Fatalf("%s has %d lines, want %d", file, len(lines), len(want))
	}
	for i, line := range lines {
		t.Run(fmt.Sprintf("line%d", i+1), func(t *testing.T) {
			if got := fn(line); got != want[i] {
				t.Errorf("got %v for %q, want %v", got, line, want[i])
			}
		})
	}
}

// checkBlocks splits testdata/<file> into blocks separated by blank lines
// (e.g. several grids), runs fn on each block and compares the results with
// want, in block order.
func checkBlocks[T comparable](t *testing.T, file string, fn func(string) T, want []T) {
	t.Helper()
	text := sample(t, file)
	if text == "" {
		t.Fatalf("testdata/%s is empty: paste the puzzle examples", file)
	}
	var blocks []string
	for _, b := range strings.Split(text, "\n\n") {
		if b = strings.Trim(b, "\n"); b != "" {
			blocks = append(blocks, b)
		}
	}
	if len(blocks) != len(want) {
		t.Fatalf("%s has %d blocks, want %d", file, len(blocks), len(want))
	}
	for i, block := range blocks {
		t.Run(fmt.Sprintf("block%d", i+1), func(t *testing.T) {
			if got := fn(block); got != want[i] {
				t.Errorf("got %v, want %v\n%s", got, want[i], block)
			}
		})
	}
}

func TestPart1Sample(t *testing.T) {
	checkBlocks(t, "sample1.txt", Part1, []int{6})
}

func TestPart2Sample(t *testing.T) {
	// The example uses different anchors and asks about light 7.
	anchors := [3]graph.Point{{X: 11, Y: 20}, {X: 10, Y: 22}, {X: 12, Y: 20}}
	place7 := func(input string) string { return place(input, anchors, 7) }
	checkBlocks(t, "sample2.txt", place7, []string{"12,22"})
}

// Checks your solution against the answers aocd has recorded as accepted.
// Skipped while a part is unsolved or if the input can't be loaded.
func TestRealAnswers(t *testing.T) {
	year, day := aocd.MustHere()
	input, err := aocd.Input(year, day)
	if err != nil {
		t.Skipf("no input: %v", err)
	}
	for _, tc := range []struct {
		name string
		part aocd.Part
		got  string
	}{
		{"part1", aocd.PartA, strconv.Itoa(Part1(input))},
		{"part2", aocd.PartB, Part2(input)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want, err := aocd.Answer(year, day, tc.part)
			if err != nil {
				t.Skipf("no accepted answer yet: %v", err)
			}
			if tc.got != want {
				t.Errorf("got %s, want %s", tc.got, want)
			}
		})
	}
}
