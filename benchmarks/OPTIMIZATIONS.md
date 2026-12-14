# Allocation optimization pass: 2026-12-14

Library revisions: `0d37077` before and `cf0e4f4` after. The comparison harness is unchanged from `0d37077`. The new root `BenchmarkEncoder` was copied into the baseline checkout for the writer-only comparison.

Measurements use an Apple M3, macOS 26.5.2, Go 1.27.3 darwin/arm64, default GC and memory-limit settings, one Go CPU, and five 200 ms samples. Before and after runs were performed sequentially on the same host, without race or coverage instrumentation. Tables show sample medians; timing variation is host-specific and no statistical significance is claimed.

## Changes

- Strings go directly to the output buffer. Escaping shares one byte scanner for strings and byte slices.
- Numeric and boolean formatting appends into the output buffer's available capacity.
- Provider callbacks pass through the render stack rather than being stored in a pooled renderer, removing bound-method allocations. The existing `ForEach` guard remains.
- Parser keys are copied directly into strings, removing the temporary key buffer and its pool. Steady-state parsing allocation counts are unchanged.

Public APIs, escaping entities, numeric formatting, and error behavior are preserved. No dependencies or unsafe conversions were added.

## Rendering to an owned string

These are the existing comparison workloads with the local encoder writing to a reset `strings.Builder`. Encoder construction and fixture setup are outside timing; each iteration owns its result string. The remaining single allocation in scalar workloads is output ownership.

| Workload | Before ns/op | After ns/op | Before B/op | After B/op | Before allocs/op | After allocs/op |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Literal | 42.7 | 43.2 | 16 | 16 | 1 | 1 |
| Value | 98.1 | 68.6 | 40 | 16 | 3 | 1 |
| RepeatedValues | 561.5 | 399.2 | 256 | 112 | 18 | 1 |
| Escaped | 184.3 | 152.3 | 128 | 80 | 3 | 1 |
| EscapeDense | 2454.0 | 2462.0 | 2448 | 2048 | 3 | 1 |
| Unescaped | 86.4 | 58.5 | 48 | 16 | 3 | 1 |
| Numbers | 184.1 | 146.9 | 56 | 16 | 5 | 1 |
| MissingValue | 71.7 | 56.5 | 32 | 16 | 2 | 1 |
| Section | 136.4 | 102.5 | 56 | 16 | 4 | 1 |
| Inverted | 93.7 | 75.7 | 40 | 8 | 3 | 1 |
| LargeTemplate | 4522.0 | 2814.0 | 4112 | 3072 | 130 | 1 |
| List10 | 875.9 | 621.2 | 600 | 344 | 24 | 3 |
| List100 | 7580.0 | 5150.0 | 5768 | 3352 | 204 | 3 |
| NestedSections | 282.1 | 243.4 | 152 | 72 | 9 | 3 |

## Rendering to a reusable writer

`BenchmarkEncoder` validates output before timing and then reuses an encoder with `io.Discard`. Parsing and data setup are excluded. These measurements show steady-state rendering costs without allocating an owned output string; cold buffer/renderer pool misses and output growth can still allocate.

| Workload | Before ns/op | After ns/op | Before B/op | After B/op | Before allocs/op | After allocs/op |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Strings | 527.2 | 361.9 | 144 | 0 | 17 | 0 |
| StringMap | 84.3 | 77.4 | 48 | 32 | 3 | 2 |
| BytesMap | 77.7 | 68.1 | 40 | 24 | 2 | 1 |
| Numbers | 166.9 | 126.2 | 40 | 0 | 4 | 0 |
| List100 | 7267.0 | 4872.0 | 4232 | 1816 | 203 | 2 |
| PrimitiveList | 265.0 | 223.1 | 208 | 144 | 11 | 7 |

String and byte map adapters still allocate when exposing byte values through their public lookup API. Lists still materialize provider slices, and primitive lists still box scalar values. Their existing behavior is retained. These results do not establish allocation-free rendering for every supported data type.

## Reproduction and raw samples

From the optimized checkout, create a baseline checkout and copy the new benchmark into it:

```sh
git worktree add --detach /tmp/mustache-before 0d37077
cp encoder_test.go /tmp/mustache-before/encoder_test.go
```

Run each command in both checkouts, redirecting to separate before/after result files. Run the measurements sequentially:

```sh
# From the checkout root:
GOMAXPROCS=1 go test -run '^$' -bench '^BenchmarkEncoder$' -benchmem -benchtime=200ms -count=5 -cpu=1 .

# From its benchmarks directory:
GOMAXPROCS=1 go test -run '^$' -bench '/.*/Local$' -benchmem -benchtime=200ms -count=5 -cpu=1 ./...
```

The comparison results include every local parse, render, and combined workload. Hoisie was not remeasured because this pass compares the local library against itself. Parsing timings vary in both directions across fixtures; allocation reductions come from rendering. File I/O, failure paths, concurrent throughput, and cold-start latency are not measured.

Raw samples:

- Comparison workloads: [before](results/allocations-optimization-before.txt), [after](results/allocations-optimization-after.txt).
- Reusable writer workloads: [before](results/allocations-encoder-before.txt), [after](results/allocations-encoder-after.txt).
