# Benchmarks

This module compares `github.com/itsmontoya/mustache` with the pinned `github.com/hoisie/mustache` revision in [go.mod](go.mod). The local module is replaced with the parent checkout. Keep this module separate so comparison tooling does not add a dependency to the library.

Run from this directory:

```sh
go test ./...
go test -race ./...
go test -run '^$' -bench . -benchtime=1x ./...
GOMAXPROCS=1 go test -run '^$' -bench . -benchmem -benchtime=200ms -count=5 -cpu=1 ./... > results/baseline.txt
```

The one-iteration run is a correctness smoke check. The repeated run measures steady-state performance without race or coverage instrumentation. Close other intensive workloads and use the same machine, Go version, CPU setting, and benchmark revision when comparing changes. Record results before and after a change; avoid comparing timing from different CI runners.

The suite covers literal text, scalar and repeated values, sparse and dense escaping, unescaped text, numeric formatting, missing values, sections, inverted sections, nested sections, 10- and 100-element lists, and a larger template. Every fixture verifies the rendered output for both implementations before timing. Fixtures are also checked by normal tests and CI.

- `BenchmarkParse` measures parsing an already resident template. Conversion to local source bytes and validation are excluded from timing.
- `BenchmarkRender` parses once and measures rendering to an owned string. The local implementation uses an encoder and a `strings.Builder`, reset per operation so each result owns its storage; hoisie returns a string directly. Encoder construction is outside the render-only timer. This includes output ownership costs in both implementations.
- `BenchmarkParseRender` measures parsing and rendering on every iteration, using `Parse`, `NewEncoder`, and `Encoder.Encode`, including encoder construction rather than the local package-level no-op `Render`.

Data setup, expected-output checks, and warm-up renders are outside the measured region. Both implementations receive the same raw maps and lists. No custom local provider is used to give one implementation a different workload. Escaping differs: the local implementation emits numeric entities for `<`, `>`, and `&`, while hoisie emits named entities. Escaping fixtures assert each representation explicitly, and consequently their output sizes differ. Throughput reports source bytes for parsing and combined operations, and each implementation's output bytes for rendering.

These benchmarks measure successful, single-threaded in-memory operations. They do not establish Mustache specification conformance or measure file I/O, failure paths, cold-start latency, or concurrent scalability. The results are measurements on one host, not universal performance guarantees.

See [BASELINE.md](BASELINE.md) for the recorded environment, sample medians, and raw results.

The [root README](../README.md#benchmarks) summarizes the current comparison and local reflection/provider costs. The [rendering and parsing optimization report](RENDERING.md) records before/after samples, parser and partial benchmarks, bounded buffer retention, escaping, parallel rendering, and their tradeoffs. Earlier samples at `27e21c4` remain available for [all comparison fixtures](results/readme-comparison.txt) and [local reflection/provider workloads](results/readme-reflection.txt).

The [stdlib comparison](STDLIB.md) records rendering measurements after replacing the library dependencies, with the original baseline preserved.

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
