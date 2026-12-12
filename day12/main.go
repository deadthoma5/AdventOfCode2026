package main

import (
	"container/heap"
	"flag"
	"fmt"
	"log"
	"math"
	"strings"

	"github.com/deadthoma5/AdventOfCode2026/internal/grid"
	"github.com/deadthoma5/AdventOfCode2026/internal/parse"
	"github.com/deadthoma5/aocd-go"
)

const (
	doorN = iota
	doorE
	doorS
	doorW
	left
	right
	nodes
)

const inf = math.MaxInt / 4

type table [nodes][nodes]int

type room struct {
	names []string
	walls grid.Grid
}

func parseRooms(input string) map[byte]room {
	rooms := map[byte]room{}
	var name byte
	var pending [][]string
	for _, b := range parse.Blocks(input) {
		if strings.HasPrefix(b[0], "Room ") {
			name = b[0][strings.IndexByte(b[0], '"')+1]
			pending = nil
			continue
		}
		pending = append(pending, b)
		if len(pending) == 2 {
			rooms[name] = room{
				names: pending[0],
				walls: grid.Parse(strings.Join(pending[1], "\n")),
			}
		}
	}
	return rooms
}

func baseTable(walls grid.Grid) table {
	h, w := walls.Height(), walls.Width()
	var cells [nodes][]grid.Point
	cells[doorN] = []grid.Point{{R: 0, C: w / 2}}
	cells[doorE] = []grid.Point{{R: h / 2, C: w - 1}}
	cells[doorS] = []grid.Point{{R: h - 1, C: w / 2}}
	cells[doorW] = []grid.Point{{R: h / 2, C: 0}}
	for r := 0; r < h; r++ {
		cells[left] = append(cells[left], grid.Point{R: r, C: 0})
		cells[right] = append(cells[right], grid.Point{R: r, C: w - 1})
	}
	for n := range cells {
		var open []grid.Point
		for _, p := range cells[n] {
			if walls.At(p) == '.' {
				open = append(open, p)
			}
		}
		cells[n] = open
	}

	var t table
	for s := 0; s < nodes; s++ {
		dist := map[grid.Point]int{}
		queue := append([]grid.Point(nil), cells[s]...)
		for _, p := range queue {
			dist[p] = 0
		}
		for len(queue) > 0 {
			p := queue[0]
			queue = queue[1:]
			for _, q := range walls.Neighbors(p, grid.Dirs4) {
				if _, seen := dist[q]; !seen && walls.At(q) == '.' {
					dist[q] = dist[p] + 1
					queue = append(queue, q)
				}
			}
		}
		for d := 0; d < nodes; d++ {
			t[s][d] = inf
			for _, p := range cells[d] {
				if v, ok := dist[p]; ok && v < t[s][d] {
					t[s][d] = v
				}
			}
		}
	}
	return t
}

type edge struct{ to, w int }

type item struct{ node, dist int }

type minHeap []item

func (h minHeap) Len() int           { return len(h) }
func (h minHeap) Less(i, j int) bool { return h[i].dist < h[j].dist }
func (h minHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *minHeap) Push(x any)        { *h = append(*h, x.(item)) }
func (h *minHeap) Pop() any {
	old := *h
	x := old[len(old)-1]
	*h = old[:len(old)-1]
	return x
}

func dijkstra(adj [][]edge, src int) []int {
	dist := make([]int, len(adj))
	for i := range dist {
		dist[i] = inf
	}
	dist[src] = 0
	h := &minHeap{{src, 0}}
	for h.Len() > 0 {
		it := heap.Pop(h).(item)
		if it.dist > dist[it.node] {
			continue
		}
		for _, e := range adj[it.node] {
			if nd := it.dist + e.w; nd < dist[e.to] {
				dist[e.to] = nd
				heap.Push(h, item{e.to, nd})
			}
		}
	}
	return dist
}

func expand(names []string, child map[byte]table) table {
	n := len(names)
	mid := n / 2
	id := func(r, c, d int) int { return (r*n+c)*4 + d }
	nodeL, nodeR := n*n*4, n*n*4+1
	adj := make([][]edge, n*n*4+2)
	link := func(a, b, w int) {
		adj[a] = append(adj[a], edge{b, w})
		adj[b] = append(adj[b], edge{a, w})
	}
	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			t := child[names[r][c]]
			for a := 0; a < 4; a++ {
				for b := a + 1; b < 4; b++ {
					if t[a][b] < inf {
						link(id(r, c, a), id(r, c, b), t[a][b])
					}
				}
				if c == 0 && t[left][a] < inf {
					link(nodeL, id(r, c, a), t[left][a])
				}
				if c == n-1 && t[right][a] < inf {
					link(nodeR, id(r, c, a), t[right][a])
				}
			}
			if c+1 < n {
				link(id(r, c, doorE), id(r, c+1, doorW), 1)
			}
			if r+1 < n {
				link(id(r, c, doorS), id(r+1, c, doorN), 1)
			}
		}
	}

	ports := [nodes]int{
		doorN: id(0, mid, doorN),
		doorE: id(mid, n-1, doorE),
		doorS: id(n-1, mid, doorS),
		doorW: id(mid, 0, doorW),
		left:  nodeL,
		right: nodeR,
	}
	var t table
	for s := 0; s < nodes; s++ {
		dist := dijkstra(adj, ports[s])
		for d := 0; d < nodes; d++ {
			t[s][d] = dist[ports[d]]
		}
	}
	return t
}

func solve(input string, expansions int) int {
	rooms := parseRooms(input)
	tables := map[byte]table{}
	for name, r := range rooms {
		tables[name] = baseTable(r.walls)
	}
	for level := 0; level <= expansions; level++ {
		next := map[byte]table{}
		for name, r := range rooms {
			next[name] = expand(r.names, tables)
		}
		tables = next
	}
	return tables['T'][left][right]
}

func Part1(input string) int {
	return solve(input, 8)
}

func main() {
	submit := flag.Int("submit", 0, "submit the answer for part 1")
	flag.Parse()

	year, day := aocd.MustHere()
	input, err := aocd.Input(year, day)
	if err != nil {
		log.Fatal(err)
	}

	a := Part1(input)
	fmt.Println("part 1:", a)

	if *submit != 0 {
		res, err := aocd.Submit(year, day, aocd.PartA, a)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(res)
	}
}
