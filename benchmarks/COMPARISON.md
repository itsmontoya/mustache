# cbroglie and Go template comparison: 2026-12-15

Local library revision: `7ec7c4e`. External target: `github.com/cbroglie/mustache` **v1.4.2**, commit `2d12423798e96208eaf8006c73350467da166c4f`, pinned in [go.mod](go.mod). The standard-library engines are `text/template` and `html/template` from **Go 1.27.3**. Benchmark harness revision: `7ec7c4e`; its source and fixture translations are included with this report.

The host is an Apple M3 running macOS 26.5.2, Go 1.27.3 darwin/arm64, default GC/memory-limit settings, and one Go CPU. Each table reports the median of five 200 ms samples. Benchmark runs were sequential, with no race or coverage instrumentation. These results include the five merged optimization PRs (#22–#26). The four-engine harness is unchanged from `2f3f34f`; all engines were remeasured. Older raw samples remain available at their original paths.

See [the methodology](README.md) for native template translations, explicit text-template escaping, trusted HTML input, expected entity spellings, writer choices, and timing boundaries. Output ownership and builder growth are included in rendering. No custom local providers substitute a different workload. Local encoders use the default 64 KiB buffer retention policy; opt-in larger buffers are not enabled. The comparison validates the fixtures' outputs; it does not establish equivalent feature sets, full Mustache conformance, or universal performance guarantees.

All time tables use **ns/op**. Memory tables use **B/op / allocs/op**. Smaller values are better; small differences do not establish statistical significance. Source-byte throughput differs with template languages, so compare operations for the same workload rather than treating their source lengths as equal.

## Warmed rendering

Parsed templates and preconstructed data are reused. The first execution, including HTML contextual escaping, occurs before timing. Every result owns its string storage.

| Workload | Local | cbroglie | text/template + html | html/template |
| --- | ---: | ---: | ---: | ---: |
| Literal | 51.3 | 54.06 | 55.16 | 61.6 |
| Value | 94.99 | 192.7 | 467.5 | 450.2 |
| RepeatedValues | 467.7 | 2105 | 5713 | 5959 |
| Escaped | 153.9 | 412.7 | 673.9 | 627.3 |
| EscapeDense | 1171 | 5404 | 5577 | 5068 |
| Unescaped | 76.67 | 140.2 | 163.7 | 405.7 |
| Numbers | 168.4 | 507.3 | 1372 | 1435 |
| MissingValue | 80.66 | 108.6 | 132.4 | 420.9 |
| Section | 161.5 | 348.9 | 524.1 | 544.4 |
| Inverted | 126.2 | 186.6 | 324 | 344.6 |
| LargeTemplate | 3263 | 18182 | 49101 | 49534 |
| List10 | 780.4 | 2120 | 4364 | 5417 |
| List100 | 7622 | 23637 | 43714 | 42619 |
| NestedSections | 347.2 | 722.7 | 1003 | 1047 |

| Workload | Local | cbroglie | text/template + html | html/template |
| --- | ---: | ---: | ---: | ---: |
| Literal | 16 / 1 | 56 / 3 | 144 / 3 | 144 / 3 |
| Value | 16 / 1 | 112 / 8 | 264 / 10 | 296 / 11 |
| RepeatedValues | 112 / 1 | 1056 / 71 | 2168 / 103 | 2680 / 119 |
| Escaped | 80 / 1 | 552 / 15 | 624 / 17 | 568 / 14 |
| EscapeDense | 2048 / 1 | 9824 / 19 | 7816 / 21 | 6096 / 14 |
| Unescaped | 16 / 1 | 88 / 5 | 176 / 5 | 256 / 9 |
| Numbers | 16 / 1 | 208 / 16 | 504 / 25 | 600 / 28 |
| MissingValue | 16 / 1 | 80 / 5 | 168 / 5 | 280 / 10 |
| Section | 16 / 1 | 216 / 13 | 296 / 12 | 328 / 13 |
| Inverted | 8 / 1 | 152 / 8 | 224 / 8 | 224 / 8 |
| LargeTemplate | 3072 / 1 | 14616 / 524 | 22897 / 780 | 26993 / 908 |
| List10 | 160 / 1 | 1776 / 64 | 1816 / 71 | 2136 / 81 |
| List100 | 1536 / 1 | 17088 / 521 | 16760 / 615 | 19960 / 715 |
| NestedSections | 16 / 1 | 424 / 23 | 472 / 21 | 536 / 23 |

Raw samples: [render](results/readme-2026-12-15-render.txt).

## Parsing

Each operation parses resident source. Fixture construction and validation are excluded. HTML contextual escaping occurs during execution and is excluded here. List10 and List100 share template source, so their parse work is the same despite different rendering data sizes.

| Workload | Local | cbroglie | text/template + html | html/template |
| --- | ---: | ---: | ---: | ---: |
| Literal | 58.19 | 138.2 | 845.3 | 1106 |
| Value | 168.1 | 243.3 | 1529 | 1541 |
| RepeatedValues | 1314 | 1694 | 10995 | 6984 |
| Escaped | 173.2 | 251.8 | 1533 | 1516 |
| EscapeDense | 94.53 | 248.1 | 1337 | 1675 |
| Unescaped | 113.2 | 290 | 1150 | 1462 |
| Numbers | 344.9 | 436.5 | 2760 | 2204 |
| MissingValue | 179.6 | 249.1 | 2104 | 1545 |
| Section | 362.2 | 460.9 | 2133 | 2154 |
| Inverted | 243.2 | 343.5 | 1606 | 1887 |
| LargeTemplate | 9890 | 11990 | 91347 | 52283 |
| List10 | 366.5 | 471.1 | 2179 | 2194 |
| List100 | 368.7 | 479.8 | 2187 | 2192 |
| NestedSections | 456.7 | 668.9 | 2717 | 2726 |

| Workload | Local | cbroglie | text/template + html | html/template |
| --- | ---: | ---: | ---: | ---: |
| Literal | 160 / 4 | 312 / 7 | 2632 / 20 | 3328 / 31 |
| Value | 300 / 9 | 528 / 14 | 3184 / 35 | 3752 / 42 |
| RepeatedValues | 1840 / 56 | 4512 / 93 | 10984 / 231 | 9632 / 178 |
| Escaped | 300 / 9 | 528 / 14 | 3184 / 35 | 3752 / 42 |
| EscapeDense | 172 / 5 | 536 / 13 | 2976 / 29 | 3544 / 36 |
| Unescaped | 172 / 5 | 536 / 13 | 2848 / 25 | 3544 / 36 |
| Numbers | 496 / 14 | 920 / 24 | 4128 / 58 | 4440 / 57 |
| MissingValue | 304 / 9 | 528 / 14 | 3528 / 44 | 3752 / 42 |
| Section | 656 / 15 | 920 / 25 | 3568 / 45 | 4136 / 52 |
| Inverted | 509 / 10 | 696 / 18 | 3088 / 32 | 3784 / 43 |
| LargeTemplate | 15104 / 396 | 28040 / 655 | 73368 / 1692 | 57680 / 1191 |
| List10 | 656 / 15 | 920 / 25 | 3568 / 45 | 4136 / 52 |
| List100 | 656 / 15 | 920 / 25 | 3568 / 45 | 4136 / 52 |
| NestedSections | 664 / 17 | 1280 / 34 | 3832 / 52 | 4400 / 59 |

Raw samples: [parse](results/readme-2026-12-15-parse.txt).

## Parsing plus first rendering

Each operation parses a fresh template and renders an owned string, including local encoder construction and the HTML template's first execution. Source and data setup remain excluded.

| Workload | Local | cbroglie | text/template + html | html/template |
| --- | ---: | ---: | ---: | ---: |
| Literal | 139.1 | 183.1 | 891.3 | 5143 |
| Value | 380.2 | 467.1 | 2045 | 6802 |
| RepeatedValues | 1949 | 4182 | 17519 | 22011 |
| Escaped | 433.5 | 679.6 | 2280 | 6584 |
| EscapeDense | 1362 | 5759 | 7132 | 10663 |
| Unescaped | 294.4 | 417.2 | 1258 | 5988 |
| Numbers | 623.4 | 963 | 4318 | 8436 |
| MissingValue | 376.1 | 365.8 | 2275 | 6317 |
| Section | 662.5 | 834.4 | 2767 | 7199 |
| Inverted | 557.2 | 631.6 | 1985 | 6381 |
| LargeTemplate | 13321 | 30001 | 136979 | 145051 |
| List10 | 1960 | 3491 | 7214 | 13075 |
| List100 | 7951 | 20548 | 48043 | 52262 |
| NestedSections | 1168 | 1448 | 4073 | 13329 |

| Workload | Local | cbroglie | text/template + html | html/template |
| --- | ---: | ---: | ---: | ---: |
| Literal | 176 / 5 | 368 / 10 | 2776 / 23 | 10256 / 60 |
| Value | 604 / 13 | 640 / 22 | 3448 / 45 | 11584 / 86 |
| RepeatedValues | 2240 / 60 | 5568 / 164 | 13152 / 334 | 26089 / 415 |
| Escaped | 668 / 13 | 1080 / 29 | 3808 / 52 | 11856 / 89 |
| EscapeDense | 2508 / 9 | 10360 / 32 | 10792 / 50 | 17176 / 83 |
| Unescaped | 476 / 9 | 624 / 18 | 3024 / 30 | 11336 / 78 |
| Numbers | 800 / 18 | 1128 / 40 | 4632 / 83 | 12928 / 128 |
| MissingValue | 608 / 13 | 608 / 19 | 3696 / 49 | 11568 / 85 |
| Section | 960 / 19 | 1136 / 38 | 3864 / 57 | 12000 / 98 |
| Inverted | 946 / 16 | 848 / 26 | 3312 / 40 | 10792 / 77 |
| LargeTemplate | 18465 / 400 | 42658 / 1179 | 96268 / 2472 | 151639 / 2789 |
| List10 | 1390 / 23 | 2696 / 89 | 5384 / 116 | 15328 / 178 |
| List100 | 2767 / 23 | 18008 / 546 | 20328 / 660 | 33153 / 812 |
| NestedSections | 1254 / 25 | 1704 / 57 | 4304 / 73 | 13992 / 127 |

Raw samples: [parse-render](results/readme-2026-12-15-parse-render.txt).

## Local reflection and provider rendering

These root fixtures reuse a parsed template and encoder writing to `io.Discard`, excluding ownership of an output string. Single-item fixtures render `{{Name}}/{{Count}}`; list fixtures render one name per item. Array renders three scalar values. The cold fixture includes parsing and its first metadata construction/render on every iteration.

| Workload | `ns/op` | `B/op` | `allocs/op` |
| --- | ---: | ---: | ---: |
| Provider (`InterfaceMap`) | 76.32 | 0 | 0 |
| Struct | 191.7 | 0 | 0 |
| StructPointer | 131.9 | 0 | 0 |
| RawMap (`map[string]any`) | 102.7 | 0 | 0 |
| Array | 200.4 | 0 | 0 |
| ProviderList100 | 3257 | 0 | 0 |
| TypedList100 | 4708 | 0 | 0 |
| Cold parse + first render | 1190 | 2123 | 31 |

Raw samples: [reflection/provider](results/readme-2026-12-15-reflection.txt). The default buffer retention policy is used for all these fixtures.

## Literal startup-setting investigation

An earlier version of PR #27 passed `-test.cpu=1` to precompiled benchmark binaries but omitted `GOMAXPROCS=1` from their startup environment. That did not match the documented invocation used for the earlier README snapshot. Its 65.15 ns/op local literal result prompted a controlled comparison.

The same binaries were run under three startup settings, always with `-test.cpu=1` during measurement. The old library revision is `56bb811`, the current revision is `7ec7c4e`, and both use the same four-engine benchmark harness. Entries are medians of five 300 ms samples per engine, measured sequentially on the same host. This isolates startup settings without rebuilding the binaries between modes.

| Startup GOMAXPROCS | Old Local ns/op | Current Local ns/op | Old cbroglie ns/op | Current cbroglie ns/op |
| --- | ---: | ---: | ---: | ---: |
| 1 | 53.34 | 52.88 | 54.82 | 54.51 |
| unset | 65.31 | 68.35 | 56.38 | 56.26 |
| 8 | 66.49 | 67.05 | 56.51 | 56.77 |

The slowdown also reproduces on the old code when the startup setting changes; the matched `GOMAXPROCS=1` runs do not reproduce an implementation regression. This demonstrates sensitivity to process startup configuration on this host, not a claim about its precise runtime-level mechanism or every platform. The exact historical 49.64 ns/op sample median is not a guarantee for later runs.

All primary tables and dated sample files in this report have been regenerated with `GOMAXPROCS=1` explicitly exported before process startup, as well as `-test.cpu=1`. The superseded samples remain in PR history rather than being used in the current tables.

Diagnostic raw samples:

- Startup `1`: [old](results/literal-startup-baseline-1.txt), [current](results/literal-startup-current-1.txt).
- Startup `unset`: [old](results/literal-startup-baseline-unset.txt), [current](results/literal-startup-current-unset.txt).
- Startup `8`: [old](results/literal-startup-baseline-8.txt), [current](results/literal-startup-current-8.txt).

For each revision, reproduce the diagnostic with the same compiled benchmark binary:

```sh
GOMAXPROCS=1 ./comparison.test -test.run '^$' -test.bench '^BenchmarkRender$/Literal$/(Local|Cbroglie)$' -test.benchmem -test.benchtime=300ms -test.count=5 -test.cpu=1
env -u GOMAXPROCS ./comparison.test -test.run '^$' -test.bench '^BenchmarkRender$/Literal$/(Local|Cbroglie)$' -test.benchmem -test.benchtime=300ms -test.count=5 -test.cpu=1
GOMAXPROCS=8 ./comparison.test -test.run '^$' -test.bench '^BenchmarkRender$/Literal$/(Local|Cbroglie)$' -test.benchmem -test.benchtime=300ms -test.count=5 -test.cpu=1
```

## Reproduction

From the benchmark module directory, use the pinned dependency and the same Go version, host, CPU count, and memory settings. Correctness and smoke checks run separately from performance measurements:

```sh
go test ./...
go test -race ./...
go vet ./...
go test -run '^$' -bench . -benchtime=1x ./...
GOMAXPROCS=1 go test -run '^$' -bench '^BenchmarkRender$' -benchmem -benchtime=200ms -count=5 -cpu=1 .
GOMAXPROCS=1 go test -run '^$' -bench '^BenchmarkParse$' -benchmem -benchtime=200ms -count=5 -cpu=1 .
GOMAXPROCS=1 go test -run '^$' -bench '^BenchmarkParseRender$' -benchmem -benchtime=200ms -count=5 -cpu=1 .
```

The root README also records fresh [local reflection samples](results/readme-2026-12-15-reflection.txt), measured with `GOMAXPROCS=1 go test -run '^$' -bench '^BenchmarkEncoderReflection' -benchmem -benchtime=200ms -count=5 -cpu=1 .` from the repository root. Those io.Discard fixtures have different ownership costs and are not part of the four-engine table.

## Validation

Normal tests and fresh race tests passed for the benchmark fixtures; all 168 parse/render/combined engine cases passed the one-iteration smoke check. The root `make lint` target and both modules’ go vet checks passed, and the root suite passed fresh normal tests and its CI-style combined race/coverage run at 100.0% (731/731 statements). The root module still has no external module dependencies. Formatting, diff whitespace, fixture output checks, raw sample counts, and changed documentation links were verified.
