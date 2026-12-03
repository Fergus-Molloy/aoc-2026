package day2

import (
	"strconv"
)

func Pt1(inp string) (string, error) {
	var next, distance int
	current := 1
	for _, c := range inp {
		switch c {
		case 'r':
			next = 1
		case 'o':
			next = 2
		case 'y':
			next = 3
		case 'g':
			next = 4
		case 'b':
			next = 5
		case 'v':
			next = 6
		default:
			continue
		}

		if next <= current {
			travelled := (6 - current) + next
			distance += travelled
		} else {
			travelled := next - current
			distance += travelled
		}
		current = next
	}

	return strconv.Itoa(distance), nil
}

func Pt2(inp string) (string, error) {
	counts := make([]int, 6)
	for _, c := range inp {
		switch c {
		case 'r':
			counts[0] += 1
		case 'v':
			counts[1] += 1
		case 'b':
			counts[2] += 1
		case 'g':
			counts[3] += 1
		case 'y':
			counts[4] += 1
		case 'o':
			counts[5] += 1
		default:
			continue
		}
	}

	distance := 0
	last := 0
	first := true
	for k, v := range counts {
		if v <= 0 {
			continue
		}

		var travelled int
		if first {
			travelled = 6 * v
			first = false
		} else {
			travelled = (6 * (v - 1)) + ((6 - k) + last)
		}

		distance += travelled
		last = k
	}

	return strconv.Itoa(distance), nil
}
