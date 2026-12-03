package day1

import (
	"cmp"
	"maps"
	"slices"
	"strconv"
	"strings"
)

func Pt1(inp string) (string, error) {
	lines := strings.Split(inp, "\n")
	counts := make(map[string]int)
	for _, l := range lines {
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

	keys := slices.Collect(maps.Keys(counts))
	slices.SortFunc(keys, func(a string, b string) int {
		return cmp.Compare(counts[a], counts[b])
	})

	v := 1
	for _, k := range keys[len(keys)-3:] {
		intKey, err := strconv.Atoi(k)
		if err != nil {
			return "", err
		}

		v *= intKey
	}

	return strconv.Itoa(v), nil
}

func Pt2(inp string) (string, error) {
	lines := strings.Split(inp, "\n")
	counts := make(map[string]int)
	for _, l := range lines {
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

	keys := slices.Collect(maps.Keys(counts))
	slices.SortFunc(keys, func(a string, b string) int {
		return cmp.Compare(counts[a], counts[b])
	})

	v := 1
	for _, k := range keys[:3] {
		intKey, err := strconv.Atoi(k)
		if err != nil {
			return "", err
		}

		v *= intKey
	}

	return strconv.Itoa(v), nil
}
