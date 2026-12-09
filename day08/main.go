package main

import (
	"flag"
	"fmt"
	"log"
	"math"
	"strconv"

	"github.com/deadthoma5/aocd-go"

	"github.com/deadthoma5/AdventOfCode2026/internal/parse"
)

func letterAt(p int, seed string) string {
	L0 := len(seed)
	for p >= L0 {
		m := p - L0
		N := (int(math.Sqrt(float64(8*m+1))) + 1) / 2
		p = 2*N - 2 - m + N*(N-1)/2
	}
	return string(seed[p])
}

func mustInt(kv map[string]string, key string) int {
	n, err := strconv.Atoi(kv[key])
	if err != nil {
		panic(fmt.Errorf("%s: %w", key, err))
	}
	return n
}

func Part1(input string) string {
	kv, err := parse.KeyValues(input)
	if err != nil {
		panic(err)
	}
	seed := kv["Seed"]
	start := mustInt(kv, "Password start")
	length := mustInt(kv, "Password length")

	out := ""
	start--
	for i := 0; i < length; i++ {
		out += letterAt(start+i, seed)
	}
	return out
}

func Part2(input string) string {
	kv, err := parse.KeyValues(input)
	if err != nil {
		panic(err)
	}
	seed := kv["Seed"]
	start := mustInt(kv, "Password start")
	start += 100000000000000
	length := mustInt(kv, "Password length")

	out := ""
	start--
	for i := 0; i < length; i++ {
		out += letterAt(start+i, seed)
	}
	return out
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
