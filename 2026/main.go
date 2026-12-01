package main

import (
	_ "embed"
	"fmt"
	d1 "github.com/shaneis/AdventOfCode/2026/day01"
)

//go:embed day01\input.txt
var input string
const N int = 3

func main() {
	fmt.Printf("Day 01 - part 01: %d\n", d1.Part1(input, N))
	fmt.Printf("Day 01 - part 02: %d\n", d1.Part2(input, N))
}
