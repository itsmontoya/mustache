# cbroglie and Go template comparison: 2026-12-14

Local library revision: `56bb811`. External target: `github.com/cbroglie/mustache` **v1.4.2**, commit `2d12423798e96208eaf8006c73350467da166c4f`, pinned in [go.mod](go.mod). The standard-library engines are `text/template` and `html/template` from **Go 1.27.3**. Benchmark harness revision: `2f3f34f`; its source and fixture translations are included with this report.

The host is an Apple M3 running macOS 26.5.2, Go 1.27.3 darwin/arm64, default GC/memory-limit settings, and one Go CPU. Each table reports the median of five 200 ms samples. Benchmark runs were sequential, with no race or coverage instrumentation. These results replace the active hoisie comparison; historical reports and raw samples remain unchanged.

See [the methodology](README.md) for native template translations, explicit text-template escaping, trusted HTML input, expected entity spellings, writer choices, and timing boundaries. Output ownership and builder growth are included in rendering. No custom local providers substitute a different workload. The comparison validates the fixtures' outputs; it does not establish equivalent feature sets, full Mustache conformance, or universal performance guarantees.

All time tables use **ns/op**. Memory tables use **B/op / allocs/op**. Smaller values are better; small differences do not establish statistical significance. Source-byte throughput differs with template languages, so compare operations for the same workload rather than treating their source lengths as equal.

## Warmed rendering

Parsed templates and preconstructed data are reused. The first execution, including HTML contextual escaping, occurs before timing. Every result owns its string storage.

| Workload | Local | cbroglie | text/template + html | html/template |
| --- | ---: | ---: | ---: | ---: |
| Literal | 49.64 | 54.46 | 55.82 | 59.32 |
| Value | 116.6 | 187.7 | 441.4 | 451.3 |
| RepeatedValues | 807.8 | 2069 | 5760 | 6117 |
| Escaped | 205.1 | 415.8 | 665.1 | 626 |
| EscapeDense | 1789 | 5366 | 5569 | 5091 |
| Unescaped | 104.9 | 142.3 | 163.8 | 404.1 |
| Numbers | 250.4 | 467.6 | 1335 | 1421 |
| MissingValue | 112.2 | 107.2 | 131.6 | 423.4 |
| Section | 193.8 | 335.3 | 525 | 546.8 |
| Inverted | 130 | 185.3 | 321.7 | 337.8 |
| LargeTemplate | 5935 | 17964 | 49065 | 48922 |
| List10 | 1046 | 2079 | 4182 | 4230 |
| List100 | 9476 | 18670 | 41067 | 40786 |
| NestedSections | 374.8 | 686.7 | 1008 | 1048 |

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

Raw samples: [render](results/cbroglie-stdlib-render.txt).

## Parsing

Each operation parses resident source. Fixture construction and validation are excluded. HTML contextual escaping occurs during execution and is excluded here. List10 and List100 share template source, so their parse work is the same despite different rendering data sizes.

| Workload | Local | cbroglie | text/template + html | html/template |
| --- | ---: | ---: | ---: | ---: |
| Literal | 57.7 | 129.2 | 820.8 | 1097 |
| Value | 165.8 | 243 | 1550 | 1530 |
| RepeatedValues | 1259 | 1695 | 11001 | 6976 |
| Escaped | 172.1 | 248.9 | 1530 | 1525 |
| EscapeDense | 93.17 | 245.6 | 1349 | 1350 |
| Unescaped | 97.43 | 264.9 | 1083 | 1351 |
| Numbers | 319 | 436 | 2752 | 2222 |
| MissingValue | 177.5 | 248.2 | 2099 | 1542 |
| Section | 366.8 | 464.1 | 2132 | 2147 |
| Inverted | 251 | 342 | 1615 | 1906 |
| LargeTemplate | 9581 | 11977 | 90198 | 52686 |
| List10 | 375.4 | 474.9 | 2161 | 2176 |
| List100 | 373.8 | 480.9 | 2169 | 2174 |
| NestedSections | 470.9 | 673.5 | 2680 | 2688 |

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

