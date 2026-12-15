# Escape character table

Step 2 of the optimization series. Baseline production revision: `ac521d6`. Optimized production and benchmark revision: `a1a9d047cdff9677c144700fa80e4cb7a43526ea`.

Apple M3, macOS 26.5.2, Go 1.27.3 darwin/arm64, default GC and memory-limit settings. Tables show medians of five 200 ms samples at one Go CPU, run sequentially without race or coverage instrumentation. Small differences do not establish statistical significance; results describe these fixtures and this host. Negative reductions indicate slower samples.

Escaping fixtures validate output then reuse a bytes.Buffer, measuring the helper directly for string and byte input. Encoder guard fixtures validate output and reuse a template, encoder, and preconstructed data writing to io.Discard. Parsing, setup, and owned-output allocation are excluded.

| Workload | Before ns/op | After ns/op | Time reduction | Before B/op / allocs | After B/op / allocs |
| --- | ---: | ---: | ---: | ---: | ---: |
| Encoder/Strings | 364.4 | 349.2 | 4.2% | 0 / 0 | 0 / 0 |
| Encoder/StringMap | 38.07 | 37.22 | 2.2% | 0 / 0 | 0 / 0 |
| Encoder/BytesMap | 38.78 | 37.84 | 2.4% | 0 / 0 | 0 / 0 |
| Encoder/Numbers | 118.1 | 116.2 | 1.6% | 0 / 0 | 0 / 0 |
| Encoder/List100 | 5671 | 5603 | 1.2% | 0 / 0 | 0 / 0 |
| Encoder/PrimitiveList | 153.8 | 152.4 | 0.9% | 0 / 0 | 0 / 0 |
| Escaping/Empty/String | 2.886 | 2.913 | -0.9% | 0 / 0 | 0 / 0 |
| Escaping/Empty/Bytes | 3.666 | 3.692 | -0.7% | 0 / 0 | 0 / 0 |
| Escaping/OnePlain/String | 4.647 | 4.445 | 4.3% | 0 / 0 | 0 / 0 |
| Escaping/OnePlain/Bytes | 4.923 | 4.725 | 4.0% | 0 / 0 | 0 / 0 |
| Escaping/ShortPlain/String | 7.074 | 6.038 | 14.6% | 0 / 0 | 0 / 0 |
| Escaping/ShortPlain/Bytes | 7.419 | 6.836 | 7.9% | 0 / 0 | 0 / 0 |
| Escaping/ShortDense/String | 19.37 | 15.63 | 19.3% | 0 / 0 | 0 / 0 |
| Escaping/ShortDense/Bytes | 20.02 | 15.42 | 23.0% | 0 / 0 | 0 / 0 |
| Escaping/Plain/String | 364.6 | 209.3 | 42.6% | 0 / 0 | 0 / 0 |
| Escaping/Plain/Bytes | 364.2 | 212.2 | 41.7% | 0 / 0 | 0 / 0 |
| Escaping/Sparse/String | 370.1 | 266.1 | 28.1% | 0 / 0 | 0 / 0 |
| Escaping/Sparse/Bytes | 367 | 268.6 | 26.8% | 0 / 0 | 0 / 0 |
| Escaping/Dense/String | 1503 | 920.5 | 38.8% | 0 / 0 | 0 / 0 |
| Escaping/Dense/Bytes | 1500 | 916.7 | 38.9% | 0 / 0 | 0 / 0 |

The replacement table uses approximately 4 KiB of static storage on this target and is never mutated after initialization. The backward expansion and overlap handling are unchanged. Plain 640-byte and dense 384-byte input improve substantially; the short-input fixtures improve too. Empty-input changes are below one percent and are not treated as meaningful. All measurements remain zero allocation.

Raw samples: [before](results/escape-table-before.txt), [after](results/escape-table-after.txt).

## Reproduction

Archive `ac521d6`, then copy these benchmark-bearing files from `a1a9d047cdff9677c144700fa80e4cb7a43526ea` into that archive: `utils_test.go`. Setup and behavior-test assertions are outside benchmark timing. Run the same command in each checkout, sequentially:

```sh
go test -run '^$' -bench '^BenchmarkEscaping$|^BenchmarkEncoder$' -benchmem -benchtime=200ms -count=5 -cpu=1 .
```

## Validation

Both normal and race-enabled root tests, `make lint` (formatting, vet, staticcheck, gopls), comparison-module race tests and vet, and all 168 comparison benchmark smoke cases passed. Combined root statement coverage is 100.0% (703/703). No external library dependencies were added.
