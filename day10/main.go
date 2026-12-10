package main

import (
	"container/heap"
	"flag"
	"fmt"
	"log"
	"math/bits"
	"strings"

	"github.com/deadthoma5/aocd-go"

	"github.com/deadthoma5/AdventOfCode2026/internal/graph"
	"github.com/deadthoma5/AdventOfCode2026/internal/grid"
	"github.com/deadthoma5/AdventOfCode2026/internal/parse"
)

const inf = 1 << 30

func Part1(input string) int {
	product := 1
	for _, block := range parse.Blocks(input) {
		product *= solveRegion(grid.Parse(strings.Join(block, "\n")))
	}
	return product
}

func solveRegion(g grid.Grid) int {
	w := g.Width()
	id := func(p grid.Point) int { return p.R*w + p.C }

	gr := graph.Graph{}
	for r := range g {
		for c := range g[r] {
			p := grid.Point{R: r, C: c}
			if g.At(p) == '#' {
				continue
			}
			for _, d := range []grid.Point{grid.Right, grid.Down} {
				if q := p.Add(d); g.At(q) != 0 && g.At(q) != '#' {
					gr.AddEdge(id(p), id(q))
				}
			}
		}
	}

	robots, shelters := g.FindAll('@'), g.FindAll('S')
	cost := make([][]int, len(robots))
	for i, rb := range robots {
		dist := gr.Distances(id(rb))
		cost[i] = make([]int, len(shelters))
		for j, s := range shelters {
			d, ok := dist[id(s)]
			if !ok {
				d = inf
			}
			cost[i][j] = d
		}
	}
	return minAssignment(cost)
}

func minAssignment(cost [][]int) int {
	n, m := len(cost), len(cost[0])
	dp := make([]int, 1<<m)
	for i := range dp {
		dp[i] = inf
	}
	dp[0] = 0
	for mask := 0; mask < 1<<m; mask++ {
		i := bits.OnesCount(uint(mask))
		if dp[mask] == inf || i >= n {
			continue
		}
		for j := 0; j < m; j++ {
			if mask&(1<<j) != 0 {
				continue
			}
			nm := mask | 1<<j
			dp[nm] = min(dp[nm], dp[mask]+cost[i][j])
		}
	}
	best := inf
	for mask := range dp {
		if bits.OnesCount(uint(mask)) == n {
			best = min(best, dp[mask])
		}
	}
	return best
}

type node struct {
	pos  []uint16
	g, f int
}

type pq []node

func (q pq) Len() int           { return len(q) }
func (q pq) Less(i, j int) bool { return q[i].f < q[j].f }
func (q pq) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *pq) Push(x any)        { *q = append(*q, x.(node)) }
func (q *pq) Pop() any {
	old := *q
	n := old[len(old)-1]
	*q = old[:len(old)-1]
	return n
}

func key(pos []uint16) string {
	b := make([]byte, 2*len(pos))
	for i, p := range pos {
		b[2*i], b[2*i+1] = byte(p), byte(p>>8)
	}
	return string(b)
}

func solveRegionBroadcast(g grid.Grid) int {
	w := g.Width()
	id := func(p grid.Point) int { return p.R*w + p.C }
	open := func(p grid.Point) bool { b := g.At(p); return b != 0 && b != '#' }

	next := make([][4]uint16, w*g.Height())
	for r := range g {
		for c := range g[r] {
			p := grid.Point{R: r, C: c}
			if !open(p) {
				continue
			}
			for d, dir := range grid.Dirs4 {
				if q := p.Add(dir); open(q) {
					next[id(p)][d] = uint16(id(q))
				} else {
					next[id(p)][d] = uint16(id(p))
				}
			}
		}
	}

	robots, shelters := g.FindAll('@'), g.FindAll('S')

	dist := make([]int, len(next))
	for i := range dist {
		dist[i] = inf
	}
	var queue []uint16
	for _, s := range shelters {
		dist[id(s)] = 0
		queue = append(queue, uint16(id(s)))
	}
	for len(queue) > 0 {
		t := queue[0]
		queue = queue[1:]
		for _, n := range next[t] {
			if dist[n] == inf {
				dist[n] = dist[t] + 1
				queue = append(queue, n)
			}
		}
	}

	h := func(pos []uint16) int {
		m := 0
		for _, p := range pos {
			m = max(m, dist[p])
		}
		return m
	}

	start := make([]uint16, len(robots))
	for i, rb := range robots {
		start[i] = uint16(id(rb))
	}

	best := map[string]int{key(start): 0}
	open2 := &pq{{pos: start, g: 0, f: h(start)}}
	for open2.Len() > 0 {
		n := heap.Pop(open2).(node)
		if n.g > best[key(n.pos)] {
			continue
		}
		if h(n.pos) == 0 {
			return n.g
		}
		for d := 0; d < 4; d++ {
			t := make([]uint16, len(n.pos))
			for i, p := range n.pos {
				t[i] = next[p][d]
			}
			k := key(t)
			if old, ok := best[k]; ok && old <= n.g+1 {
				continue
			}
			best[k] = n.g + 1
			heap.Push(open2, node{pos: t, g: n.g + 1, f: n.g + 1 + h(t)})
		}
	}
	return -1
}

func Part2(input string) int {
	product := 1
	for _, block := range parse.Blocks(input) {
		product *= solveRegionBroadcast(grid.Parse(strings.Join(block, "\n")))
	}
	return product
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