Raw samples: [parse](results/cbroglie-stdlib-parse.txt).

## Parsing plus first rendering

Each operation parses a fresh template and renders an owned string, including local encoder construction and the HTML template's first execution. Source and data setup remain excluded.

| Workload | Local | cbroglie | text/template + html | html/template |
| --- | ---: | ---: | ---: | ---: |
| Literal | 135.8 | 183.5 | 886.8 | 5045 |
| Value | 457.3 | 465.3 | 2062 | 6418 |
| RepeatedValues | 2267 | 4061 | 17663 | 22325 |
| Escaped | 544.8 | 687 | 2289 | 6656 |
| EscapeDense | 2108 | 5773 | 7150 | 10776 |
| Unescaped | 365 | 425.4 | 1256 | 6078 |
| Numbers | 883.4 | 992.1 | 4367 | 8620 |
| MissingValue | 402.1 | 367.8 | 2281 | 6415 |
| Section | 747.5 | 854.1 | 2783 | 7190 |
| Inverted | 572 | 535.8 | 1995 | 6361 |
| LargeTemplate | 15774 | 29796 | 137987 | 144844 |
| List10 | 1818 | 2620 | 6693 | 11849 |
| List100 | 10287 | 19623 | 44227 | 48873 |
| NestedSections | 1189 | 1359 | 3827 | 9041 |

| Workload | Local | cbroglie | text/template + html | html/template |
| --- | ---: | ---: | ---: | ---: |
| Literal | 176 / 5 | 368 / 10 | 2776 / 23 | 10256 / 60 |
| Value | 742 / 15 | 640 / 22 | 3448 / 45 | 11584 / 86 |
| RepeatedValues | 2378 / 62 | 5568 / 164 | 13152 / 334 | 26089 / 415 |
| Escaped | 806 / 15 | 1080 / 29 | 3808 / 52 | 11856 / 89 |
| EscapeDense | 2647 / 11 | 10360 / 32 | 10792 / 50 | 17176 / 83 |
| Unescaped | 614 / 11 | 624 / 18 | 3024 / 30 | 11336 / 78 |
| Numbers | 1243 / 24 | 1128 / 40 | 4632 / 83 | 12928 / 128 |
| MissingValue | 608 / 13 | 608 / 19 | 3696 / 49 | 11568 / 85 |
| Section | 1098 / 21 | 1136 / 38 | 3864 / 57 | 12000 / 98 |
| Inverted | 946 / 16 | 848 / 26 | 3312 / 40 | 10792 / 77 |
| LargeTemplate | 18604 / 402 | 42658 / 1179 | 96268 / 2472 | 151639 / 2789 |
| List10 | 1547 / 25 | 2696 / 89 | 5384 / 116 | 15328 / 178 |
| List100 | 2923 / 25 | 18008 / 546 | 20328 / 660 | 33153 / 812 |
| NestedSections | 1411 / 27 | 1704 / 57 | 4304 / 73 | 13992 / 127 |

Raw samples: [parse-render](results/cbroglie-stdlib-parse-render.txt).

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

The root README also records fresh [local reflection samples](results/cbroglie-stdlib-reflection.txt), measured with `GOMAXPROCS=1 go test -run '^$' -bench '^BenchmarkEncoderReflection' -benchmem -benchtime=200ms -count=5 -cpu=1 .` from the repository root. Those io.Discard fixtures have different ownership costs and are not part of the four-engine table.

## Validation

Normal tests and fresh race tests passed for the benchmark fixtures; all 168 parse/render/combined engine cases passed the one-iteration smoke check. Both modules passed go vet, and the root suite passed fresh normal tests and its CI-style combined race/coverage run at 100.0% (700/700 statements). The root module still has no external module dependencies. Formatting, diff whitespace, fixture output checks, raw sample counts, and changed documentation links were verified.
