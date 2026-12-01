package day01

import (
	"slices"
	"log"
	"strconv"
	"strings"
)

type kv struct {
	key, value int
}

func Part1(s string, n int) int {
	IDs := convertStringListToIntArray(s)
	mostCommon := getNMostCommonIDs(IDs, n)

	totals := 1
	for i := range n {
		totals *= mostCommon[i]
	}
	return totals
}

func Part2(s string, n int) int {
	IDs := convertStringListToIntArray(s)
	leastCommon := getNLeastCommonIDs(IDs, n)
	totals := 1
	for i := range n {
		totals *= leastCommon[i]
	}
	return totals 
}

func getNLeastCommonIDs(arr []int, n int) []int {
	hashCnt := make(map[int]int)

	for i := range arr {
		hashCnt[arr[i]]++
	}
	keys := make([]kv, 0, len(hashCnt))
	for k, v := range hashCnt {
		keys = append(keys, kv{k , v})
	}
	slices.SortFunc(keys, func(a, b kv) int {
		switch {
		case a.value > b.value:
			return 1
		case a.value == b.value:
			return 0
		default:
			return -1
		}
	})
	result := make([]int, n)
	for i := 0; i < len(keys) && i < n; i++ {
		result[i] = keys[i].key
	}
	return result
}

func getNMostCommonIDs(arr []int, n int) []int {
	hashCnt := make(map[int]int)

	for i := range arr {
		hashCnt[arr[i]]++
	}
	keys := make([]kv, 0, len(hashCnt))
	for k, v := range hashCnt {
		keys = append(keys, kv{k , v})
	}
	slices.SortFunc(keys, func(a, b kv) int {
		switch {
		case a.value > b.value:
			return 1
		case a.value == b.value:
			return 0
		default:
			return -1
		}
	})
	result := make([]int, n)
	nc := 0
	for i := len(keys)-1; i >= 0; i-- {
		if nc >= n {
			break
		}
		result[nc] = keys[i].key
		nc++
	}
	return result
}

func convertStringListToIntArray(s string) []int {
	sArr := strings.Fields(s)
	result := make([]int, 0, len(sArr))
	for i := range sArr {
		n, e := strconv.Atoi(sArr[i])
		if e != nil {
			log.Panicf("line %d: error %v", i, e)
		}
		if n == 0 {
			log.Panicf("line %d: number 0", i)
		}
		result = append(result, n)
	}
	return result
}
