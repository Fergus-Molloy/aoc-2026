package day1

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
			wantPT1: "186276",
			wantPT2: "193050",
			inp: `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`,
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
	d, err := os.ReadFile("../inputs/1")
	if err != nil {
		t.Fatalf("failed to read input file: %v", err)
	}

	want := "134626765"

	got, err := Pt1(string(d))
	if got != want {
		t.Fatalf("got incorrect result for Pt1\nwant: %s\n got: %s", want, got)
	}
}

func TestPt2(t *testing.T) {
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
