package day3

import (
	"strconv"
	"strings"
)

func Pt1(inp string) (string, error) {
	grid := strings.Split(strings.TrimRight(inp, "\n"), "\n")
	count := 0
	for y, l := range grid {
		for x := range l {
			if grid[y][x] == '#' {
				count += getSquares(x, y, grid)
			}
		}
	}

	return strconv.Itoa(count), nil
}

func Pt2(inp string) (string, error) {
	return "", nil
}

func getSquares(x, y int, grid []string) int {
	height := len(grid)
	width := len(grid[0])

	i, j := 1, 1
	count := 0
	for x+i < width && y+j < height {
		below := grid[y+j][x]
		right := grid[y][x+i]
		diag := grid[y+j][x+i]

		//fmt.Printf("checking at coords:\n(%d,%d) '#' (%d,%d) '%s'\n(%d,%d) '%s' (%d,%d) '%s'\n", x, y, x+i, y, string(right), x, y+1, string(below), x+1, y+1, string(diag))
		if below == '#' && right == '#' && diag == '#' {
			count++
		}

		i++
		j++
	}
	return count
}
