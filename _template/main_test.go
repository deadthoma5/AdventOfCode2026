package main

import (
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/deadthoma5/aocd-go"
)

func sample(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile("testdata/sample.txt")
	if err != nil {
		t.Fatal(err)
	}
	// aocd.Input strips trailing newlines, so do the same here.
	return strings.TrimRight(string(b), "\n")
}

func TestPart1Sample(t *testing.T) {
	if got, want := Part1(sample(t)), 0; got != want {
		t.Errorf("Part1 = %d, want %d", got, want)
	}
}

func TestPart2Sample(t *testing.T) {
	if got, want := Part2(sample(t)), 0; got != want {
		t.Errorf("Part2 = %d, want %d", got, want)
	}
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
		got  int
	}{
		{"part1", aocd.PartA, Part1(input)},
		{"part2", aocd.PartB, Part2(input)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want, err := aocd.Answer(year, day, tc.part)
			if err != nil {
				t.Skipf("no accepted answer yet: %v", err)
			}
			if got := strconv.Itoa(tc.got); got != want {
				t.Errorf("got %s, want %s", got, want)
			}
		})
	}
}
