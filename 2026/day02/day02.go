package day02

import (
	"strings"
	"slices"
)

var stringLen = []string{"r", "o", "y", "g", "b", "v"}

func Part1(s string) int {
	todo := parseList(s)
	steps := countSteps(stringLen, todo)
	return steps
}

func Part2(s string) int {
	todo := parseList(s)
	stepCounts := getStepCounts(stringLen)
	maxStepsOrder := getMaxStepsOrder(todo, stepCounts)
	maxSteps := countSteps(stringLen, maxStepsOrder)
	return maxSteps
}

func parseList(s string) []string {
	result := make([]string, 0, len(s))
	todos := strings.Split(s, "")
	for _, t := range todos {
		switch t {
		case "r","o","y","g","b","v":
			result = append(result, t)
		}
	}
	return result
}

func getStepCounts(s []string) map[string]map[string]int {
	fromMap := make(map[string]map[string]int, len(s))
	doubleS := make([]string, 2*len(s))
	copy(doubleS[:len(s)], s)
	copy(doubleS[len(s):], s)

	for i := 0; i < len(s); i++ {
		toCount := make(map[string]int, len(s))
		for j := i+1; j < len(doubleS); j++ {
			if _, alreadyExists := toCount[doubleS[j]]; alreadyExists {
				continue
			}
			
			toCount[doubleS[j]] = j-i
		}
		fromMap[s[i]] = toCount
	}
	return fromMap
}

func countSteps(line, todo []string) int {
	stepsTaken := 0
	currPos := 0
	for i := range todo {
		found := false
		steps := currPos
		remainder:=0
		for !found {
			currPos++
			if currPos == len(line) {
				remainder = currPos - steps 
				currPos = 0
			}
			if line[currPos] == todo[i] {
				found = true
				if remainder == 0 {
					steps = currPos - steps
				} else {
					steps = currPos + remainder
				}
			}
		}
		stepsTaken += steps
	}
	return stepsTaken
}

func getMaxStepsOrder(s []string, cnts map[string]map[string]int) []string {
	slices.SortFunc(s, func(a, b string) int {
		// backwards, cause we want desc
		if cnts["r"][a] > cnts["r"][b] {
			return -1
		} else if cnts["r"][a] < cnts["r"][b] {
			return 1
		} else {
			return 0
		}})
	return s
}
