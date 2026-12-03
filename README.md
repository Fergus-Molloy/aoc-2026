# Advent of Code 2026

Go project for solving advent of code 2026

## Benchmarks

```
goos: linux
goarch: amd64
pkg: github.com/fergus-molloy/aoc2026/day1
cpu: 12th Gen Intel(R) Core(TM) i9-12900KF
        │ benches/day1_base.txt │
        │        sec/op         │
Pt1-24             256.6µ ± 15%
Pt2-24             252.2µ ± 13%
geomean            254.4µ

        │ benches/day1_base.txt │
        │         B/op          │
Pt1-24             103.2Ki ± 0%
Pt2-24             103.2Ki ± 0%
geomean            103.2Ki

        │ benches/day1_base.txt │
        │       allocs/op       │
Pt1-24               25.00 ± 0%
Pt2-24               25.00 ± 0%
geomean              25.00
```
