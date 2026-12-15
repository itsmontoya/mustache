# Provider list renderer reuse

Step 3 of the optimization series. Baseline production revision: `4745bfb`. Optimized production and benchmark revision: `8825891ff07260ffa88daf2b8d5fb8c468dd3bee`.

Apple M3, macOS 26.5.2, Go 1.27.3 darwin/arm64, default GC and memory-limit settings. Tables show medians of five 200 ms samples at one Go CPU, run sequentially without race or coverage instrumentation. Small differences do not establish statistical significance; results describe these fixtures and this host. Negative reductions indicate slower samples.

Existing fixtures validate output before timing and reuse parsed templates, data, and encoders writing to io.Discard. Setup, parsing, and owned-output allocation are excluded. The provider list uses 100 preconstructed InterfaceMap providers; typed and raw-map lists act as transition-cost guards.

| Workload | Before ns/op | After ns/op | Time reduction | Before B/op / allocs | After B/op / allocs |
| --- | ---: | ---: | ---: | ---: | ---: |
| Encoder/Strings | 355.6 | 355.7 | -0.0% | 0 / 0 | 0 / 0 |
| Encoder/StringMap | 37.74 | 37.99 | -0.7% | 0 / 0 | 0 / 0 |
| Encoder/BytesMap | 38.43 | 38.62 | -0.5% | 0 / 0 | 0 / 0 |
| Encoder/Numbers | 116.5 | 115.3 | 1.0% | 0 / 0 | 0 / 0 |
| Encoder/List100 | 5725 | 5731 | -0.1% | 0 / 0 | 0 / 0 |
| Encoder/PrimitiveList | 151.9 | 154.3 | -1.6% | 0 / 0 | 0 / 0 |
| EncoderReflection/Struct | 126.1 | 127.3 | -1.0% | 0 / 0 | 0 / 0 |
| EncoderReflection/StructPointer | 131.2 | 132.5 | -1.0% | 0 / 0 | 0 / 0 |
| EncoderReflection/TypedList100 | 4716 | 4723 | -0.1% | 0 / 0 | 0 / 0 |
| EncoderReflection/ProviderList100 | 4049 | 3011 | 25.6% | 0 / 0 | 0 / 0 |
| EncoderReflection/RawMap | 94.2 | 94.65 | -0.5% | 0 / 0 | 0 / 0 |
| EncoderReflection/Provider | 67.59 | 67.33 | 0.4% | 0 / 0 | 0 / 0 |
| EncoderReflection/Array | 189.6 | 190 | -0.2% | 0 / 0 | 0 / 0 |

ProviderList100 improves by about 26% without allocations. TypedList100 and raw-map List100 are effectively unchanged. Callback state is reset for each provider, and stale provider state is cleared when a child returns to reflected rendering. Rendering errors still leave the destination untouched, even after earlier list items rendered internally. Small differences in other rows do not establish significance.

Raw samples: [before](results/provider-renderers-before.txt), [after](results/provider-renderers-after.txt).

## Reproduction

Archive `4745bfb`, then copy these benchmark-bearing files from `8825891ff07260ffa88daf2b8d5fb8c468dd3bee` into that archive: `encoder_test.go`, `nil_marshaler_test.go`. Setup and behavior-test assertions are outside benchmark timing. Run the same command in each checkout, sequentially:

```sh
go test -run '^$' -bench '^BenchmarkEncoder$|^BenchmarkEncoderReflection$' -benchmem -benchtime=200ms -count=5 -cpu=1 .
```

## Validation

Both normal and race-enabled root tests, `make lint` (formatting, vet, staticcheck, gopls), comparison-module race tests and vet, and all 168 comparison benchmark smoke cases passed. Combined root statement coverage is 100.0% (714/714). No external library dependencies were added.
