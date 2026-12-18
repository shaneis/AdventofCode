package main

import (
	_ "embed"
	"fmt"
	d1 "github.com/shaneis/AdventOfCode/2026/day01"
	d2 "github.com/shaneis/AdventOfCode/2026/day02"
	d3 "github.com/shaneis/AdventOfCode/2026/day03"
)

//go:embed day01\input.txt
var inputDay01 string
const N int = 3

//go:embed day02\input.txt
var inputDay02 string

//go:embed day03\input.txt
var inputDay03 string

func main() {
	fmt.Printf("Day 01 - part 01: %d\n", d1.Part1(inputDay01, N))
	fmt.Printf("Day 01 - part 02: %d\n", d1.Part2(inputDay01, N))
	fmt.Printf("Day 02 - part 01: %d\n", d2.Part1(inputDay02))
	fmt.Printf("Day 02 - part 02: %d\n", d2.Part2(inputDay02))
	fmt.Printf("Day 03 - part 01: %d\n", d3.Part1(inputDay03))
	fmt.Printf("Day 03 - part 02: %d\n", d3.Part2(inputDay03))
}
