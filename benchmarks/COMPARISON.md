# cbroglie and Go template comparison: 2026-12-15

Local library revision: `e5b34b3`. External target: `github.com/cbroglie/mustache` **v1.4.2**, commit `2d12423798e96208eaf8006c73350467da166c4f`, pinned in [go.mod](go.mod). The standard-library engines are `text/template` and `html/template` from **Go 1.27.3**. Benchmark harness revision: `e5b34b3`; its source and fixture translations are included with this report.

The host is an Apple M3 running macOS 26.5.2, Go 1.27.3 darwin/arm64, default GC/memory-limit settings, and one Go CPU. Each table reports the median of five 200 ms samples. Benchmark runs were sequential, with no race or coverage instrumentation. These results include the merged optimization PRs (#22–#26, #28). The four-engine harness is unchanged from `2f3f34f`; all engines were remeasured. Older raw samples remain available at their original paths.

See [the methodology](README.md) for native template translations, explicit text-template escaping, trusted HTML input, expected entity spellings, writer choices, and timing boundaries. Output ownership and builder growth are included in rendering. No custom local providers substitute a different workload. Local encoders use the default 64 KiB buffer retention policy; opt-in larger buffers are not enabled. The comparison validates the fixtures' outputs; it does not establish equivalent feature sets, full Mustache conformance, or universal performance guarantees.

All time tables use **ns/op**. Memory tables use **B/op / allocs/op**. Smaller values are better; small differences do not establish statistical significance. Source-byte throughput differs with template languages, so compare operations for the same workload rather than treating their source lengths as equal.

## Warmed rendering

Parsed templates and preconstructed data are reused. The first execution, including HTML contextual escaping, occurs before timing. Every result owns its string storage.

| Workload | Local | cbroglie | text/template + html | html/template |
| --- | ---: | ---: | ---: | ---: |
| Literal | 19.18 | 52.7 | 54.81 | 59.37 |
| Value | 80.55 | 189.7 | 440.2 | 452.3 |
| RepeatedValues | 453.8 | 2178 | 5799 | 5968 |
| Escaped | 136.9 | 414 | 664.8 | 625.6 |
| EscapeDense | 1129 | 5341 | 5573 | 5120 |
| Unescaped | 66.83 | 140.9 | 164.3 | 403.5 |
| Numbers | 154.3 | 471 | 1328 | 1419 |
| MissingValue | 69.15 | 108.7 | 130.4 | 424.6 |
| Section | 126.7 | 345.7 | 533.9 | 547.5 |
| Inverted | 101.7 | 187.7 | 323.2 | 336.2 |
| LargeTemplate | 3247 | 18103 | 48973 | 49039 |
| List10 | 743.8 | 2086 | 4267 | 4275 |
| List100 | 6527 | 18503 | 40376 | 39989 |
| NestedSections | 283.5 | 685 | 991.4 | 1046 |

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

Raw samples: [render](results/readme-2026-12-15-pr28-render.txt).

## Parsing

Each operation parses resident source. Fixture construction and validation are excluded. HTML contextual escaping occurs during execution and is excluded here. List10 and List100 share template source, so their parse work is the same despite different rendering data sizes.

| Workload | Local | cbroglie | text/template + html | html/template |
| --- | ---: | ---: | ---: | ---: |
| Literal | 66.88 | 130.4 | 837.2 | 1107 |
| Value | 188 | 244.3 | 1521 | 1526 |
| RepeatedValues | 1182 | 1742 | 11084 | 7152 |
| Escaped | 194.5 | 250.5 | 1529 | 1530 |
| EscapeDense | 98.15 | 248.3 | 1351 | 1351 |
| Unescaped | 102.3 | 266.4 | 1062 | 1351 |
| Numbers | 350.1 | 443.3 | 2782 | 2233 |
| MissingValue | 202.9 | 252.1 | 2099 | 1552 |
| Section | 374.9 | 470.9 | 2151 | 2153 |
| Inverted | 241.8 | 352.6 | 1606 | 1895 |
| LargeTemplate | 9245 | 11913 | 90227 | 52699 |
| List10 | 382.9 | 476.5 | 2173 | 2184 |
| List100 | 381.7 | 477.9 | 2186 | 2183 |
| NestedSections | 440.3 | 675.8 | 2722 | 2723 |

| Workload | Local | cbroglie | text/template + html | html/template |
| --- | ---: | ---: | ---: | ---: |
| Literal | 208 / 3 | 312 / 7 | 2632 / 20 | 3328 / 31 |
| Value | 500 / 6 | 528 / 14 | 3184 / 35 | 3752 / 42 |
| RepeatedValues | 3632 / 24 | 4512 / 93 | 10984 / 231 | 9632 / 178 |
| Escaped | 500 / 6 | 528 / 14 | 3184 / 35 | 3752 / 42 |
| EscapeDense | 212 / 4 | 536 / 13 | 2976 / 29 | 3544 / 36 |
| Unescaped | 212 / 4 | 536 / 13 | 2848 / 25 | 3544 / 36 |
| Numbers | 904 / 9 | 920 / 24 | 4128 / 58 | 4440 / 57 |
| MissingValue | 504 / 6 | 528 / 14 | 3528 / 44 | 3752 / 42 |
| Section | 864 / 11 | 920 / 25 | 3568 / 45 | 4136 / 52 |
| Inverted | 565 / 8 | 696 / 18 | 3088 / 32 | 3784 / 43 |
| LargeTemplate | 32752 / 139 | 28040 / 655 | 73368 / 1692 | 57680 / 1191 |
| List10 | 864 / 11 | 920 / 25 | 3568 / 45 | 4136 / 52 |
| List100 | 864 / 11 | 920 / 25 | 3568 / 45 | 4136 / 52 |
| NestedSections | 768 / 13 | 1280 / 34 | 3832 / 52 | 4400 / 59 |

Raw samples: [parse](results/readme-2026-12-15-pr28-parse.txt).

## Parsing plus first rendering

Each operation parses a fresh template and renders an owned string, including local encoder construction and the HTML template's first execution. Source and data setup remain excluded.

| Workload | Local | cbroglie | text/template + html | html/template |
| --- | ---: | ---: | ---: | ---: |
| Literal | 89.63 | 182.3 | 901.5 | 5100 |
| Value | 370.8 | 463.1 | 2068 | 6412 |
| RepeatedValues | 1768 | 4085 | 17689 | 22339 |
| Escaped | 426.9 | 681.8 | 2277 | 6659 |
| EscapeDense | 1336 | 5764 | 7169 | 10717 |
| Unescaped | 267.8 | 419.1 | 1258 | 6066 |
| Numbers | 616.5 | 980.4 | 4372 | 8482 |
| MissingValue | 368.6 | 371.2 | 2288 | 6407 |
| Section | 611.6 | 843.5 | 2785 | 7195 |
| Inverted | 477.9 | 532.5 | 1987 | 6377 |
| LargeTemplate | 12540 | 29861 | 139007 | 144712 |
| List10 | 1408 | 2613 | 6708 | 11911 |
| List100 | 7362 | 19423 | 43910 | 48597 |
| NestedSections | 958.7 | 1356 | 3832 | 8873 |

| Workload | Local | cbroglie | text/template + html | html/template |
| --- | ---: | ---: | ---: | ---: |
| Literal | 224 / 4 | 368 / 10 | 2776 / 23 | 10256 / 60 |
| Value | 804 / 10 | 640 / 22 | 3448 / 45 | 11584 / 86 |
| RepeatedValues | 4032 / 28 | 5568 / 164 | 13152 / 334 | 26089 / 415 |
| Escaped | 868 / 10 | 1080 / 29 | 3808 / 52 | 11856 / 89 |
| EscapeDense | 2548 / 8 | 10360 / 32 | 10792 / 50 | 17176 / 83 |
| Unescaped | 516 / 8 | 624 / 18 | 3024 / 30 | 11336 / 78 |
| Numbers | 1208 / 13 | 1128 / 40 | 4632 / 83 | 12928 / 128 |
| MissingValue | 808 / 10 | 608 / 19 | 3696 / 49 | 11568 / 85 |
| Section | 1168 / 15 | 1136 / 38 | 3864 / 57 | 12000 / 98 |
| Inverted | 1002 / 14 | 848 / 26 | 3312 / 40 | 10792 / 77 |
| LargeTemplate | 36113 / 143 | 42658 / 1179 | 96268 / 2472 | 151639 / 2789 |
| List10 | 1598 / 19 | 2696 / 89 | 5384 / 116 | 15328 / 178 |
| List100 | 2974 / 19 | 18008 / 546 | 20328 / 660 | 33153 / 812 |
| NestedSections | 1358 / 21 | 1704 / 57 | 4304 / 73 | 13992 / 127 |

Raw samples: [parse-render](results/readme-2026-12-15-pr28-parse-render.txt).

## Local reflection and provider rendering

These root fixtures reuse a parsed template and encoder writing to `io.Discard`, excluding ownership of an output string. Single-item fixtures render `{{Name}}/{{Count}}`; list fixtures render one name per item. Array renders three scalar values. The cold fixture includes parsing and its first metadata construction/render on every iteration.

| Workload | `ns/op` | `B/op` | `allocs/op` |
| --- | ---: | ---: | ---: |
| Provider (`InterfaceMap`) | 68.27 | 0 | 0 |
| Struct | 109.7 | 0 | 0 |
| StructPointer | 114.1 | 0 | 0 |
| RawMap (`map[string]any`) | 86.98 | 0 | 0 |
| Array | 174.2 | 0 | 0 |
| ProviderList100 | 3073 | 0 | 0 |
| TypedList100 | 4173 | 0 | 0 |
| Cold parse + first render | 1042 | 2315 | 28 |

Raw samples: [reflection/provider](results/readme-2026-12-15-pr28-reflection.txt). The default buffer retention policy is used for all these fixtures.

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

The root README also records fresh [local reflection samples](results/readme-2026-12-15-pr28-reflection.txt), measured with `GOMAXPROCS=1 go test -run '^$' -bench '^BenchmarkEncoderReflection' -benchmem -benchtime=200ms -count=5 -cpu=1 .` from the repository root. Those io.Discard fixtures have different ownership costs and are not part of the four-engine table.

## Validation

Normal tests and fresh race tests passed for the benchmark fixtures; all 168 parse/render/combined engine cases passed the one-iteration smoke check. The root `make lint` target and both modules’ go vet checks passed, and the root suite passed fresh normal tests and its CI-style combined race/coverage run at 100.0% of statements. The root module still has no external module dependencies. Formatting, diff whitespace, fixture output checks, raw sample counts, and changed documentation links were verified.
