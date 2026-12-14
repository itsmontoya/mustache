# Rendering and parsing optimizations: 2026-12-14

Baseline library revision: `98b883e`. Optimized production revision: `69e2cf8`. New benchmark fixtures were copied into an archive of the baseline without changing its production code. The comparison module's harness and pinned hoisie dependency are unchanged.

Measurements use an Apple M3, macOS 26.5.2, Go 1.27.3 darwin/arm64, default GC and memory-limit settings, and five 200 ms samples. Serial runs use one Go CPU. Before and after measurements ran sequentially without race or coverage instrumentation. Tables report sample medians; small differences do not establish statistical significance or predict performance on other hosts.

## Changes

- Common string-keyed maps use direct key lookups. Interface-valued maps avoid reflection's per-lookup value allocation. Other map types retain reflection and converted-key caching.
- StringMap and BytesMap interpolate scalar values directly. Their exported Get methods retain their byte-slice return behavior, including StringMap's independent copy and BytesMap's shared slice.
- Struct fields and homogeneous collection elements lazily retain type descriptions through atomic pointers. Interface contents remain dynamic, and metadata never retains data instances.
- Root and section render helpers reuse validation performed by their callers.
- Reflected lists reuse one child renderer. Provider invocations receive separate renderers and keep their ForEach guards.
- Literal parsing skips runs of ordinary text and omits empty text tokens. One section-boundary index is shared by inline child parsers, removing repeated body scans. An integer stack supports nesting beyond the former byte counter's range; tests include 512 levels. Legacy mismatched section names and unfinished-tag behavior remain unchanged.
- Partials share a parsed snapshot per resolved path within each Parse call. Separate Parse calls reload files. Recursive partial inclusion returns a wrapped syntax error with its path.
- The shared rendering pool discards buffers above 64 KiB capacity. A pool explicitly constructed with a larger initial size retains at least that size.
- Escaping reserves output capacity once and expands copied input backward. Numeric entities remain unchanged, byte inputs avoid string-conversion allocations, and overlapping input/output buffers remain safe.

The implementation uses only the standard library and no unsafe conversions. Encoder rendering errors still leave the writer untouched. Dotted map paths retain exact-key precedence, including exact keys with nil values; pointer cycles, provider priority, mutable data reuse, and operational error causes retain their existing handling.

## Rendering to a reusable writer

These root fixtures validate output, reuse parsed templates and preconstructed data, and write to io.Discard. They exclude parsing and ownership of an output string. Numbers are ns/op.

| Workload | Before | After | Before B/op | After B/op | Before allocs/op | After allocs/op |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Strings | 354.7 | 352.4 | 0 | 0 | 0 | 0 |
| StringMap | 73.29 | 39.54 | 32 | 0 | 2 | 0 |
| BytesMap | 75.44 | 38.68 | 24 | 0 | 1 | 0 |
| Numbers | 126.6 | 111.9 | 0 | 0 | 0 | 0 |
| List100, raw-map elements | 15159 | 8401 | 1600 | 0 | 100 | 0 |
| PrimitiveList | 193.4 | 154.9 | 0 | 0 | 0 | 0 |
| Struct | 155.9 | 125.6 | 0 | 0 | 0 | 0 |
| StructPointer | 169.5 | 131.3 | 0 | 0 | 0 | 0 |
| TypedList100 | 8197 | 4743 | 0 | 0 | 0 | 0 |
| ProviderList100 | 5401 | 4218 | 0 | 0 | 0 | 0 |
| RawMap | 238 | 143.1 | 32 | 0 | 2 | 0 |
| Provider | 72.53 | 67.4 | 0 | 0 | 0 | 0 |
| Array | 251.7 | 188 | 0 | 0 | 0 | 0 |
| Cold parse plus first struct render | 1104 | 1095 | 2219 | 2123 | 30 | 31 |

Strings renders 16 short values through InterfaceMap and measured 0.6% faster. Small timing differences remain subject to variation. The cold workload adds one allocation overall while using fewer bytes. Raw maps of strings or bytes still box selected values; arbitrary map types still allocate through MapIndex. Pool misses, growth, caller boxing, and complex formatting can also allocate.

Raw samples: [before](results/rendering-root-before.txt), [after](results/rendering-root-after.txt).

## Rendering to an owned string

The unchanged comparison harness renders the same raw maps and lists to owned strings. Warm-up and correctness checks are outside the timer; each operation includes output ownership. Every optimized fixture allocates once for its output. Numbers are ns/op.

