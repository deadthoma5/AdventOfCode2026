package main

import (
	"flag"
	"fmt"
	"log"
	"strings"

	"github.com/deadthoma5/aocd-go"

	"github.com/deadthoma5/AdventOfCode2026/internal/parse"
)

func cost(line string) int {
	for p := 1; p <= len(line); p++ {
		if fits(line, p) {
			return p
		}
	}
	return len(line)
}

func fits(line string, p int) bool {
	slot := make([]rune, p)
	for i, c := range line {
		if c == '?' {
			continue
		}
		if slot[i%p] == 0 {
			slot[i%p] = c
		} else if slot[i%p] != c {
			return false
		}
	}
	return true
}

func Part1(input string) int {
	total := 0
	lines := parse.Lines(input)
	for _, line := range lines {
		total += cost(line)
	}
	return total
}

func Part2(input string) int {
	return cost(strings.Join(parse.Lines(input), ""))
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
