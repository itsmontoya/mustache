# Encoder rendering comparison: 2026-12-14

Source and harness revision: `effcb07` (the encoder implementation and adapted benchmark harness). The hoisie revision, Apple M3 host, macOS 26.5.2, Go 1.27.3 darwin/arm64, default GC/memory-limit settings, and five 200 ms samples on one Go CPU match the earlier measurements. Run from `benchmarks`:

```sh
GOMAXPROCS=1 go test -run '^$' -bench '^BenchmarkRender$' -benchmem -benchtime=200ms -count=5 -cpu=1 ./... > results/encoder-render.txt
```

Raw samples: [results/encoder-render.txt](results/encoder-render.txt). Values are medians of five samples. The local benchmark now uses `NewEncoder` and `Encode` with a `strings.Builder` reset on each iteration, retaining an owned string. Encoder construction is outside the render timer. The original callback measurements also retained an owned string; their original harness and raw results remain in [BASELINE.md](BASELINE.md) and [STDLIB.md](STDLIB.md).

This measures the public encoder path, including its writer call. It is not an isolated comparison of an unchanged render function: the API, error propagation, renderer cleanup, and output adapter have changed. Hoisie was measured again as an unchanged control. Timing variation is host-specific, no statistical significance is claimed, and parsing/concurrent throughput were not remeasured.

| Workload | Original local ns/op | Stdlib callback ns/op | Encoder ns/op | Hoisie control ns/op | Encoder B/op | Encoder allocs/op |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Literal | 32.8 | 32.3 | 40.1 | 70.9 | 16 | 1 |
| Value | 81.7 | 83.7 | 88.0 | 184.0 | 40 | 3 |
| RepeatedValues | 545.7 | 554.7 | 549.1 | 1764.0 | 256 | 18 |
| Escaped | 177.3 | 156.5 | 175.3 | 305.8 | 128 | 3 |
| EscapeDense | 2497.0 | 2364.0 | 2381.0 | 2988.0 | 2448 | 3 |
| Unescaped | 72.7 | 77.7 | 84.8 | 161.5 | 48 | 3 |
| Numbers | 166.4 | 168.0 | 176.7 | 454.9 | 56 | 5 |
| MissingValue | 55.6 | 58.7 | 68.3 | 113.7 | 32 | 2 |
| Section | 126.1 | 128.5 | 137.2 | 303.3 | 56 | 4 |
| Inverted | 85.5 | 83.0 | 94.8 | 179.9 | 40 | 3 |
| LargeTemplate | 4106.0 | 4141.0 | 4118.0 | 15000.0 | 4112 | 130 |
| List10 | 771.6 | 780.2 | 827.7 | 1840.0 | 600 | 24 |
| List100 | 6880.0 | 6895.0 | 7379.0 | 15785.0 | 5768 | 204 |
| NestedSections | 272.7 | 267.6 | 283.6 | 610.6 | 152 | 9 |
