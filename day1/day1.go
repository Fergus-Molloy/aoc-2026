package day1

import (
	"strconv"
	"strings"
)

func Pt1(inp string) (string, error) {
	counts := make(map[string]int)
	for l := range strings.SplitSeq(inp, "\n") {
		if l == "" {
			continue
		}

		_, ok := counts[l]
		if !ok {
			counts[l] = 1
		} else {
			counts[l]++
		}
	}

	sorted := make([]int, 3)
	for k, v := range counts {
		for i, sortedKey := range sorted {
			sortedKeyStr := strconv.Itoa(sortedKey)
			if v > counts[sortedKeyStr] {
				copy(sorted[i+1:], sorted[i:])
				keyInt, _ := strconv.Atoi(k)
				sorted[i] = keyInt
				break
			}
		}
	}

	v := 1
	for _, k := range sorted {
		v *= k
	}

	return strconv.Itoa(v), nil
}

func Pt2(inp string) (string, error) {
	counts := make(map[string]int)
	counts["0"] = 5000 // ID 0 doesn't exist, lookups for 0 return an impossibly high number
	for l := range strings.SplitSeq(inp, "\n") {
		if l == "" {
			continue
		}
		_, ok := counts[l]
		if !ok {
			counts[l] = 1
		} else {
			counts[l]++
		}
	}

	sorted := make([]int, 3)
	for k, v := range counts {
		for i, sortedKey := range sorted {
			sortedKeyStr := strconv.Itoa(sortedKey)
			if v < counts[sortedKeyStr] {
				copy(sorted[i+1:], sorted[i:])
				keyInt, _ := strconv.Atoi(k)
				sorted[i] = keyInt
				break
			}
		}
	}

	v := 1
	for _, k := range sorted {
		v *= k
	}

	return strconv.Itoa(v), nil
}
