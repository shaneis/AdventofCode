package day03

import (
	"strings"
)

func Part1(s string) int {
	forestTiles, forestStride := parseForestMap(s)
	squareCount := countSquares(forestTiles, forestStride)
	return squareCount
}

func parseForestMap(forest string) ([]string, int) {
	lns := strings.Split(forest, "\n")
	result := make([]string, 0, len(lns)+len(lns[0]))
	for i := range lns {
		chars := strings.Split(lns[i], "")
		for _, c := range chars {
			result = append(result, c)
		}
	}
	return result, len(lns[1])
}

func countSquares(s []string, stride int) int {
	squareCount := 0
	for i := range s {
		for squareSize := 1; squareSize < stride; squareSize++ {
			thisStrideEnd := ((i / stride) + 1) * stride
			if i+squareSize >= thisStrideEnd {
				break
			}

			if i+(stride*squareSize)+squareSize >= len(s) {
				break
			}

			topLeft := s[i]
			topRight := s[i+squareSize]
			bottomLeft := s[i+(stride*squareSize)]
			bottomRight := s[i+(stride*squareSize)+squareSize]
			if topLeft == "#" &&
				topRight == "#" &&
				bottomLeft == "#" &&
				bottomRight == "#" {
				squareCount++
			}
		}
	}
	return squareCount
}
