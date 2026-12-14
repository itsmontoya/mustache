# Baseline: 2026-12-14

These are measured reference numbers for the pinned hoisie implementation and the local library before the stdlib and encoder changes. They describe one host and workload set; no statistical significance or universal speedup is claimed.

- Source and harness revision: `9b63ed8b06f4a76f858e42a7f0e324f3ffc53733`.
- hoisie: `v0.0.0-20160804235033-6375acf62c69` (commit `6375acf62c69`).
- Go: `go1.27.3 darwin/arm64`; macOS `26.5.2`.
- CPU: Apple M3, 8 logical CPUs; benchmark `GOMAXPROCS=1` and `-cpu=1`.
- Default GC and memory-limit settings; `GOFLAGS` unset. No race or coverage instrumentation.
- Five samples per benchmark, 200 ms target duration per sample; 420 samples total.
- Raw results: [results/baseline.txt](results/baseline.txt). Values below are the median of the five recorded samples, including allocation metrics.

From the `benchmarks` directory:

```sh
GOMAXPROCS=1 go test -run '^$' -bench . -benchmem -benchtime=200ms -count=5 -cpu=1 ./... > results/baseline.txt
```

The local render path copies the callback bytes into an owned string to match hoisie’s returned-string ownership. Both use identical map/list inputs. Escaping fixtures have explicitly different expected entity spellings and output sizes; see [README.md](README.md) for the measurement boundaries and limitations. Local here is the implementation at the recorded revision, not a moving result for subsequent branches.

## Parse

| Workload | Local ns/op | Hoisie ns/op | Local B/op | Hoisie B/op | Local allocs/op | Hoisie allocs/op |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Literal | 67.1 | 90.0 | 96 | 168 | 3 | 4 |
| Value | 161.0 | 179.8 | 236 | 312 | 8 | 9 |
| RepeatedValues | 1458.0 | 1184.0 | 2944 | 3192 | 57 | 57 |
| Escaped | 162.8 | 177.3 | 236 | 312 | 8 | 9 |
| EscapeDense | 120.3 | 161.2 | 156 | 296 | 6 | 7 |
| Unescaped | 121.9 | 175.3 | 156 | 296 | 6 | 7 |
| Numbers | 312.0 | 297.5 | 448 | 536 | 14 | 14 |
| MissingValue | 176.2 | 180.2 | 240 | 312 | 8 | 9 |
| Section | 341.1 | 324.2 | 400 | 536 | 14 | 15 |
| Inverted | 221.5 | 229.4 | 253 | 384 | 9 | 10 |
| LargeTemplate | 11103.0 | 7822.0 | 15040 | 18680 | 395 | 396 |
| List10 | 334.2 | 335.3 | 400 | 536 | 14 | 15 |
| List100 | 334.2 | 318.9 | 400 | 536 | 14 | 15 |
| NestedSections | 515.2 | 453.2 | 552 | 752 | 20 | 20 |

## Render

| Workload | Local ns/op | Hoisie ns/op | Local B/op | Hoisie B/op | Local allocs/op | Hoisie allocs/op |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Literal | 32.8 | 73.0 | 16 | 168 | 1 | 5 |
| Value | 81.7 | 187.9 | 40 | 216 | 3 | 9 |
| RepeatedValues | 545.7 | 1804.0 | 256 | 1160 | 18 | 70 |
| Escaped | 177.3 | 303.3 | 256 | 456 | 5 | 10 |
| EscapeDense | 2497.0 | 3015.0 | 7312 | 6712 | 7 | 14 |
| Unescaped | 72.7 | 158.2 | 48 | 200 | 3 | 7 |
| Numbers | 166.4 | 458.2 | 56 | 312 | 5 | 17 |
| MissingValue | 55.6 | 114.3 | 32 | 184 | 2 | 6 |
| Section | 126.1 | 311.2 | 56 | 288 | 4 | 13 |
| Inverted | 85.5 | 178.8 | 40 | 232 | 3 | 9 |
| LargeTemplate | 4106.0 | 14932.0 | 4112 | 17432 | 130 | 523 |
| List10 | 771.6 | 1836.0 | 600 | 1896 | 24 | 62 |
| List100 | 6880.0 | 15754.0 | 5768 | 17304 | 204 | 518 |
| NestedSections | 272.7 | 604.0 | 152 | 496 | 9 | 23 |

## ParseRender

| Workload | Local ns/op | Hoisie ns/op | Local B/op | Hoisie B/op | Local allocs/op | Hoisie allocs/op |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Literal | 112.6 | 165.1 | 112 | 336 | 4 | 9 |
| Value | 267.3 | 382.3 | 280 | 528 | 11 | 18 |
| RepeatedValues | 2069.0 | 3132.0 | 3200 | 4352 | 75 | 127 |
| Escaped | 357.1 | 496.5 | 492 | 768 | 13 | 19 |
| EscapeDense | 2675.0 | 3197.0 | 7468 | 7008 | 13 | 21 |
| Unescaped | 208.4 | 350.5 | 204 | 496 | 9 | 14 |
| Numbers | 521.1 | 776.0 | 504 | 848 | 19 | 31 |
| MissingValue | 248.8 | 293.4 | 272 | 496 | 10 | 15 |
| Section | 491.5 | 660.4 | 456 | 824 | 18 | 28 |
| Inverted | 325.1 | 421.6 | 296 | 616 | 12 | 19 |
| LargeTemplate | 15627.0 | 23215.0 | 19153 | 36113 | 525 | 919 |
| List10 | 1156.0 | 2179.0 | 1000 | 2432 | 38 | 77 |
| List100 | 7082.0 | 16100.0 | 6169 | 17840 | 218 | 533 |
| NestedSections | 816.6 | 1131.0 | 704 | 1248 | 29 | 43 |

