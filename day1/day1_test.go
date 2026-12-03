package day1

import (
	"errors"
	"os"
	"testing"
)

func TestExamplesPT1(t *testing.T) {
	tests := []struct {
		inp string
		out string
		err error
	}{
		{
			out: "186276",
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
		res, err := Pt1(tc.inp)

		if tc.err != nil && !errors.Is(err, tc.err) {
			t.Fatalf("expected error\nwant: %v\n got: %v", tc.err, err)
		}

		if res != tc.out {
			t.Fatalf("unexpected output\nwant: %s\n got: %s", tc.out, res)
		}
	}
}

func TestExamplesPT2(t *testing.T) {
	tests := []struct {
		inp string
		out string
		err error
	}{
		{
			out: "193050",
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
		res, err := Pt2(tc.inp)

		if tc.err != nil && !errors.Is(err, tc.err) {
			t.Fatalf("expected error\nwant: %v\n got: %v", tc.err, err)
		}

		if res != tc.out {
			t.Fatalf("unexpected output\nwant: %s\n got: %s", tc.out, res)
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
