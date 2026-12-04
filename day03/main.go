package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/deadthoma5/aocd-go"

	"github.com/deadthoma5/AdventOfCode2026/internal/grid"
)

func countSquares(g grid.Grid) int {
	cols := make([][]int, g.Height())
	for _, p := range g.FindAll('#') {
		cols[p.R] = append(cols[p.R], p.C)
	}

	count := 0
	for r, row := range cols {
		for i, c1 := range row {
			for _, c2 := range row[i+1:] {
				d := c2 - c1
				if r+d >= g.Height() {
					break
				}
				if g.At(grid.Point{R: r + d, C: c1}) == '#' &&
					g.At(grid.Point{R: r + d, C: c2}) == '#' {
					count++
				}
			}
		}
	}
	return count
}

func countAllSquares(g grid.Grid) int {
	pts := g.FindAll('#')
	count := 0
	for _, p := range pts {
		for _, q := range pts {
			dr, dc := q.R-p.R, q.C-p.C
			if dr <= 0 || dc < 0 {
				continue
			}
			// rotate 90 = (-dx, +dy)
			a := grid.Point{R: p.R - dc, C: p.C + dr}
			b := grid.Point{R: q.R - dc, C: q.C + dr}
			if g.At(a) == '#' && g.At(b) == '#' {
				count++
			}
		}
	}
	return count
}

func Part1(input string) int {
	g := grid.Parse(input)
	return countSquares(g)
}

func Part2(input string) int {
	g := grid.Parse(input)
	return countAllSquares(g)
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
		part, ans := aocd.PartA, a
		if *submit == 2 {
			part, ans = aocd.PartB, b
		}
		res, err := aocd.Submit(year, day, part, ans)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(res)
	}
}
