package day2

import (
	"strconv"
)

const waypoints = "roygbv"

func Pt1(inp string) (string, error) {
	program := make([]int, 0, len(inp))
	for _, c := range inp {
		switch c {
		case 'r':
			program = append(program, 1)
		case 'o':
			program = append(program, 2)
		case 'y':
			program = append(program, 3)
		case 'g':
			program = append(program, 4)
		case 'b':
			program = append(program, 5)
		case 'v':
			program = append(program, 6)
		}
	}

	distance := 0
	current := 1
	for _, i := range program {
		if i <= current {
			travelled := (6 - current) + i
			distance += travelled
		} else {
			travelled := i - current
			distance += travelled
		}
		current = i
	}

	return strconv.Itoa(distance), nil
}

func Pt2(inp string) (string, error) {

	return "", nil
}
