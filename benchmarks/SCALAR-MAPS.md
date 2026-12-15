# Direct scalar map lookups

Step 1 of the optimization series. Baseline production revision: `a00ca7b`. Optimized production and benchmark revision: `517df23f39b7e9ad9472fbe96a2b6e30c6c7c720`.

Apple M3, macOS 26.5.2, Go 1.27.3 darwin/arm64, default GC and memory-limit settings. Tables show medians of five 200 ms samples at one Go CPU, run sequentially without race or coverage instrumentation. Small differences do not establish statistical significance; results describe these fixtures and this host. Negative reductions indicate slower samples.

Each fixture validates output before timing, then reuses its parsed template, data, and encoder writing to io.Discard. Parsing, output-string ownership, and caller setup are excluded. Dotted and named-map fixtures measure the fallback paths. The Path flag fits in the existing syntax.Value padding; it adds no per-token allocation.

| Workload | Before ns/op | After ns/op | Time reduction | Before B/op / allocs | After B/op / allocs |
| --- | ---: | ---: | ---: | ---: | ---: |
| Encoder/Strings | 368.3 | 364.2 | 1.1% | 0 / 0 | 0 / 0 |
| Encoder/StringMap | 38.54 | 38.12 | 1.1% | 0 / 0 | 0 / 0 |
| Encoder/BytesMap | 39.22 | 38.59 | 1.6% | 0 / 0 | 0 / 0 |
| Encoder/Numbers | 115.2 | 115.5 | -0.3% | 0 / 0 | 0 / 0 |
| Encoder/List100 | 8462 | 5782 | 31.7% | 0 / 0 | 0 / 0 |
| Encoder/PrimitiveList | 154.5 | 153 | 1.0% | 0 / 0 | 0 / 0 |
| EncoderReflection/Struct | 126.5 | 126.8 | -0.2% | 0 / 0 | 0 / 0 |
| EncoderReflection/StructPointer | 130.9 | 131.7 | -0.6% | 0 / 0 | 0 / 0 |
| EncoderReflection/TypedList100 | 4765 | 4793 | -0.6% | 0 / 0 | 0 / 0 |
| EncoderReflection/ProviderList100 | 4137 | 4166 | -0.7% | 0 / 0 | 0 / 0 |
| EncoderReflection/RawMap | 141.3 | 95.39 | 32.5% | 0 / 0 | 0 / 0 |
| EncoderReflection/Provider | 68.36 | 68.62 | -0.4% | 0 / 0 | 0 / 0 |
| EncoderReflection/Array | 187.6 | 188.3 | -0.4% | 0 / 0 | 0 / 0 |
| EncoderScalarMaps/Strings | 884 | 353.6 | 60.0% | 256 / 16 | 0 / 0 |
| EncoderScalarMaps/Bytes | 1012 | 353.2 | 65.1% | 384 / 16 | 0 / 0 |
| EncoderScalarMaps/Interfaces | 708.6 | 361 | 49.1% | 0 / 0 | 0 / 0 |
| EncoderScalarMaps/Named | 1199 | 1235 | -3.0% | 256 / 16 | 256 / 16 |
| EncoderScalarMaps/Dotted | 1561 | 1614 | -3.4% | 0 / 0 | 0 / 0 |
| EncoderScalarMaps/ExactDotted | 698.7 | 700.6 | -0.3% | 0 / 0 | 0 / 0 |

The fast path applies only to undotted scalar keys in map[string]interface{}, map[string]string, and map[string][]byte. Dotted keys, including the current-context dot, retain the existing lookup path; named maps retain reflection. No data values are cached between renders. String and byte map fixtures drop 16 allocations to zero. The dotted fallback measured about 3% slower and the exact dotted fixture was effectively unchanged; all guard values are reported rather than treating small differences as significance.

Raw samples: [before](results/scalar-maps-before.txt), [after](results/scalar-maps-after.txt).

## Reproduction

Archive `a00ca7b`, then copy these benchmark-bearing files from `517df23f39b7e9ad9472fbe96a2b6e30c6c7c720` into that archive: `encoder_test.go`. Setup and behavior-test assertions are outside benchmark timing. Run the same command in each checkout, sequentially:

```sh
go test -run '^$' -bench '^BenchmarkEncoderScalarMaps$|^BenchmarkEncoder$|^BenchmarkEncoderReflection$' -benchmem -benchtime=200ms -count=5 -cpu=1 .
```

## Validation

Both normal and race-enabled root tests, `make lint` (formatting, vet, staticcheck, gopls), comparison-module race tests and vet, and all 168 comparison benchmark smoke cases passed. Combined root statement coverage is 100.0% (709/709). No external library dependencies were added.
