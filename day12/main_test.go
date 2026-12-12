package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/deadthoma5/aocd-go"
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

func TestSample(t *testing.T) {
	input := sample(t, "sample1.txt")
	for _, tc := range []struct{ expansions, want int }{
		{0, 40},
		{1, 222},
		{2, 1168},
		{3, 6006},
		{8, 19472200},
	} {
		t.Run(fmt.Sprint(tc.expansions), func(t *testing.T) {
			if got := solve(input, tc.expansions); got != tc.want {
				t.Errorf("got %d, want %d", got, tc.want)
			}
		})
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
		got  string
	}{
		{"part1", aocd.PartA, fmt.Sprint(Part1(input))},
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
