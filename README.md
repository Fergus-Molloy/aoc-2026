# Advent of Code 2026

Go project for solving advent of code 2026

## Benchmarks

### Day 1

```
goos: linux
goarch: amd64
pkg: github.com/fergus-molloy/aoc2026/day1
cpu: 12th Gen Intel(R) Core(TM) i9-12900KF
        │ benches/day1.txt │
        │      sec/op      │
Pt1-24        169.4µ ±  7%
Pt2-24        169.5µ ± 14%
geomean       169.4µ

        │ benches/day1.txt │
        │       B/op       │
Pt1-24        57.55Ki ± 0%
Pt2-24        57.55Ki ± 0%
geomean       57.55Ki

        │ benches/day1.txt │
        │    allocs/op     │
Pt1-24         1.504k ± 0%
Pt2-24         1.507k ± 0%
geomean        1.505k
```

### Day 2

```
goos: linux
goarch: amd64
pkg: github.com/fergus-molloy/aoc2026/day2
cpu: 12th Gen Intel(R) Core(TM) i9-12900KF
        │ benches/day2.txt │
        │      sec/op      │
Pt1-24         1.732µ ± 1%
Pt2-24         1.410µ ± 0%
geomean        1.563µ

        │ benches/day2.txt │
        │       B/op       │
Pt1-24          4.000 ± 0%
Pt2-24          4.000 ± 0%
geomean         4.000

        │ benches/day2.txt │
        │    allocs/op     │
Pt1-24          1.000 ± 0%
Pt2-24          1.000 ± 0%
geomean         1.000
```

### Day 3

```
goos: linux
goarch: amd64
pkg: github.com/fergus-molloy/aoc2026/day3
cpu: 12th Gen Intel(R) Core(TM) i9-12900KF
           │ benches/day3.txt │
           │      sec/op      │
Day3Pt1-24        123.7µ ± 1%

           │ benches/day3.txt │
           │       B/op       │
Day3Pt1-24       2.253Ki ± 0%

           │ benches/day3.txt │
           │    allocs/op     │
Day3Pt1-24         2.000 ± 0%
```
