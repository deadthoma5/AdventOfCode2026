// Package graph provides a small undirected graph over int node IDs, shared
// across days.
package graph

import (
	"maps"
	"slices"
)

// Graph is an undirected adjacency list.
type Graph map[int][]int

// AddEdge connects a and b in both directions.
func (g Graph) AddEdge(a, b int) {
	g[a] = append(g[a], b)
	g[b] = append(g[b], a)
}

// Distances returns the fewest edges from start to every node reachable from
// it (including start itself, at distance 0), found with a BFS.
func (g Graph) Distances(start int) map[int]int {
	dist := map[int]int{start: 0}
	queue := []int{start}
	for len(queue) > 0 {
		v := queue[0]
		queue = queue[1:]
		for _, w := range g[v] {
			if _, seen := dist[w]; seen {
				continue
			}
			dist[w] = dist[v] + 1
			queue = append(queue, w)
		}
	}
	return dist
}

// Eccentricity returns the distance from start to the node farthest from it.
func (g Graph) Eccentricity(start int) int {
	far := 0
	for _, d := range g.Distances(start) {
		far = max(far, d)
	}
	return far
}

// Center returns the node with the smallest eccentricity. Ties go to the
// lowest ID so the result is deterministic. It returns 0 for an empty graph.
func (g Graph) Center() int {
	best, bestEcc := 0, -1
	for id := range g {
		e := g.Eccentricity(id)
		if bestEcc == -1 || e < bestEcc || (e == bestEcc && id < best) {
			best, bestEcc = id, e
		}
	}
	return best
}

// Point is an (X, Y) position on a square lattice.
type Point struct{ X, Y int }

// Layout assigns lattice coordinates to every node of a square grid graph, in
// an arbitrary orientation: the lowest-ID corner (a node with exactly two
// neighbours) is (0,0) and the lowest-ID adjacent corner is (side,0). The
// result is only correct up to rotation and reflection. It returns nil if the
// graph has no corners.
func (g Graph) Layout() map[int]Point {
	var corners []int
	for id, n := range g {
		if len(n) == 2 {
			corners = append(corners, id)
		}
	}
	if len(corners) == 0 {
		return nil
	}
	slices.Sort(corners)
	a, b := corners[0], -1
	dA := g.Distances(a)
	side := slices.Max(slices.Collect(maps.Values(dA))) / 2
	for _, c := range corners {
		if dA[c] == side {
			b = c
			break
		}
	}
	dB := g.Distances(b)
	pos := make(map[int]Point, len(g))
	for id := range g {
		x := (dA[id] - dB[id] + side) / 2
		pos[id] = Point{x, dA[id] - x}
	}
	return pos
}
