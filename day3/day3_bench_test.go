package day3

import (
	"os"
	"testing"
)

func BenchmarkDay3Pt1(b *testing.B) {
	d, err := os.ReadFile("../inputs/3")
	if err != nil {
		b.Fatalf("failed to read input file: %v", err)
	}
	inp := string(d)

	want := "279"

	got, err := Pt1(inp)
	if got != want {
		b.Fatalf("got incorrect result for Pt1\nwant: %s\n got: %s", want, got)
	}

	for b.Loop() {
		Pt1(inp)
	}
}

func BenchmarkDay3Pt2(b *testing.B) {
	b.Skip()
	d, err := os.ReadFile("../inputs/3")
	if err != nil {
		b.Fatalf("failed to read input file: %v", err)
	}
	inp := string(d)

	want := ""

	got, err := Pt2(inp)
	if got != want {
		b.Fatalf("got incorrect result for Pt2\nwant: %s\n got: %s", want, got)
	}

	for b.Loop() {
		Pt2(inp)
	}
}
