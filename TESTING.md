# Testing

Run the suite, static checks, and the same race-enabled coverage measurement used by CI:

```sh
go test ./...
go vet ./...
go test -count=1 -race -covermode=atomic -coverpkg=./... -coverprofile=/tmp/mustache-coverage.out ./...
go tool cover -func=/tmp/mustache-coverage.out
```

Tests assert rendered output, supported value conversions, section behavior, syntax errors, partial-file failures, provider errors, callback compatibility, writer failures, short writes, encoder reuse, and concurrent rendering. Comparison benchmarks live in the separate [benchmarks](benchmarks/README.md) module. From that directory, run `go test -run '^$' -bench . -benchtime=1x ./...` for a correctness smoke check; see its documentation for repeated measurements and recorded baseline results.

Coverage uses `-coverpkg=./...` so public API tests also exercise the internal parser and buffer package counters. Use the `total` reported by `go tool cover -func` for combined library coverage; individual test binaries may report a lower percentage because each one exercises only part of the library.

Combined statement coverage is **99.7% (570 of 572 statements)**.

The two uncovered statements are the deprecated package-level `Render` no-op and the private render helper's defensive nil-provider guard. No exclusions or synthetic parser states are used to raise the result.

Reflection tests cover exported and embedded fields, tags, dotted paths, named types, typed maps/slices/arrays, pointer/interface chains and cycles, numeric kinds, provider precedence and errors, mutable data reuse, and concurrent cold cache access. Existing adapter conversion and lookup tests remain in place. `BenchmarkEncoderReflection` measures warmed reflection and provider paths; `BenchmarkEncoderReflectionCold` includes parsing and metadata construction on every operation. See [the measurements](benchmarks/REFLECTION.md) for allocation counts and reproduction commands.

The syntax package has direct AST, scanner, and malformed-input tests; public API tests keep the rendering and error-mapping assertions. Fault-injected partial readers check read failures, close failures, and preservation of both causes. The encoder error tests also reject nil providers without writing output or panicking.