| Workload | Before | After | Before B/op | After B/op | Before allocs/op | After allocs/op |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Literal | 57.5 | 51.24 | 16 | 16 | 1 | 1 |
| Value | 161.2 | 118.7 | 32 | 16 | 2 | 1 |
| RepeatedValues | 1472 | 810.3 | 368 | 112 | 17 | 1 |
| Escaped | 253.1 | 205.2 | 96 | 80 | 2 | 1 |
| EscapeDense | 2621 | 1887 | 2064 | 2048 | 2 | 1 |
| Unescaped | 149.7 | 107.4 | 32 | 16 | 2 | 1 |
| Numbers | 422 | 255.3 | 64 | 16 | 4 | 1 |
| MissingValue | 113.4 | 103.6 | 16 | 16 | 1 | 1 |
| Section | 268.8 | 201.9 | 48 | 16 | 3 | 1 |
| Inverted | 178.8 | 130.4 | 24 | 8 | 2 | 1 |
| LargeTemplate | 11704 | 5843 | 5120 | 3072 | 129 | 1 |
| List10 | 1714 | 1031 | 336 | 160 | 12 | 1 |
| List100 | 16143 | 9486 | 3152 | 1536 | 102 | 1 |
| NestedSections | 588.1 | 388.8 | 80 | 16 | 5 | 1 |

Raw samples: [local before](results/rendering-comparison-before.txt), [after with a hoisie control](results/rendering-comparison-after.txt). The root README presents the current local/hoisie comparison; their escaping representations have different output lengths.

## Escaping

These direct-helper fixtures reuse a bytes.Buffer after validation. Plain input is 640 bytes; sparse input adds one trailing special character. Dense input is 384 special bytes and produces 1920 output bytes. Numbers are ns/op.

| Workload | Before | After | Before B/op | After B/op | Before allocs/op | After allocs/op |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Plain string | 396.3 | 363.6 | 0 | 0 | 0 | 0 |
| Plain bytes | 443.8 | 408.9 | 640 | 0 | 1 | 0 |
| Sparse string | 400 | 365 | 0 | 0 | 0 | 0 |
| Sparse bytes | 455.3 | 365.5 | 640 | 0 | 1 | 0 |
| Dense string | 2247 | 1494 | 0 | 0 | 0 | 0 |
| Dense bytes | 2509 | 1505 | 0 | 0 | 0 | 0 |

These samples are included in the root result files above. Tests cover all entities, Unicode and binary bytes, input immutability, output growth, and input borrowed from available buffer capacity.

## Parsing and partials

These internal syntax benchmarks parse resident source and exclude the root Template wrapper and reflection cache. Nested fixtures have a fixed 4096-byte literal body surrounded by the specified number of sections. Partial fixtures repeat one small file, including open/read/close work with a warmed OS cache. Numbers are ns/op.

| Workload | Before | After | Before B/op | After B/op | Before allocs/op | After allocs/op |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Literal, 64 bytes | 92.43 | 29.17 | 32 | 32 | 2 | 2 |
| Literal, 4096 bytes | 4141 | 79.37 | 32 | 32 | 2 | 2 |
| Literal, 65536 bytes | 66516 | 739.4 | 32 | 32 | 2 | 2 |
| Nested, depth 1 | 6280 | 301.2 | 168 | 376 | 7 | 7 |
| Nested, depth 16 | 40130 | 2542 | 2208 | 3272 | 82 | 59 |
| Nested, depth 64 | 169091 | 9998 | 8736 | 13320 | 322 | 209 |
| Nested, depth 128 | 390963 | 20137 | 17440 | 26536 | 642 | 404 |
| Partial, one reference | 10419 | 10810 | 1096 | 1312 | 17 | 18 |
| Partial, 16 references | 166257 | 13619 | 17776 | 3292 | 246 | 52 |
| Partial, 64 references | 663321 | 22477 | 71536 | 9756 | 968 | 150 |

The section-boundary index allocates additional temporary bytes, trading that space for substantially less rescanning. The single-partial fixture adds cache bookkeeping and measured 3.8% slower; repeated references amortize that cost. Parsing remains recursive, and its existing incomplete syntax validation remains documented. An exploratory comparison of 38,778 deterministic generated source strings against the baseline found no differences in output or errors; it supplements the committed regression tests rather than establishing full syntax conformance.

Raw samples: [before](results/rendering-syntax-before.txt), [after](results/rendering-syntax-after.txt).

## Buffer retention

The pool benchmark writes preconstructed strings into reusable buffers. Limiting capacity leaves the smaller fixtures unchanged in allocation count and deliberately allocates for repeated oversized output. Numbers are ns/op.

