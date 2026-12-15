# cbroglie and Go template comparison: 2026-12-15

Local library revision: `7ec7c4e`. External target: `github.com/cbroglie/mustache` **v1.4.2**, commit `2d12423798e96208eaf8006c73350467da166c4f`, pinned in [go.mod](go.mod). The standard-library engines are `text/template` and `html/template` from **Go 1.27.3**. Benchmark harness revision: `7ec7c4e`; its source and fixture translations are included with this report.

The host is an Apple M3 running macOS 26.5.2, Go 1.27.3 darwin/arm64, default GC/memory-limit settings, and one Go CPU. Each table reports the median of five 200 ms samples. Benchmark runs were sequential, with no race or coverage instrumentation. These results include the five merged optimization PRs (#22–#26). The four-engine harness is unchanged from `2f3f34f`; all engines were remeasured. Older raw samples remain available at their original paths.

See [the methodology](README.md) for native template translations, explicit text-template escaping, trusted HTML input, expected entity spellings, writer choices, and timing boundaries. Output ownership and builder growth are included in rendering. No custom local providers substitute a different workload. Local encoders use the default 64 KiB buffer retention policy; opt-in larger buffers are not enabled. The comparison validates the fixtures' outputs; it does not establish equivalent feature sets, full Mustache conformance, or universal performance guarantees.

All time tables use **ns/op**. Memory tables use **B/op / allocs/op**. Smaller values are better; small differences do not establish statistical significance. Source-byte throughput differs with template languages, so compare operations for the same workload rather than treating their source lengths as equal.

## Warmed rendering

Parsed templates and preconstructed data are reused. The first execution, including HTML contextual escaping, occurs before timing. Every result owns its string storage.

| Workload | Local | cbroglie | text/template + html | html/template |
| --- | ---: | ---: | ---: | ---: |
| Literal | 65.15 | 53.12 | 55.42 | 60.08 |
| Value | 107.2 | 200.3 | 448.5 | 448.5 |
| RepeatedValues | 476.7 | 2216 | 6086 | 5972 |
| Escaped | 164.6 | 414.8 | 670.7 | 634.1 |
| EscapeDense | 1152 | 5550 | 5794 | 5045 |
| Unescaped | 95.99 | 151.3 | 168.7 | 400.2 |
| Numbers | 178 | 502 | 1401 | 1413 |
| MissingValue | 97.14 | 111.6 | 134.8 | 421.5 |
| Section | 171 | 355.3 | 542.8 | 545.8 |
| Inverted | 125 | 187.6 | 330.1 | 338.7 |
| LargeTemplate | 3239 | 17715 | 49450 | 49243 |
| List10 | 839.8 | 2126 | 4307 | 4239 |
| List100 | 6714 | 18529 | 40346 | 40396 |
| NestedSections | 331.5 | 678.6 | 1039 | 1042 |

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
| Literal | 59.8 | 132.8 | 844.3 | 1126 |
| Value | 171.5 | 247.8 | 1554 | 1548 |
| RepeatedValues | 1315 | 1764 | 11315 | 7159 |
| Escaped | 171.9 | 245.2 | 1547 | 1550 |
| EscapeDense | 97.81 | 254.4 | 1358 | 1359 |
| Unescaped | 101.7 | 270.2 | 1089 | 1364 |
| Numbers | 332.9 | 446 | 2814 | 2253 |
| MissingValue | 180.8 | 247.1 | 2149 | 1573 |
| Section | 363.7 | 473.2 | 2175 | 2206 |
| Inverted | 243.7 | 349.1 | 1640 | 1936 |
| LargeTemplate | 9959 | 11774 | 88964 | 52013 |
| List10 | 373 | 469.7 | 2203 | 2191 |
| List100 | 363.4 | 472.2 | 2180 | 2193 |
| NestedSections | 452.1 | 659.4 | 2707 | 2714 |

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
| Literal | 138.7 | 186.9 | 916.6 | 5260 |
| Value | 387.1 | 480.2 | 2105 | 6602 |
| RepeatedValues | 1942 | 4180 | 17760 | 22633 |
| Escaped | 448.7 | 693.6 | 2325 | 6758 |
| EscapeDense | 1373 | 5965 | 7366 | 10982 |
| Unescaped | 305.3 | 431.3 | 1289 | 6167 |
| Numbers | 638.3 | 996.4 | 4418 | 8626 |
| MissingValue | 388 | 377 | 2333 | 6533 |
| Section | 680.8 | 857.3 | 2865 | 7301 |
| Inverted | 570.3 | 545.4 | 2038 | 6446 |
| LargeTemplate | 13369 | 30445 | 141697 | 145707 |
| List10 | 1495 | 2639 | 6815 | 12046 |
| List100 | 7498 | 19073 | 43359 | 48334 |
| NestedSections | 1068 | 1374 | 3873 | 8895 |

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
| Provider (`InterfaceMap`) | 66.88 | 0 | 0 |
| Struct | 117.8 | 0 | 0 |
| StructPointer | 121.8 | 0 | 0 |
| RawMap (`map[string]any`) | 93.42 | 0 | 0 |
| Array | 188.9 | 0 | 0 |
| ProviderList100 | 2977 | 0 | 0 |
| TypedList100 | 4261 | 0 | 0 |
| Cold parse + first render | 1085 | 2123 | 31 |

Raw samples: [reflection/provider](results/readme-2026-12-15-reflection.txt). The default buffer retention policy is used for all these fixtures.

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
