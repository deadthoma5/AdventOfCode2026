package main

import (
	"flag"
	"fmt"
	"log"
	"math/big"
	"sort"
	"strconv"
	"strings"

	"github.com/deadthoma5/aocd-go"

	"github.com/deadthoma5/AdventOfCode2026/internal/graph"
	"github.com/deadthoma5/AdventOfCode2026/internal/parse"
)

type kind int

const (
	absolute kind = iota
	offset
	between
)

type clue struct {
	kind kind
	p    graph.Point
	a, b string
}

func parsePoint(s string) (graph.Point, error) {
	xs, ys, ok := strings.Cut(s, ",")
	if !ok {
		return graph.Point{}, fmt.Errorf("bad point %q", s)
	}
	x, err := strconv.Atoi(xs)
	if err != nil {
		return graph.Point{}, fmt.Errorf("bad point %q: %w", s, err)
	}
	y, err := strconv.Atoi(ys)
	if err != nil {
		return graph.Point{}, fmt.Errorf("bad point %q: %w", s, err)
	}
	return graph.Point{X: x, Y: y}, nil
}

func parseClues(input string) (map[string][]clue, error) {
	clues := map[string][]clue{}
	for _, line := range parse.Lines(input) {
		name, rest, ok := strings.Cut(line, " is ")
		if !ok {
			return nil, fmt.Errorf("bad line %q", line)
		}
		var c clue
		switch {
		case strings.HasPrefix(rest, "at "):
			p, err := parsePoint(strings.TrimPrefix(rest, "at "))
			if err != nil {
				return nil, err
			}
			c = clue{kind: absolute, p: p}
		case strings.HasPrefix(rest, "between "):
			a, b, ok := strings.Cut(strings.TrimPrefix(rest, "between "), " and ")
			if !ok {
				return nil, fmt.Errorf("bad line %q", line)
			}
			c = clue{kind: between, a: a, b: b}
		default:
			d, ref, ok := strings.Cut(rest, " from ")
			if !ok {
				return nil, fmt.Errorf("bad line %q", line)
			}
			p, err := parsePoint(d)
			if err != nil {
				return nil, err
			}
			c = clue{kind: offset, p: p, a: ref}
		}
		clues[name] = append(clues[name], c)
	}
	return clues, nil
}

type solver struct {
	clues  map[string][]clue
	done   map[string]graph.Point
	active map[string]bool
}

func (s *solver) resolve(name string) (graph.Point, bool) {
	if p, ok := s.done[name]; ok {
		return p, true
	}
	if s.active[name] {
		return graph.Point{}, false
	}
	s.active[name] = true
	defer delete(s.active, name)

	for _, c := range s.clues[name] {
		if p, ok := s.evaluate(c); ok {
			s.done[name] = p
			return p, true
		}
	}
	return graph.Point{}, false
}

func (s *solver) evaluate(c clue) (graph.Point, bool) {
	switch c.kind {
	case absolute:
		return c.p, true
	case offset:
		ref, ok := s.resolve(c.a)
		if !ok {
			return graph.Point{}, false
		}
		return graph.Point{X: ref.X + c.p.X, Y: ref.Y + c.p.Y}, true
	case between:
		a, ok := s.resolve(c.a)
		if !ok {
			return graph.Point{}, false
		}
		b, ok := s.resolve(c.b)
		if !ok {
			return graph.Point{}, false
		}
		sx, sy := a.X+b.X, a.Y+b.Y

		if sx%2 != 0 || sy%2 != 0 {
			return graph.Point{}, false
		}
		return graph.Point{X: sx / 2, Y: sy / 2}, true
	}
	return graph.Point{}, false
}

type row struct {
	co map[string]*big.Rat
	c  *big.Rat
}

func solveAxis(clues map[string][]clue, axis int) (map[string]*row, error) {
	val := func(p graph.Point) int64 {
		if axis == 0 {
			return int64(p.X)
		}
		return int64(p.Y)
	}
	add := func(co map[string]*big.Rat, k string, n int64) {
		r, ok := co[k]
		if !ok {
			r = new(big.Rat)
			co[k] = r
		}
		r.Add(r, big.NewRat(n, 1))
	}

	names := make([]string, 0, len(clues))
	for name := range clues {
		names = append(names, name)
	}
	sort.Strings(names)

	pivots := map[string]*row{}
	for _, name := range names {
		for _, c := range clues[name] {
			co := map[string]*big.Rat{}
			rhs := big.NewRat(0, 1)
			switch c.kind {
			case absolute:
				add(co, name, 1)
				rhs.SetInt64(val(c.p))
			case offset:
				add(co, name, 1)
				add(co, c.a, -1)
				rhs.SetInt64(val(c.p))
			case between:
				add(co, name, 2)
				add(co, c.a, -1)
				add(co, c.b, -1)
			}

			for k, ck := range co {
				if ck.Sign() == 0 {
					delete(co, k)
					continue
				}
				p, ok := pivots[k]
				if !ok {
					continue
				}
				for pk, pc := range p.co {
					r, ok := co[pk]
					if !ok {
						r = new(big.Rat)
						co[pk] = r
					}
					r.Sub(r, new(big.Rat).Mul(ck, pc))
				}
				rhs.Sub(rhs, new(big.Rat).Mul(ck, p.c))
				delete(co, k)
			}
			for k, ck := range co {
				if ck.Sign() == 0 {
					delete(co, k)
				}
			}

			if len(co) == 0 {
				if rhs.Sign() != 0 {
					return nil, fmt.Errorf("inconsistent clue for %s", name)
				}
				continue
			}

			keys := make([]string, 0, len(co))
			for k := range co {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			v := keys[0]
			inv := new(big.Rat).Inv(co[v])
			delete(co, v)
			for _, r := range co {
				r.Mul(r, inv)
			}
			rhs.Mul(rhs, inv)

			for _, p := range pivots {
				cv, ok := p.co[v]
				if !ok {
					continue
				}
				for k, ck := range co {
					r, ok := p.co[k]
					if !ok {
						r = new(big.Rat)
						p.co[k] = r
					}
					r.Sub(r, new(big.Rat).Mul(cv, ck))
					if r.Sign() == 0 {
						delete(p.co, k)
					}
				}
				p.c.Sub(p.c, new(big.Rat).Mul(cv, rhs))
				delete(p.co, v)
			}
			pivots[v] = &row{co: co, c: rhs}
		}
	}
	return pivots, nil
}

func locate(input, name string) (string, error) {
	clues, err := parseClues(input)
	if err != nil {
		return "", err
	}
	var out [2]string
	for axis := range 2 {
		pivots, err := solveAxis(clues, axis)
		if err != nil {
			return "", err
		}
		p, ok := pivots[name]
		if !ok || len(p.co) != 0 {
			return "", fmt.Errorf("%s is not determined by the clues", name)
		}
		if !p.c.IsInt() {
			return "", fmt.Errorf("%s has a non-integer coordinate %s", name, p.c.RatString())
		}
		out[axis] = p.c.Num().String()
	}
	return out[0] + "," + out[1], nil
}

func Part1(input string) string {
	clues, err := parseClues(input)
	if err != nil {
		log.Fatal(err)
	}
	s := solver{clues: clues, done: map[string]graph.Point{}, active: map[string]bool{}}
	p, ok := s.resolve("SHOVEL")
	if !ok {
		log.Fatal("SHOVEL unresolved")
	}
	return fmt.Sprintf("%d,%d", p.X, p.Y)
}

func Part2(input string) string {
	ans, err := locate(input, "X")
	if err != nil {
		log.Fatal(err)
	}
	return ans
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
