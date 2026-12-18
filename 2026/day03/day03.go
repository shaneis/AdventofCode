package day03

import (
	"strings"
)

func Part1(s string) int {
	forestTiles, forestStride := parseForestMap(s)
	squareCount := countSquares(forestTiles, forestStride)
	return squareCount
}

func Part2(s string) int {
	forestTiles, forestStride := parseForestMap(s)
	squareCountWithRotation := countSquaresWithRotation(forestTiles, forestStride)
	return squareCountWithRotation
}

func parseForestMap(forest string) ([]string, int) {
	forest = strings.ReplaceAll(strings.TrimSpace(forest), "\r", "")
	lns := strings.Split(forest, "\n")
	result := make([]string, 0, len(lns)*len(lns[0]))
	for i := range lns {
		chars := strings.Split(lns[i], "")
		result = append(result, chars...)
	}
	return result, len(lns[0])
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
			topLeftTile := s[i]
			topRightTile := s[i+squareSize]
			bottomLeftTile := s[i+(stride*squareSize)]
			bottomRightTile := s[i+(stride*squareSize)+squareSize]
			if topLeftTile == "#" &&
				topRightTile == "#" &&
				bottomLeftTile == "#" &&
				bottomRightTile == "#" {
				squareCount++
			}
		}
	}
	return squareCount
}

func countSquaresWithRotation(s []string, stride int) int {
	width := stride
	height := len(s) / stride

	isTree := func(row, col int) bool {
		if row < 0 || row >= height || col < 0 || col >= width {
			return false
		}
		return s[row*stride+col] == "#"
	}

	squareCount := 0
	for i := range s {
		if s[i] != "#" {
			continue
		}
		row, col := i/stride, i%stride

		for dr := 0; dr < height; dr++ {
			for dc := 1; dc < width; dc++ {
				if isTree(row+dr, col+dc) && // B
					isTree(row+dc, col-dr) && // D
					isTree(row+dr+dc, col+dc-dr) { // C
					squareCount++
				}
			}
		}
	}
	return squareCount
}
