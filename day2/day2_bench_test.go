package day2

import (
	"os"
	"testing"
)

func BenchmarkDay2Pt1(b *testing.B) {
	d, err := os.ReadFile("../inputs/2")
	if err != nil {
		b.Fatalf("failed to read input file: %v", err)
	}
	inp := string(d)

	want := "3686"

	got, err := Pt1(inp)
	if got != want {
		b.Fatalf("got incorrect result for Pt1\nwant: %s\n got: %s", want, got)
	}

	for b.Loop() {
		Pt1(inp)
	}
}

func BenchmarkDay2Pt2(b *testing.B) {
	d, err := os.ReadFile("../inputs/2")
	if err != nil {
		b.Fatalf("failed to read input file: %v", err)
	}
	inp := string(d)

	want := "5995"

	got, err := Pt2(inp)
	if got != want {
		b.Fatalf("got incorrect result for Pt2\nwant: %s\n got: %s", want, got)
	}

	for b.Loop() {
		Pt2(inp)
	}
}
