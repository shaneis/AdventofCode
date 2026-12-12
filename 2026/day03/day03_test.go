package day03

import (
	"testing"
)

func TestPart1(t *testing.T) {
	tests := []struct {
		forests     string
		squareCount int
	}{
		{
			forests: `#...#
.....
.....
.....
#...#`,
			squareCount: 1,
		},
		{
			forests: `#.#.#
.....
#.#.#
.....
#.#.#`, squareCount: 5,
		},
		{
			forests: `#####
#####
#####
#####
#####`,
			squareCount: 30,
		},
	}

	for _, tt := range tests {
		got := Part1(tt.forests)
		if got != tt.squareCount {
			t.Errorf("Expected %d, got %d", tt.squareCount, got)
		}
	}
}
