# Advent of Code 2026

Go project for solving advent of code 2026

## Benchmarks

```
goos: linux
goarch: amd64
pkg: github.com/fergus-molloy/aoc2026/day1
cpu: 12th Gen Intel(R) Core(TM) i9-12900KF
        │ benches/day1_base.txt │           benches/day1.txt           │
        │        sec/op         │    sec/op     vs base                │
Pt1-24             256.6µ ± 15%   169.4µ ±  7%  -33.96% (p=0.000 n=10)
Pt2-24             252.2µ ± 13%   169.5µ ± 14%  -32.82% (p=0.000 n=10)
geomean            254.4µ         169.4µ        -33.39%

        │ benches/day1_base.txt │           benches/day1.txt           │
        │         B/op          │     B/op      vs base                │
Pt1-24            103.21Ki ± 0%   57.55Ki ± 0%  -44.24% (p=0.000 n=10)
Pt2-24            103.21Ki ± 0%   57.55Ki ± 0%  -44.24% (p=0.000 n=10)
geomean            103.2Ki        57.55Ki       -44.24%

        │ benches/day1_base.txt │            benches/day1.txt            │
        │       allocs/op       │  allocs/op    vs base                  │
Pt1-24               25.00 ± 0%   1504.00 ± 0%  +5916.00% (p=0.000 n=10)
Pt2-24               25.00 ± 0%   1507.00 ± 0%  +5928.00% (p=0.000 n=10)
geomean              25.00         1.505k       +5922.00%
```
