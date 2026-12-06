package main

import (
	"flag"
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/deadthoma5/aocd-go"

	"github.com/deadthoma5/AdventOfCode2026/internal/parse"
)

func press(screen int, button string) int {
	b := strings.Trim(button, "[]")
	digits := strconv.Itoa(screen)

	if b == "oct" {
		n, _ := strconv.Atoi(strconv.FormatInt(int64(screen), 8))
		return n
	}

	if b == "bksp" {
		if len(digits) == 1 {
			return 0
		}
		n, _ := strconv.Atoi(digits[:len(digits)-1])
		return n
	}

	if b[0] == '*' {
		n, _ := strconv.Atoi(b[1:])
		return screen * n
	}

	if b[0] == '/' {
		n, _ := strconv.Atoi(b[1:])
		return screen / n
	}

	if strings.Contains(b, "->") {
		from, to, _ := strings.Cut(b, "->")
		n, _ := strconv.Atoi(strings.ReplaceAll(digits, from, to))
		return n
	}

	if screen == 0 {
		n, _ := strconv.Atoi(b)
		return n
	}
	n, _ := strconv.Atoi(digits + b)
	return n
}

func reachable(buttons []string) map[int]bool {
	seen := map[int]bool{0: true}
	frontier := map[int]bool{0: true}

	for range 3 {
		next := make(map[int]bool)
		for v := range frontier {
			for _, b := range buttons {
				next[press(v, b)] = true
			}
		}
		for v := range next {
			seen[v] = true
		}
		frontier = next
	}
	return seen
}

func reachableAll(buttons []string) map[int]bool {
	seen := map[int]bool{0: true}
	queue := []int{0}

	for len(queue) > 0 {
		v := queue[0]
		queue = queue[1:]

		for _, b := range buttons {
			w := press(v, b)
			if w > 9999 {
				continue
			}
			if seen[w] {
				continue
			}
			seen[w] = true
			queue = append(queue, w)
		}
	}
	return seen
}

func sum(set map[int]bool) int {
	total := 0
	for v := range set {
		total += v
	}
	return total
}

func Part1(input string) int {
	buttons := parse.Fields(input)[0]
	return sum(reachable(buttons))
}

func Part2(input string) int {
	buttons := parse.Fields(input)[0]
	return sum(reachableAll(buttons))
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
