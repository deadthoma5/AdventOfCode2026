package main

import (
	"flag"
	"fmt"
	"log"
	"math/bits"
	"strings"

	"github.com/deadthoma5/aocd-go"

	"github.com/deadthoma5/AdventOfCode2026/internal/grid"
)

const (
	shapes = "|-F7LJ"
	all    = 1<<len(shapes) - 1
)

var (
	dirs = [4]grid.Point{grid.Up, grid.Down, grid.Left, grid.Right}
	conn = [6][4]bool{
		{true, true, false, false},
		{false, false, true, true},
		{false, true, false, true},
		{false, true, true, false},
		{true, false, false, true},
		{true, false, true, false},
	}
	cost     = [6]int{2, 3, 5, 7, 11, 13}
	connects = func() (m [4]uint8) {
		for s := range conn {
			for d, ok := range conn[s] {
				if ok {
					m[d] |= 1 << s
				}
			}
		}
		return
	}()
)

func parseCandidates(input string) [][]uint8 {
	g := grid.Parse(input)
	candidate := make([][]uint8, len(g))
	for r := range candidate {
		candidate[r] = make([]uint8, len(g[r]))
		for c := range candidate[r] {
			switch ch := g[r][c]; ch {
			case '#':
			case '.':
				candidate[r][c] = all
			default:
				i := strings.IndexByte(shapes, ch)
				if i < 0 {
					panic(fmt.Sprintf("unexpected tile %q at row %d, col %d", ch, r, c))
				}
				candidate[r][c] = 1 << i
			}
		}
	}
	return candidate
}

func inBounds(candidate [][]uint8, p grid.Point) bool {
	return p.R >= 0 && p.R < len(candidate) && p.C >= 0 && p.C < len(candidate[p.R])
}

func fits(candidate [][]uint8, p grid.Point, s int) bool {
	for d, dir := range dirs {
		want := conn[s][d]
		q := p.Add(dir)
		if !inBounds(candidate, q) || candidate[q.R][q.C] == 0 {
			if want {
				return false
			}
			continue
		}
		nb := candidate[q.R][q.C]
		back := connects[d^1]
		canConnect := nb&back != 0
		canSkip := nb&^back&all != 0
		if want && !canConnect || !want && !canSkip {
			return false
		}
	}
	return true
}

func propagate(candidate [][]uint8) (grid.Point, bool) {
	for changed := true; changed; {
		changed = false
		for r := range candidate {
			for c := range candidate[r] {
				p := grid.Point{R: r, C: c}
				for s := range shapes {
					if candidate[r][c]&(1<<s) != 0 && !fits(candidate, p, s) {
						candidate[r][c] &^= 1 << s
						if candidate[r][c] == 0 {
							return p, false
						}
						changed = true
					}
				}
			}
		}
	}
	return grid.Point{}, true
}

func decided(m uint8) bool {
	return m != 0 && m&(m-1) == 0
}

func printTime(candidate [][]uint8) int {
	total := 0
	for r := range candidate {
		for c, m := range candidate[r] {
			if decided(m) {
				total += cost[bits.TrailingZeros8(m)] * (1 + r + 1000*c)
			}
		}
	}
	return total
}

func hasSubloop(candidate [][]uint8, tiles int) bool {
	visited := make([][]bool, len(candidate))
	for r := range visited {
		visited[r] = make([]bool, len(candidate[r]))
	}
	for r := range candidate {
		for c, m := range candidate[r] {
			start := grid.Point{R: r, C: c}
			if !decided(m) || visited[r][c] {
				continue
			}
			visited[r][c] = true
			length, closed := 1, false
			for d0, ok := range conn[bits.TrailingZeros8(m)] {
				if !ok {
					continue
				}
				p, d := start, d0
				for {
					q := p.Add(dirs[d])
					if q == start {
						closed = true
						break
					}
					nm := candidate[q.R][q.C]
					if !decided(nm) || visited[q.R][q.C] {
						break
					}
					visited[q.R][q.C] = true
					length++
					back := d ^ 1
					for nd, ok := range conn[bits.TrailingZeros8(nm)] {
						if ok && nd != back {
							d = nd
						}
					}
					p = q
				}
			}
			if closed && length < tiles {
				return true
			}
		}
	}
	return false
}

func clone(candidate [][]uint8) [][]uint8 {
	out := make([][]uint8, len(candidate))
	for r := range candidate {
		out[r] = append([]uint8(nil), candidate[r]...)
	}
	return out
}

func solve(candidate [][]uint8, tiles int) [][]uint8 {
	if _, ok := propagate(candidate); !ok || hasSubloop(candidate, tiles) {
		return nil
	}
	var pick grid.Point
	best := 7
	for r := range candidate {
		for c, m := range candidate[r] {
			if n := bits.OnesCount8(m); n > 1 && n < best {
				pick, best = grid.Point{R: r, C: c}, n
			}
		}
	}
	if best == 7 {
		return candidate
	}
	for s := range shapes {
		if candidate[pick.R][pick.C]&(1<<s) == 0 {
			continue
		}
		next := clone(candidate)
		next[pick.R][pick.C] = 1 << s
		if res := solve(next, tiles); res != nil {
			return res
		}
	}
	return nil
}

func Part1(input string) int {
	candidate := parseCandidates(input)
	if p, ok := propagate(candidate); !ok {
		panic(fmt.Sprintf("no valid trace for row %d, col %d", p.R, p.C))
	}
	return printTime(candidate)
}

func Part2(input string) int {
	candidate := parseCandidates(input)
	tiles := 0
	for r := range candidate {
		for _, m := range candidate[r] {
			if m != 0 {
				tiles++
			}
		}
	}
	res := solve(candidate, tiles)
	if res == nil {
		panic("no way to form a single loop")
	}
	return printTime(res)
}

func main() {
	submit := flag.Int("submit", 0, "submit the answer for part 1 or 2")
	flag.Parse()

	year, day := aocd.MustHere()
	input, err := aocd.Input(year, day)
	if err != nil {
		log.Fatal(err)
	}

	a, b := Part1(input), Part2(input)
	fmt.Println("part 1:", a)
	fmt.Println("part 2:", b)

	if *submit != 0 {
		part, ans := aocd.PartA, any(a)
		if *submit == 2 {
			part, ans = aocd.PartB, any(b)
		}
		res, err := aocd.Submit(year, day, part, ans)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(res)
	}
}
