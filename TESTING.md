# Testing

Run the suite, static checks, and the same race-enabled coverage measurement used by CI:

```sh
go test ./...
go vet ./...
go test -count=1 -race -covermode=atomic -coverpkg=./... -coverprofile=/tmp/mustache-coverage.out ./...
go tool cover -func=/tmp/mustache-coverage.out
```

Tests assert rendered output, full Mustache Spec v1.4.2 compliance (core and optional modules), supported value conversions, section behavior, parent-context stack fallback, syntax errors, partial-file and in-memory partial handling, lambdas, dynamic names, template inheritance, provider errors, writer failures, short writes, encoder reuse, and concurrent rendering. Rendering failures also preserve preexisting writer output without making a write call. Comparison benchmarks live in the separate [benchmarks](benchmarks/README.md) module. From that directory, run `go test -run '^$' -bench . -benchtime=1x ./...` for a correctness smoke check; see its documentation for repeated measurements and recorded baseline results.

`TestMustacheSpec` runs all **9** official Mustache v1.4.2 spec suites under `testdata/spec/` (`interpolation.json`, `comments.json`, `delimiters.json`, `sections.json`, `inverted.json`, `partials.json`, `~lambdas.json`, `~dynamic-names.json`, and `~inheritance.json`), passing **194/194** cases (all **6 core** + **3 optional** modules).

Coverage uses `-coverpkg=./...` so public API tests also exercise the internal parser and buffer package counters. Use the `total` reported by `go tool cover -func` for combined library coverage; individual test binaries may report a lower percentage because each one exercises only part of the library.

Combined statement coverage is **100.0% (1545 of 1545 statements)**.

Focused tests cover nil-provider rejection without changing buffered output and rejection of an unexported field by the private field lookup helper. These helper tests supplement public API tests; the coverage result uses no exclusions. Statement coverage does not establish complete syntax conformance or coverage of every possible input.

Reflection tests cover exported and embedded fields, tags, dotted paths, named types, typed maps/slices/arrays, pointer/interface chains and cycles, numeric kinds, provider precedence and errors, mutable data reuse, and concurrent cold cache access. Existing adapter conversion and lookup tests remain in place. Tests also exercise exact nil map keys, invalid converted keys, interface fields whose concrete types change, mixed provider/reflection list elements, and public adapter byte ownership. `BenchmarkEncoderReflection` measures warmed reflection and provider paths; `BenchmarkEncoderReflectionCold` includes parsing and metadata construction on every operation. See [the optimization measurements](benchmarks/RENDERING.md) for current allocation counts and reproduction commands, and [the reflection report](benchmarks/REFLECTION.md) for historical results.

The syntax package has direct AST, scanner, and malformed-input tests; public API tests keep the rendering and error-mapping assertions. Fault-injected partial readers check read failures, close failures, and preservation of both causes. The encoder error tests also reject nil providers without writing output or panicking.

Parser regression tests include adjacent tags, single braces, custom delimiters, standalone whitespace stripping, mismatched closers, extra closing tags, nested sections up to the 1024-level limit (and 1025-level rejection with `ErrInvalidSyntax` for both `{{#...}}` and `{{^...}}`), repeated partials across inline sections, snapshot refresh between parses, direct/indirect recursive partials (with runtime depth cap at 1024), `ParseWithPartials`, and `os.OpenInRoot` partial confinement (rejecting parent-directory `..` traversal and symlinks escaping `baseDir`). Buffer tests cover oversized outputs, the retention limit, and pools constructed with larger minimum capacities. Escaping tests include dense and sparse inputs, Unicode and binary data, and overlapping input/output capacity.

Fuzz targets `FuzzParse` and `FuzzEncode` exercise parser stability and error-atomicity invariants across arbitrary template inputs:

```sh
go test -run '^$' -fuzz '^FuzzParse$' -fuzztime=5s .
```

`BenchmarkEscaping`, the syntax package's `BenchmarkParseLiteral`, `BenchmarkParseNested`, and `BenchmarkParsePartials`, and the buffer package's `BenchmarkPool` isolate those costs. `BenchmarkEncoderParallel` shares an immutable warmed template and data between independent encoders; use `-cpu=1,4,8` to measure aggregate throughput separately from serial latency.
