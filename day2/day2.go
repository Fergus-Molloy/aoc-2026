package day2

import (
	"strconv"
)

const waypoints = "roygbv"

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

	return "", nil
}
