# Resolved context lookups

Step 4 of the optimization series. Baseline production revision: `c85ca0d`. Optimized production and benchmark revision: `d0e3878d17d0f1d53cda2b2f03c1b82d3792e470`.

Apple M3, macOS 26.5.2, Go 1.27.3 darwin/arm64, default GC and memory-limit settings. Tables show medians of five 200 ms samples at one Go CPU, run sequentially without race or coverage instrumentation. Small differences do not establish statistical significance; results describe these fixtures and this host. Negative reductions indicate slower samples.

The benchmark fixtures already exist unchanged in the baseline. Each validates output before timing, then reuses parsed templates, preconstructed data, and encoders writing to io.Discard. Parsing and owned-output allocation are excluded. The common raw scalar map shortcuts from step 1 remain guard workloads rather than targets of this change.

| Workload | Before ns/op | After ns/op | Time reduction | Before B/op / allocs | After B/op / allocs |
| --- | ---: | ---: | ---: | ---: | ---: |
| Encoder/Strings | 346.4 | 353.3 | -2.0% | 0 / 0 | 0 / 0 |
| Encoder/StringMap | 38.21 | 38.4 | -0.5% | 0 / 0 | 0 / 0 |
| Encoder/BytesMap | 37.44 | 39.22 | -4.8% | 0 / 0 | 0 / 0 |
| Encoder/Numbers | 113.9 | 115.4 | -1.3% | 0 / 0 | 0 / 0 |
| Encoder/List100 | 5594 | 5730 | -2.4% | 0 / 0 | 0 / 0 |
| Encoder/PrimitiveList | 151.3 | 152.5 | -0.8% | 0 / 0 | 0 / 0 |
| EncoderReflection/Struct | 124.7 | 116.9 | 6.3% | 0 / 0 | 0 / 0 |
| EncoderReflection/StructPointer | 131.7 | 121.1 | 8.0% | 0 / 0 | 0 / 0 |
| EncoderReflection/TypedList100 | 4660 | 4295 | 7.8% | 0 / 0 | 0 / 0 |
| EncoderReflection/ProviderList100 | 2969 | 3025 | -1.9% | 0 / 0 | 0 / 0 |
| EncoderReflection/RawMap | 93.42 | 94.57 | -1.2% | 0 / 0 | 0 / 0 |
| EncoderReflection/Provider | 67.33 | 67.94 | -0.9% | 0 / 0 | 0 / 0 |
| EncoderReflection/Array | 187.9 | 189.4 | -0.8% | 0 / 0 | 0 / 0 |
| EncoderScalarMaps/Strings | 324.9 | 326.8 | -0.6% | 0 / 0 | 0 / 0 |
| EncoderScalarMaps/Bytes | 332.8 | 329.8 | 0.9% | 0 / 0 | 0 / 0 |
| EncoderScalarMaps/Interfaces | 338.1 | 338.6 | -0.1% | 0 / 0 | 0 / 0 |
| EncoderScalarMaps/Named | 1227 | 1171 | 4.6% | 256 / 16 | 256 / 16 |
| EncoderScalarMaps/Dotted | 1550 | 1510 | 2.6% | 0 / 0 | 0 / 0 |
| EncoderScalarMaps/ExactDotted | 701.1 | 636.4 | 9.2% | 0 / 0 | 0 / 0 |

Struct, struct-pointer, and typed-list workloads improve about 6–8%; exact dotted lookups improve about 9%. Raw interface maps already use the scalar shortcut and change little. All guard results are included, including small slower samples. General Lookup retains its original current-key behavior and cycle guard, and dotted descendants still use general resolution. No cache scope or data retention policy changes.

Raw samples: [before](results/resolved-lookups-before.txt), [after](results/resolved-lookups-after.txt).

## Reproduction

Archive `c85ca0d` and compare it with `d0e3878`. The benchmark fixtures are unchanged between these revisions, so no harness files need copying. Setup and behavior-test assertions are outside benchmark timing. Run the same command in each checkout, sequentially:

```sh
go test -run '^$' -bench '^BenchmarkEncoder$|^BenchmarkEncoderReflection$|^BenchmarkEncoderScalarMaps$' -benchmem -benchtime=200ms -count=5 -cpu=1 .
```

## Validation

Both normal and race-enabled root tests, `make lint` (formatting, vet, staticcheck, gopls), comparison-module race tests and vet, and all 168 comparison benchmark smoke cases passed. Combined root statement coverage is 100.0% (719/719). No external library dependencies were added.
