package main

import (
	"flag"
	"fmt"
	"log"
	"slices"
	"sort"
	"strconv"

	"github.com/deadthoma5/aocd-go"

	"github.com/deadthoma5/AdventOfCode2026/internal/parse"
)

func countFrequencies(input string) []int {
	lines := parse.Lines(input)
	counts := make(map[int]int)
	for _, line := range lines {
		val, err := strconv.Atoi(line)
		if err != nil {
			continue
		}
		counts[val]++
	}
	// Convert map keys to slice
	numbers := make([]int, 0, len(counts))
	for num := range counts {
		numbers = append(numbers, num)
	}
	// Sort by frequency descending, then by value ascending for ties
	sort.Slice(numbers, func(i, j int) bool {
		if counts[numbers[i]] == counts[numbers[j]] {
			return numbers[i] < numbers[j]
		}
		return counts[numbers[i]] > counts[numbers[j]]
	})
	return numbers
}

func Part1(input string) int {
	numbers := countFrequencies(input)
	// Get the top 3 most common
	top3 := numbers[:3]
	return top3[0] * top3[1] * top3[2]
}

func Part2(input string) int {
	numbers := countFrequencies(input)
	slices.Reverse(numbers)
	// Get the bottom 3 least common
	bottom3 := numbers[:3]
	return bottom3[0] * bottom3[1] * bottom3[2]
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
