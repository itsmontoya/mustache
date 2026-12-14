# Stdlib rendering comparison: 2026-12-14

Source revision: `c2f6f781d70a5713894114ab239f113ffdc8a531`. The benchmark harness and hoisie revision are unchanged from [BASELINE.md](BASELINE.md). The library now uses `bytes.Buffer`, `sync.Pool`, its existing constant error contract, and numeric HTML escaping implemented using stdlib buffers.

Measurements use the same Apple M3 host, macOS 26.5.2, Go 1.27.3 darwin/arm64, default GC/memory-limit settings, one Go CPU, and five 200 ms samples per operation. Run from `benchmarks`:

```sh
GOMAXPROCS=1 go test -run '^$' -bench '^BenchmarkRender$' -benchmem -benchtime=200ms -count=5 -cpu=1 ./... > results/stdlib-render.txt
```

Raw samples: [results/stdlib-render.txt](results/stdlib-render.txt). Each value below is the median of five samples. Hoisie was measured again as an unchanged control. Differences between runs include host noise; this table does not establish statistical significance. Parsing and concurrent throughput were not remeasured here.

| Workload | Local before ns/op | Local stdlib ns/op | Hoisie control ns/op | Local before B/op | Local stdlib B/op | Local before allocs/op | Local stdlib allocs/op |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Literal | 32.8 | 32.3 | 72.7 | 16 | 16 | 1 | 1 |
| Value | 81.7 | 83.7 | 189.0 | 40 | 40 | 3 | 3 |
| RepeatedValues | 545.7 | 554.7 | 1753.0 | 256 | 256 | 18 | 18 |
| Escaped | 177.3 | 156.5 | 299.5 | 256 | 128 | 5 | 3 |
| EscapeDense | 2497.0 | 2364.0 | 3056.0 | 7312 | 2448 | 7 | 3 |
| Unescaped | 72.7 | 77.7 | 162.0 | 48 | 48 | 3 | 3 |
| Numbers | 166.4 | 168.0 | 457.0 | 56 | 56 | 5 | 5 |
| MissingValue | 55.6 | 58.7 | 113.8 | 32 | 32 | 2 | 2 |
| Section | 126.1 | 128.5 | 305.4 | 56 | 56 | 4 | 4 |
| Inverted | 85.5 | 83.0 | 179.4 | 40 | 40 | 3 | 3 |
| LargeTemplate | 4106.0 | 4141.0 | 14946.0 | 4112 | 4112 | 130 | 130 |
| List10 | 771.6 | 780.2 | 1843.0 | 600 | 600 | 24 | 24 |
| List100 | 6880.0 | 6895.0 | 15770.0 | 5768 | 5768 | 204 | 204 |
| NestedSections | 272.7 | 267.6 | 603.2 | 152 | 152 | 9 | 9 |
