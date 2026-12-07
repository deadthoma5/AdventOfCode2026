package main

import (
	"flag"
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/deadthoma5/aocd-go"

	"github.com/deadthoma5/AdventOfCode2026/internal/graph"
	"github.com/deadthoma5/AdventOfCode2026/internal/parse"
)

// parseGraph builds the wire graph from the instruction manual.
func parseGraph(input string) graph.Graph {
	lines := parse.Lines(input)
	g := graph.Graph{}
	for _, line := range lines {
		idStr, targets, _ := strings.Cut(line, "-")
		id, _ := strconv.Atoi(idStr)
		for _, targetStr := range strings.Split(targets, ",") {
			target, _ := strconv.Atoi(targetStr)
			g.AddEdge(id, target)
		}
	}
	return g
}

func orient(p graph.Point, mirror bool, rot int) graph.Point {
	if mirror {
		p.X = -p.X
	}
	for range rot {
		p.X, p.Y = -p.Y, p.X
	}
	return p
}

func place(input string, anchors [3]graph.Point, target int) string {
	pos := parseGraph(input).Layout()

	for _, mirror := range []bool{false, true} {
		for rot := range 4 {
			o1 := orient(pos[1], mirror, rot)
			at := func(id int) graph.Point {
				p := orient(pos[id], mirror, rot)
				return graph.Point{X: p.X - o1.X + anchors[0].X, Y: p.Y - o1.Y + anchors[0].Y}
			}
			if at(2) == anchors[1] && at(3) == anchors[2] {
				p := at(target)
				return fmt.Sprintf("%d,%d", p.X, p.Y)
			}
		}
	}
	return ""
}

func Part1(input string) int {
	g := parseGraph(input)
	return g.Center()
}

func Part2(input string) string {
	anchors := [3]graph.Point{{X: 47, Y: 30}, {X: 29, Y: 59}, {X: 56, Y: 35}}
	return place(input, anchors, 2026)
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
