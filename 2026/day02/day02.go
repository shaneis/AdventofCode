package day02

import (
	// "fmt"
	"strings"
)

const line string = "roygbv"

var stringLen = []string{"r", "o", "y", "g", "b", "v"}

func Part1(s string) int {
	todo := parseList(s)
	steps := countSteps(line, todo)
	return steps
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

func countSteps(line string, todo []string) int {
	/*
	stepsReq := make(map[string]int, len(line))
	for _, origin := range stringLen {
		for steps, dest := range stringLen {
			if origin == dest {
				stepsReq[origin] = len(stringLen)
			} else {
				stepsReq[origin] = steps
			}
		}
	}
	fmt.Printf("stepsReq = %v\n", stepsReq)
	*/
				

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
			if string(line[currPos]) == todo[i] {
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
