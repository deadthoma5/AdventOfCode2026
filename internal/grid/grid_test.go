package grid

import (
	"os"
	"testing"
)

func load(t *testing.T) Grid {
	t.Helper()
	b, err := os.ReadFile("testdata/sample.txt")
	if err != nil {
		t.Fatal(err)
	}
	return Parse(string(b))
}

func TestParse(t *testing.T) {
	g := load(t)
	if g.Height() != 5 || g.Width() != 5 {
		t.Fatalf("got %dx%d, want 5x5", g.Height(), g.Width())
	}
	if got := g.At(Point{0, 0}); got != '#' {
		t.Errorf("At(0,0) = %q", got)
	}
	if got := g.At(Point{-1, 0}); got != 0 {
		t.Errorf("out-of-bounds At = %q, want 0", got)
	}
}

func TestFindCount(t *testing.T) {
	g := load(t)
	if n := g.Count('#'); n != 9 {
		t.Errorf("Count(#) = %d, want 9", n)
	}
	if p, ok := g.Find('#'); !ok || p != (Point{0, 0}) {
		t.Errorf("Find = %v, %v", p, ok)
	}
	if _, ok := g.Find('X'); ok {
		t.Error("Find(X) should fail")
	}
}

func TestNeighbors(t *testing.T) {
	g := load(t)
	if n := len(g.Neighbors(Point{0, 0}, Dirs4)); n != 2 {
		t.Errorf("corner Dirs4 = %d, want 2", n)
	}
	if n := len(g.Neighbors(Point{2, 2}, Dirs8)); n != 8 {
		t.Errorf("center Dirs8 = %d, want 8", n)
	}
}

func TestCloneString(t *testing.T) {
	g := load(t)
	c := g.Clone()
	c.Set(Point{0, 0}, '.')
	if g.At(Point{0, 0}) != '#' {
		t.Error("Clone shares memory")
	}
	if g.String() != "#.#.#\n.....\n#.#.#\n.....\n#.#.#" {
		t.Errorf("String = %q", g.String())
	}
}
