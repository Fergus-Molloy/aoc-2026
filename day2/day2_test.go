package day2

import (
	"os"
	"testing"
)

func TestExamples(t *testing.T) {
	tests := []struct {
		inp              string
		wantPT1, wantPT2 string
	}{
		{
			wantPT1: "16",
			wantPT2: "",
			inp:     `obbvb`,
		},
		{
			wantPT1: "11",
			wantPT2: "",
			inp:     `roygbv`,
		},
		{
			wantPT1: "30",
			wantPT2: "",
			inp:     `vbgyor`,
		},
		{
			wantPT1: "35",
			wantPT2: "",
			inp:     `vvvvvv`,
		},
	}

	for _, tc := range tests {
		got1, err := Pt1(tc.inp)
		if err != nil {
			t.Fatalf("unexpected error pt1: %v", err)
		}

		if got1 != tc.wantPT1 {
			t.Fatalf("unexpected output\nwant: %s\n got: %s", tc.wantPT1, got1)
		}

		got2, err := Pt2(tc.inp)
		if err != nil {
			t.Fatalf("unexpected error pt2: %v", err)
		}

		if got2 != tc.wantPT2 {
			t.Fatalf("unexpected output\nwant: %s\n got: %s", tc.wantPT2, got2)
		}
	}
}

func TestPt1(t *testing.T) {
	d, err := os.ReadFile("../inputs/2")
	if err != nil {
		t.Fatalf("failed to read input file: %v", err)
	}

	want := "3686"

	got, err := Pt1(string(d))
	if got != want {
		t.Fatalf("got incorrect result for Pt1\nwant: %s\n got: %s", want, got)
	}
}

func TestPt2(t *testing.T) {
	t.Skip()
	d, err := os.ReadFile("../inputs/1")
	if err != nil {
		t.Fatalf("failed to read input file: %v", err)
	}

	want := "220355787"

	got, err := Pt2(string(d))
	if got != want {
		t.Fatalf("got incorrect result for Pt2\nwant: %s\n got: %s", want, got)
	}
}
