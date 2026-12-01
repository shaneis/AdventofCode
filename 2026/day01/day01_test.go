package day01

import "testing"

// Technically, I should change this to be TestPart1, or even add a TestPart1
// but that's a problem for another Shane. Not this Shane, this Shane is ok with
// this right now...
func TestGetNMostCommonIDs(t *testing.T) {
	inputArray := []int{
		57,
		57,
		55,
		57,
		76,
		78,
		57,
		45,
		43,
		78,
		43,
		76,
		43,
		78,
		57,
		45,
		57,
		76,
		43,
		43,
		76,
	}
	N := 3
	result := getNMostCommonIDs(inputArray, N)

	if len(result) != N {
		t.Fatalf("Expected output of length %d, got %d", N, len(result))
	}
	if len(result) < 3 {
		t.Fail()
	}

	total := 1
	for i := range len(result) {
		total *= result[i]
	}
	if total != 186276 {
		t.Errorf("Expected 186276, got %d", total)
	}
}
