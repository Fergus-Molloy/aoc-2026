package main

import (
	"fmt"
	"os"

	"github.com/fergus-molloy/aoc2026/day1"
	"github.com/fergus-molloy/aoc2026/day2"
)

func main() {
	run(1, day1.Pt1, day1.Pt2)
	run(2, day2.Pt1, day2.Pt2)
}

func run(day int, pt1 func(string) (string, error), pt2 func(string) (string, error)) {
	inp, err := getInp(fmt.Sprintf("inputs/%d", day))
	if err != nil {
		fmt.Printf("failed to get input: %v\n", err)
		os.Exit(1)
	}

	res1, err := pt1(inp)
	if err != nil {
		fmt.Printf("failed to get Pt 1 solution: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Day %d, Pt1: %s\n", day, res1)

	res2, err := pt2(inp)
	if err != nil {
		fmt.Printf("failed to get Pt 2 solution: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Day %d, Pt2: %s\n", day, res2)
}

func getInp(filename string) (string, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return "", err
	}

	return string(data), nil
}
