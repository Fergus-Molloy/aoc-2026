package day1

import (
	"os"
	"testing"
)

func BenchmarkDay1Pt1(b *testing.B) {
	d, err := os.ReadFile("../inputs/1")
	if err != nil {
		b.Fatalf("failed to read input file: %v", err)
	}
	inp := string(d)

	want := "134626765"

	got, err := Pt1(inp)
	if got != want {
		b.Fatalf("got incorrect result for Pt1\nwant: %s\n got: %s", want, got)
	}

	for b.Loop() {
		Pt1(inp)
	}
}

func BenchmarkDay1Pt2(b *testing.B) {
	d, err := os.ReadFile("../inputs/1")
	if err != nil {
		b.Fatalf("failed to read input file: %v", err)
	}
	inp := string(d)

	want := "220355787"

	got, err := Pt2(inp)
	if got != want {
		b.Fatalf("got incorrect result for Pt2\nwant: %s\n got: %s", want, got)
	}

	for b.Loop() {
		Pt2(inp)
	}
}
