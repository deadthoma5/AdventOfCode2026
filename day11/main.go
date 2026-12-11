package main

import (
	"cmp"
	"flag"
	"fmt"
	"log"
	"math"
	"slices"
	"strconv"

	"github.com/deadthoma5/aocd-go"

	"github.com/deadthoma5/AdventOfCode2026/internal/parse"
)

func atoi(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return n
}

type instr struct {
	sub bool
	k   int
	cmp string
	lim int
}

func parseLine(f []string) instr {
	var in instr
	expr := f
	if i := slices.Index(f, "if"); i >= 0 {
		in.cmp, in.lim = f[i+2], atoi(f[i+3])
		expr = f[:i]
	}
	if expr[2] == "acc" {
		in.k = atoi(expr[4])
	} else {
		in.sub, in.k = true, atoi(expr[2])
	}
	return in
}

func parseProgram(input string) []instr {
	var prog []instr
	for _, f := range parse.Fields(input) {
		prog = append(prog, parseLine(f))
	}
	return prog
}

func (in instr) fires(acc int) bool {
	switch in.cmp {
	case "":
		return true
	case "<":
		return acc < in.lim
	case ">":
		return acc > in.lim
	}
	panic("unknown comparison " + in.cmp)
}

func (in instr) apply(acc int) int {
	if !in.fires(acc) {
		return acc
	}
	if in.sub {
		return in.k - acc
	}
	return acc + in.k
}

func run(prog []instr, acc int) int {
	for _, in := range prog {
		acc = in.apply(acc)
	}
	return acc
}

type span struct{ lo, hi int }

func (in instr) firingRange() (int, int) {
	switch in.cmp {
	case "<":
		return math.MinInt, in.lim - 1
	case ">":
		return in.lim + 1, math.MaxInt
	}
	return math.MinInt, math.MaxInt
}

func (in instr) idleRange() (int, int, bool) {
	switch in.cmp {
	case "<":
		return in.lim, math.MaxInt, true
	case ">":
		return math.MinInt, in.lim, true
	}
	return 0, 0, false
}

func clip(v span, lo, hi int) (span, bool) {
	v.lo, v.hi = max(v.lo, lo), min(v.hi, hi)
	return v, v.lo <= v.hi
}

func (in instr) preimage(s []span) []span {
	var out []span
	idleLo, idleHi, hasIdle := in.idleRange()
	fireLo, fireHi := in.firingRange()
	for _, v := range s {
		if hasIdle {
			if c, ok := clip(v, idleLo, idleHi); ok {
				out = append(out, c)
			}
		}
		back := span{v.lo - in.k, v.hi - in.k}
		if in.sub {
			back = span{in.k - v.hi, in.k - v.lo}
		}
		if c, ok := clip(back, fireLo, fireHi); ok {
			out = append(out, c)
		}
	}
	return normalize(out)
}

func normalize(s []span) []span {
	slices.SortFunc(s, func(a, b span) int { return cmp.Compare(a.lo, b.lo) })
	var out []span
	for _, v := range s {
		if n := len(out); n > 0 && v.lo <= out[n-1].hi+1 {
			out[n-1].hi = max(out[n-1].hi, v.hi)
		} else {
			out = append(out, v)
		}
	}
	return out
}

func Part1(input string) int {
	return run(parseProgram(input), 2026)
}

func Part2(input string) int {
	prog := parseProgram(input)
	s := []span{{2026, 2026}}
	for i := len(prog) - 1; i >= 0; i-- {
		s = prog[i].preimage(s)
	}
	total := 0
	for _, v := range s {
		total += v.hi - v.lo + 1
	}
	return total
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
