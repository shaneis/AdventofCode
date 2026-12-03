package day02

import "testing"

func TestPart1(t *testing.T) {
	tests := []struct{
		puzzleInput string
		result int
	}{
		{
			puzzleInput: "obbvb",
			result: 16,
		},
		{
			puzzleInput: "roygbv",
			result: 11,
		},
		{
			puzzleInput: "vbgyor",
			result: 30,
		},
		{
			puzzleInput: "vvvvvv",
			result: 35,
		},
	}

	for _, tt := range tests {
		t.Run(tt.puzzleInput, func(t *testing.T) {
			got := Part1(tt.puzzleInput)
			if got != tt.result {
				t.Errorf("Expected %d, got %d", tt.result, got)
			}
		})
	}
}

func TestPart2(t *testing.T) {
	tests := []struct{
		puzzleInput string
		result int
	}{
		{
			puzzleInput: "rybryb",
			result: 32,
		},
		{
			puzzleInput: "rvvvbg",
			result: 33,
		},
		{
			puzzleInput: "groovyyoyo",
			result: 55,
		},
		{
			puzzleInput: "roygbvroygbvroygbv",
			result: 103,
		},
	}

	for _, tt := range tests {
		t.Run(tt.puzzleInput, func(t *testing.T) {
			got := Part2(tt.puzzleInput)
			if got != tt.result {
				t.Errorf("Expected %d, got %d", tt.result, got)
			}
		})
	}
}
