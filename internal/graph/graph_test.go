package graph

import "testing"

// The day 6 example grid:
//
//	4--9--2
//	|  |  |
//	1--6--5
//	|  |  |
//	3--8--7
func sample() Graph {
	g := Graph{}
	for _, e := range [][2]int{
		{7, 8}, {6, 9}, {6, 8}, {1, 4}, {1, 6}, {5, 7}, {5, 6}, {5, 2},
		{9, 2}, {9, 4}, {3, 1}, {8, 3},
	} {
		g.AddEdge(e[0], e[1])
	}
	return g
}

func TestAddEdge(t *testing.T) {
	g := Graph{}
	g.AddEdge(1, 2)
	if len(g[1]) != 1 || g[1][0] != 2 || len(g[2]) != 1 || g[2][0] != 1 {
		t.Errorf("got %v, want both directions", g)
	}
}

func TestDistances(t *testing.T) {
	d := sample().Distances(4)
	want := map[int]int{4: 0, 9: 1, 1: 1, 2: 2, 6: 2, 3: 2, 5: 3, 8: 3, 7: 4}
	if len(d) != len(want) {
		t.Fatalf("got %v, want %v", d, want)
	}
	for k, v := range want {
		if d[k] != v {
			t.Errorf("dist[%d] = %d, want %d", k, d[k], v)
		}
	}
}

func TestEccentricity(t *testing.T) {
	g := sample()
	for id, want := range map[int]int{4: 4, 9: 3, 6: 2} {
		if got := g.Eccentricity(id); got != want {
			t.Errorf("Eccentricity(%d) = %d, want %d", id, got, want)
		}
	}
}

func TestCenter(t *testing.T) {
	if got := sample().Center(); got != 6 {
		t.Errorf("Center() = %d, want 6", got)
	}
	if got := (Graph{}).Center(); got != 0 {
		t.Errorf("empty Center() = %d, want 0", got)
	}
}

func TestLayout(t *testing.T) {
	pos := sample().Layout()
	if len(pos) != 9 {
		t.Fatalf("got %d positions, want 9", len(pos))
	}
	// Every wire must join lights exactly one step apart, and no two lights
	// may share a position.
	seen := map[Point]int{}
	for id, p := range pos {
		if other, dup := seen[p]; dup {
			t.Errorf("lights %d and %d both at %v", other, id, p)
		}
		seen[p] = id
		for _, w := range sample()[id] {
			q := pos[w]
			dx, dy := p.X-q.X, p.Y-q.Y
			if dx*dx+dy*dy != 1 {
				t.Errorf("wire %d-%d spans %v to %v", id, w, p, q)
			}
		}
	}
	if got := (Graph{}).Layout(); got != nil {
		t.Errorf("empty Layout() = %v, want nil", got)
	}
}
