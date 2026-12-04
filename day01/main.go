package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/deadthoma5/aocd-go"
)

func Part1(input string) int {
	return 0
}

func Part2(input string) int {
	numbers := countFrequencies(input)
	slices.Reverse(numbers)
	// Get the bottom 3 least common
	bottom3 := numbers[:3]
	return bottom3[0] * bottom3[1] * top3[2]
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
