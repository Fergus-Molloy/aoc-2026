package day3

import (
	"fmt"
	"os"
	"testing"
)

func TestExamples(t *testing.T) {
	tests := []struct {
		inp              string
		wantPT1, wantPT2 string
	}{
		{
			inp: `#...#
.....
.....
.....
#...#`,
			wantPT1: "1",
			wantPT2: "",
		},
		{
			inp: `.#..#
.....
.....
.#..#
.....`,
			wantPT1: "1",
			wantPT2: "",
		},
		{
			inp: `.....
.....
.##..
.##..
.....`,
			wantPT1: "1",
			wantPT2: "",
		},
		{
			inp: `#.###
.##.#
##.##
.#.#.
.##.#`,
			wantPT1: "1",
			wantPT2: "",
		},
		{
			inp: `#...#
.....
..#.#
.....
#.#.#`,
			wantPT1: "2",
			wantPT2: "",
		},
		{
			inp: `#.#.#
.....
#.#.#
.....
#.#.#`,
			wantPT1: "5",
			wantPT2: "",
		},
	}

	for i, tc := range tests {
		t.Run(fmt.Sprintf("Example %d", i), func(t *testing.T) {
			got1, err := Pt1(tc.inp)
			if err != nil {
				t.Fatalf("unexpected error pt1: %v", err)
			}

			if tc.wantPT1 != "" && got1 != tc.wantPT1 {
				t.Fatalf("unexpected output\nwant: %s\n got: %s", tc.wantPT1, got1)
			}

			got2, err := Pt2(tc.inp)
			if err != nil {
				t.Fatalf("unexpected error pt2: %v", err)
			}

			if tc.wantPT2 != "" && got2 != tc.wantPT2 {
				t.Fatalf("unexpected output\nwant: %s\n got: %s", tc.wantPT2, got2)
			}
		})
	}
}

func TestPt1(t *testing.T) {
	d, err := os.ReadFile("../inputs/3")
	if err != nil {
		t.Fatalf("failed to read input file: %v", err)
	}

	want := "279"

	got, err := Pt1(string(d))
	if got != want {
		t.Fatalf("got incorrect result for Pt1\nwant: %s\n got: %s", want, got)
	}
}

func TestPt2(t *testing.T) {
	t.Skip()
	d, err := os.ReadFile("../inputs/3")
	if err != nil {
		t.Fatalf("failed to read input file: %v", err)
	}

	want := ""

	got, err := Pt2(string(d))
	if got != want {
		t.Fatalf("got incorrect result for Pt2\nwant: %s\n got: %s", want, got)
	}
}

func TestGetSqaure(t *testing.T) {
	td := []struct {
		name string
		grid []string
		x, y int
		want int
	}{
		{
			name: "smallest grid",
			grid: []string{"##", "##"},
			want: 1,
		},
		{
			name: "small grid",
			grid: []string{"#.#", "...", "#.#"},
			want: 1,
		},
		{
			name: "small grid - offset",
			grid: []string{".....", ".#.#.", ".....", ".#.#.", "....."},
			x:    1,
			y:    1,
			want: 1,
		},
		{
			name: "medium grid",
			grid: []string{"#..#", "....", "....", "#..#"},
			want: 1,
		},
		{
			name: "large grid",
			grid: []string{"#...#", ".....", ".....", ".....", "#...#"},
			want: 1,
		},
		{
			name: "medium grid - multi-square",
			grid: []string{"#..#", ".##.", ".##.", "#..#"},
			want: 1,
		},
		{
			name: "medium grid - 2",
			grid: []string{"##.#", "##..", "....", "#..#"},
			want: 2,
		},
	}

	for _, tc := range td {
		t.Run(tc.name, func(t *testing.T) {
			got := getSquares(tc.x, tc.y, tc.grid)
			if got != tc.want {
				t.Fatalf("got incorrect number of squares\nwant: %d\n got: %d", tc.want, got)
			}
		})
	}
}
