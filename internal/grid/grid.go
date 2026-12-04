// Package grid provides a small 2D character grid shared across days.
package grid

import "strings"

// Point is a (row, col) position in a Grid.
type Point struct{ R, C int }

// Add returns p offset by q.
func (p Point) Add(q Point) Point { return Point{p.R + q.R, p.C + q.C} }

// Common direction offsets.
var (
	Up    = Point{-1, 0}
	Down  = Point{1, 0}
	Left  = Point{0, -1}
	Right = Point{0, 1}

	Dirs4 = []Point{Up, Right, Down, Left}
	Dirs8 = []Point{Up, {-1, 1}, Right, {1, 1}, Down, {1, -1}, Left, {-1, -1}}
)

// Grid is a rectangular (or ragged) grid of bytes, indexed [row][col].
type Grid [][]byte

// Parse splits input into lines (ignoring surrounding blank lines and \r).
func Parse(input string) Grid {
	input = strings.TrimSpace(strings.ReplaceAll(input, "\r\n", "\n"))
	if input == "" {
		return Grid{}
	}
	lines := strings.Split(input, "\n")
	g := make(Grid, len(lines))
	for i, l := range lines {
		g[i] = []byte(l)
	}
	return g
}

// Height returns the number of rows.
func (g Grid) Height() int { return len(g) }

// Width returns the length of the first row (0 for an empty grid).
func (g Grid) Width() int {
	if len(g) == 0 {
		return 0
	}
	return len(g[0])
}

// InBounds reports whether p lies within the grid.
func (g Grid) InBounds(p Point) bool {
	return p.R >= 0 && p.R < len(g) && p.C >= 0 && p.C < len(g[p.R])
}

// At returns the byte at p, or 0 if p is out of bounds.
func (g Grid) At(p Point) byte {
	if !g.InBounds(p) {
		return 0
	}
	return g[p.R][p.C]
}

// Set writes b at p; out-of-bounds points are ignored.
func (g Grid) Set(p Point, b byte) {
	if g.InBounds(p) {
		g[p.R][p.C] = b
	}
}

// Find returns the first point (row-major) holding b.
func (g Grid) Find(b byte) (Point, bool) {
	for r, row := range g {
		for c, v := range row {
			if v == b {
				return Point{r, c}, true
			}
		}
	}
	return Point{}, false
}

// FindAll returns every point (row-major) holding b.
func (g Grid) FindAll(b byte) []Point {
	var out []Point
	for r, row := range g {
		for c, v := range row {
			if v == b {
				out = append(out, Point{r, c})
			}
		}
	}
	return out
}

// Count returns how many cells hold b.
func (g Grid) Count(b byte) int { return len(g.FindAll(b)) }

// Neighbors returns the in-bounds points adjacent to p for the given offsets
// (use Dirs4 or Dirs8).
func (g Grid) Neighbors(p Point, dirs []Point) []Point {
	out := make([]Point, 0, len(dirs))
	for _, d := range dirs {
		if q := p.Add(d); g.InBounds(q) {
			out = append(out, q)
		}
	}
	return out
}

// Clone returns a deep copy of g.
func (g Grid) Clone() Grid {
	out := make(Grid, len(g))
	for i, row := range g {
		out[i] = append([]byte(nil), row...)
	}
	return out
}

// String renders the grid back to text (no trailing newline).
func (g Grid) String() string {
	rows := make([]string, len(g))
	for i, row := range g {
		rows[i] = string(row)
	}
	return strings.Join(rows, "\n")
}