| Output bytes | Before | After | Before B/op | After B/op | Before allocs/op | After allocs/op |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| 1024 | 19.32 | 19.34 | 0 | 0 | 0 | 0 |
| 65536 | 804.6 | 773.4 | 0 | 0 | 0 | 0 |
| 1048576 | 18323 | 50829 | 0 | 1048733 | 0 | 3 |

The 64 KiB limit is a fixed default rather than a workload-specific optimum. It bounds each retained buffer's capacity, not the total number of buffers used by concurrent encoders. Applications that repeatedly render large outputs exchange buffer reuse for lower retained capacity. Pool contents remain subject to GC eviction.

Raw samples: [before](results/rendering-buffer-before.txt), [after](results/rendering-buffer-after.txt).

## Parallel rendering

Each fixture shares an immutable warmed template and data, with one encoder per benchmark worker. Sixteen identical string fields are rendered to io.Discard. Values are aggregate ns/op at the specified Go CPU setting; they are not individual request latencies. All after fixtures allocate zero bytes and zero objects per operation. The before raw-map fixture allocates 256 B in 16 objects at each CPU setting.

| Workload | Before, 1 CPU | After, 1 CPU | Before, 4 CPUs | After, 4 CPUs | Before, 8 CPUs | After, 8 CPUs |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Provider | 330.5 | 285.5 | 90.32 | 75.03 | 70.5 | 58.17 |
| Struct | 874.8 | 568.2 | 228 | 149.1 | 189.1 | 118.3 |
| RawMap | 1435 | 695.6 | 379 | 206.6 | 405.7 | 158.3 |

These small read-only workloads do not measure simultaneous data mutation, concurrent cold-start bursts, or scaling on other CPU architectures.

Raw samples: [before](results/rendering-parallel-before.txt), [after](results/rendering-parallel-after.txt).

## Reproduction

Create a baseline archive from the repository root and copy the benchmark-bearing test files. The copied behavior tests are not run against the baseline:

```sh
mkdir -p /tmp/mustache-rendering-before
git archive 98b883e | tar -x -C /tmp/mustache-rendering-before
cp encoder_test.go utils_test.go /tmp/mustache-rendering-before/
cp internal/syntax/parser_test.go internal/syntax/utils_test.go /tmp/mustache-rendering-before/internal/syntax/
```

For the buffer benchmark, copy only BenchmarkPool and its imports into a baseline test file:

```sh
python3 - <<'PY'
from pathlib import Path
source = Path('internal/buffer/pool_test.go').read_text()
start = source.index('func BenchmarkPool(')
end = source.find('\nfunc ', start + 1)
if end < 0:
    end = len(source)
target = Path('/tmp/mustache-rendering-before/internal/buffer/benchmark_test.go')
target.write_text('package buffer\nimport ("strconv"; "strings"; "testing")\n' + source[start:end])
PY
```

Run each command in the baseline and optimized checkouts sequentially, saving distinct result files:

```sh
GOMAXPROCS=1 go test -run '^$' -bench '^BenchmarkEncoder$|^BenchmarkEncoderReflection$|^BenchmarkEncoderReflectionCold$|^BenchmarkEscaping$' -benchmem -benchtime=200ms -count=5 -cpu=1 .
GOMAXPROCS=1 go test -run '^$' -bench . -benchmem -benchtime=200ms -count=5 -cpu=1 ./internal/syntax
GOMAXPROCS=1 go test -run '^$' -bench . -benchmem -benchtime=200ms -count=5 -cpu=1 ./internal/buffer
go test -run '^$' -bench '^BenchmarkEncoderParallel$' -benchmem -benchtime=200ms -count=5 -cpu=1,4,8 .
```

From each checkout's benchmarks directory, run the owned-output comparison. The baseline run selects Local; the optimized run also measures the pinned hoisie control:

```sh
# Baseline:
GOMAXPROCS=1 go test -run '^$' -bench '^BenchmarkRender$/.*/Local$' -benchmem -benchtime=200ms -count=5 -cpu=1 .
# Optimized checkout:
GOMAXPROCS=1 go test -run '^$' -bench '^BenchmarkRender$' -benchmem -benchtime=200ms -count=5 -cpu=1 .
```

## Validation

Both modules passed fresh tests, race checks, and go vet. The root CI-style combined race/coverage run measured 99.4% statement coverage (703 of 707 statements); [TESTING.md](../TESTING.md) records the four uncovered defensive/legacy statements. Formatting, diff whitespace checks, and the root standard-library-only module check passed. All comparison fixtures passed the one-iteration parsing, rendering, and combined benchmark smoke check. The generated parser comparison also matched baseline output and errors for all 38,778 cases.
