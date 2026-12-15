# Opt-in encoder buffer retention

Step 5 of the optimization series. Baseline production revision: `810bb5b`. Optimized production and benchmark revision: `17cc24efef0138768ddf6b0e1fd359432b0d913e`.

Apple M3, macOS 26.5.2, Go 1.27.3 darwin/arm64, default GC and memory-limit settings. Tables show medians of five 200 ms samples at one Go CPU, run sequentially without race or coverage instrumentation. Small differences do not establish statistical significance; results describe these fixtures and this host. Negative reductions indicate slower samples.

Each fixture validates output before timing, then reuses its template, input, and encoder writing to io.Discard. Configuration, pool setup, warm-up, and owned-output allocation are excluded. The old baseline has only the default policy. For each Retain256KiB row, the before column uses that fixture's measured Default result from the old revision; the after column uses the new opt-in setting. Raw baseline samples retain their original Default names, without duplication. Default rows directly compare old and new defaults.

| Workload | Before ns/op | After ns/op | Time reduction | Before B/op / allocs | After B/op / allocs |
| --- | ---: | ---: | ---: | ---: | ---: |
| Encoder/Strings | 350.4 | 352.3 | -0.5% | 0 / 0 | 0 / 0 |
| Encoder/StringMap | 38.37 | 37.49 | 2.3% | 0 / 0 | 0 / 0 |
| Encoder/BytesMap | 38.49 | 37.78 | 1.8% | 0 / 0 | 0 / 0 |
| Encoder/Numbers | 115.3 | 115.2 | 0.1% | 0 / 0 | 0 / 0 |
| Encoder/List100 | 5688 | 5562 | 2.2% | 0 / 0 | 0 / 0 |
| Encoder/PrimitiveList | 152 | 151.9 | 0.1% | 0 / 0 | 0 / 0 |
| EncoderBufferRetention/Literal32K/Default | 554.7 | 578.4 | -4.3% | 0 / 0 | 0 / 0 |
| EncoderBufferRetention/Literal32K/Retain256KiB | 554.7 | 608.9 | -9.8% | 0 / 0 | 0 / 0 |
| EncoderBufferRetention/Literal64K/Default | 902.6 | 865.9 | 4.1% | 0 / 0 | 0 / 0 |
| EncoderBufferRetention/Literal64K/Retain256KiB | 902.6 | 933.6 | -3.4% | 0 / 0 | 0 / 0 |
| EncoderBufferRetention/Literal64KPlusOne/Default | 3920 | 3917 | 0.1% | 73847 / 3 | 73847 / 3 |
| EncoderBufferRetention/Literal64KPlusOne/Retain256KiB | 3920 | 1039 | 73.5% | 73847 / 3 | 0 / 0 |
| EncoderBufferRetention/Literal128K/Default | 7303 | 7320 | -0.2% | 131197 / 3 | 131197 / 3 |
| EncoderBufferRetention/Literal128K/Retain256KiB | 7303 | 1536 | 79.0% | 131197 / 3 | 0 / 0 |
| EncoderBufferRetention/Escaped128K/Default | 45819 | 46531 | -1.6% | 131196 / 3 | 131196 / 3 |
| EncoderBufferRetention/Escaped128K/Retain256KiB | 45819 | 40688 | 11.2% | 131196 / 3 | 0 / 0 |

At 128 KiB, opting in removes three allocations (about 131 KiB/op) and reduces literal rendering by about 79%; escaped plain-text output improves about 11%. The 64-KiB-plus-one boundary improves about 73%. Outputs already fitting the default cap do not benefit and some configured small-output samples are slower. The default capacity remains 64 KiB and has no material change on existing small encoder guard fixtures. Limits apply to buffer capacity, including allocator rounding, rather than output length. Buffers may still be evicted by GC. A larger limit trades reduced allocation for more retained memory across encoders and pool state; it is not a total memory cap.

Raw samples: [before](results/buffer-retention-before.txt), [after](results/buffer-retention-after.txt).

## Reproduction

The baseline predates the retention API. From a checkout containing this report, append the [compatible default-only benchmark](fixtures/buffer-retention-before_test.go.txt) to the baseline's existing test file. It uses the same fixture construction, validation, warm-up, and timed Encode loop, omitting the unavailable configuration call. The optimized benchmark additionally selects the new setting before timing.

```sh
mkdir -p /tmp/mustache-buffer-before
git archive 810bb5b | tar -x -C /tmp/mustache-buffer-before
cat benchmarks/fixtures/buffer-retention-before_test.go.txt >> /tmp/mustache-buffer-before/encoder_test.go

# Run in /tmp/mustache-buffer-before, then at optimized revision 17cc24e:
go test -run '^$' -bench '^BenchmarkEncoder$|^BenchmarkEncoderBufferRetention$' -benchmem -benchtime=200ms -count=5 -cpu=1 .
```

For configured rows, the comparison table uses the corresponding baseline Default measurement as the before value. That data reuse is explicit; the raw files keep all original names and samples.

## Validation

Both normal and race-enabled root tests, `make lint` (formatting, vet, staticcheck, gopls), comparison-module race tests and vet, and all 168 comparison benchmark smoke cases passed. Combined root statement coverage is 100.0% (731/731). No external library dependencies were added.
