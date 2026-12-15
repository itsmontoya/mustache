# Benchmarks

This module compares `github.com/itsmontoya/mustache`, `github.com/cbroglie/mustache` v1.4.2, Go's `text/template`, and Go's `html/template`. The external version is pinned in [go.mod](go.mod); standard-library versions follow the Go toolchain. The local module is replaced with the parent checkout. Keep this module separate so comparison tooling does not add a dependency to the library.

Run from this directory:

```sh
go test ./...
go test -race ./...
go test -run '^$' -bench . -benchtime=1x ./...
GOMAXPROCS=1 go test -run '^$' -bench . -benchmem -benchtime=200ms -count=5 -cpu=1 ./... > results/comparison.txt
```

Set `GOMAXPROCS=1` in the environment before starting the benchmark process, including when invoking a precompiled test binary. Keep `-cpu=1` (or `-test.cpu=1` for the binary) too. The flag controls benchmark execution but does not give the process the same startup configuration. The [literal investigation](COMPARISON.md#literal-startup-setting-investigation) records a measurable difference when the startup setting was omitted.

The one-iteration run is a correctness smoke check. The repeated run measures steady-state performance without race or coverage instrumentation. Close other intensive workloads and use the same machine, Go version, CPU setting, and benchmark revision when comparing changes. Record results before and after a change; avoid comparing timing from different CI runners.

The suite covers literal text, scalar and repeated values, sparse and dense escaping, unescaped text, numeric formatting, missing values, sections, inverted sections, nested sections, 10- and 100-element lists, and a larger template. Every fixture verifies the rendered output for all four engines before timing. Fixtures are also checked by normal tests and CI.

- `BenchmarkParse` measures parsing an already resident template. Source construction, conversion to local source bytes, and validation are excluded from timing. `html/template` performs contextual escaping during execution; that work is outside this parse-only measurement.
- `BenchmarkRender` parses once and measures rendering to an owned string. All engines write to a `strings.Builder`, reset per operation so each result owns its storage. The local implementation uses `Encoder.Encode`, cbroglie uses `Template.FRender`, and the standard-library engines use `Template.Execute`. Local encoder construction and the first execution, including HTML contextual escaping, are outside this timer.
- `BenchmarkParseRender` measures parsing and execution on every iteration, including local encoder construction and each new HTML template's first execution. Resident source and input-data setup remain outside the timer.

Data setup, expected-output checks, and warm-up renders are outside the measured region. No builder is pre-grown; output allocation and growth are part of rendering. All engines receive the same raw maps and lists, with one deliberate exception for trusted HTML described below. No custom local provider substitutes a different workload. Local encoders use the default 64 KiB retention policy; the optional larger-buffer configuration is not enabled in this comparison.

The two Mustache implementations use the same Mustache source. The standard-library fixtures explicitly spell equivalent templates with dot-prefixed keys, `with`, `range`, and `if not`. `TextTemplate` applies the built-in `html` function to every escaped Mustache interpolation, including ordinary string and numeric fields. It measures that explicit escaping cost, rather than raw unescaped text execution. Its missing-value fixture uses `with` to suppress the default `<no value>` text. `HTMLTemplate` uses native contextual auto-escaping. The unescaped fixture passes `html.HTML` only to `html/template`, constructed outside timing; the other engines receive the same string payload and use their native unescaped syntax.

The local implementation emits numeric entities for `<`, `>`, and `&`; cbroglie and both standard-library fixtures emit named entities. Fixtures assert each representation explicitly, so their output sizes differ. The standard-library source lengths also differ from Mustache and from each other. Throughput uses each engine's own source bytes for parsing/combined operations and output bytes for rendering. Compare ns/op for the same workload rather than treating different source byte counts as equal work.

These benchmarks measure successful, single-threaded in-memory operations. They do not establish Mustache specification conformance or measure file I/O, failure paths, process startup, or concurrent scalability. The results are measurements on one host, not universal performance guarantees.

The [current comparison report](COMPARISON.md), refreshed on 2026-12-15 at merged revision `e5b34b3`, records the environment, medians, and raw results for all three phases plus local reflection/provider costs. The [root README](../README.md#benchmarks) summarizes rendering and allocation measurements.

The historical reports below compare earlier revisions with hoisie/mustache. Their harnesses, dependencies, and raw samples remain unchanged; they are separate from the current cbroglie/standard-library comparison.

The [rendering and parsing optimization report](RENDERING.md) records before/after samples, parser and partial benchmarks, bounded buffer retention, escaping, parallel rendering, and their tradeoffs. Earlier samples at `27e21c4` remain available for [all comparison fixtures](results/readme-comparison.txt) and [local reflection/provider workloads](results/readme-reflection.txt).

The [dependency-removal comparison](STDLIB.md) records rendering measurements after replacing this library's dependencies with standard-library code; it is not a benchmark against Go's template engines.

The original [baseline](BASELINE.md) and [stdlib comparison](STDLIB.md) were measured before the encoder API. Their raw results and harness revisions remain unchanged; current runs use the encoder.

The [encoder comparison](ENCODER.md) records the writer-based API at its pinned revision alongside the historical callback baselines and a repeated hoisie control. Current runs use `NewEncoder(writer)` and `Encode(template, data)`; the stored measurements remain unchanged.

The [allocation optimization pass](OPTIMIZATIONS.md) records before/after measurements for scalar rendering, provider callbacks, and parser key storage. The root module also provides `BenchmarkEncoder`, which reuses an encoder with `io.Discard` to measure rendering without allocating an owned output string:

```sh
cd ..
GOMAXPROCS=1 go test -run '^$' -bench '^BenchmarkEncoder$' -benchmem -benchtime=200ms -count=5 -cpu=1 .
```

The [cached reflection measurements](REFLECTION.md) record warm struct, array, map, and provider paths, plus cold parsing/metadata construction. They also record the costs of routing raw maps through reflection and the direct provider alternative. From the root module:

```sh
GOMAXPROCS=1 go test -run '^$' -bench '^BenchmarkEncoderReflection' -benchmem -benchtime=200ms -count=5 -cpu=1 .
```

The root module also provides direct escaping and parser/pool benchmarks, plus concurrent rendering with independent encoders. These have different output-ownership and setup costs from the comparison module; see [RENDERING.md](RENDERING.md) before comparing their figures.

```sh
GOMAXPROCS=1 go test -run '^$' -bench '^BenchmarkEscaping$' -benchmem -benchtime=200ms -count=5 -cpu=1 .
GOMAXPROCS=1 go test -run '^$' -bench . -benchmem -benchtime=200ms -count=5 -cpu=1 ./internal/syntax ./internal/buffer
go test -run '^$' -bench '^BenchmarkEncoderParallel$' -benchmem -benchtime=200ms -count=5 -cpu=1,4,8 .
```

Step 1: [Direct scalar map lookups](SCALAR-MAPS.md) records the change, before/after samples, guard workloads, and reproduction command.

Step 2: [Escape character table](ESCAPE-TABLE.md) records the change, before/after samples, guard workloads, and reproduction command.

Step 3: [Provider list renderer reuse](PROVIDER-RENDERERS.md) records the change, before/after samples, guard workloads, and reproduction command.

Step 4: [Resolved context lookups](RESOLVED-LOOKUPS.md) records the change, before/after samples, guard workloads, and reproduction command.

Step 5: [Opt-in encoder buffer retention](BUFFER-RETENTION.md) records the change, before/after samples, guard workloads, and reproduction command.
