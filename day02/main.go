package main

import (
	"cmp"
	"flag"
	"fmt"
	"log"
	"slices"

	"github.com/deadthoma5/aocd-go"
)

var colors = map[rune]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}

func Part1(input string) int {
	prev := 'r'
	total := 0

	for _, ch := range input {
		steps := colors[ch] - colors[prev]
		if steps <= 0 {
			steps += 6
		}
		total += steps
		prev = ch
	}
	return total
}

func Part2(input string) int {
	weight := map[rune]int{'r': 6, 'v': 5, 'b': 4, 'g': 3, 'y': 2, 'o': 1}
	rs := []rune(input)
	slices.SortFunc(rs, func(x, y rune) int { return cmp.Compare(weight[y], weight[x]) })
	return Part1(string(rs))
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
