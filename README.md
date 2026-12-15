# Mustache &emsp; [![GoDoc][GoDoc Badge]][GoDoc URL] [![Coverage][Coverage Badge]][Coverage URL] [![CI][CI Badge]][CI URL] [![Go Version][Go Version Badge]][Go Version URL] [![MIT licensed][License Badge]][License URL]

[GoDoc Badge]: https://pkg.go.dev/badge/github.com/itsmontoya/mustache
[GoDoc URL]: https://pkg.go.dev/github.com/itsmontoya/mustache
[Coverage Badge]: https://codecov.io/gh/itsmontoya/mustache/branch/main/graph/badge.svg
[Coverage URL]: https://codecov.io/gh/itsmontoya/mustache
[CI Badge]: https://github.com/itsmontoya/mustache/actions/workflows/ci.yml/badge.svg
[CI URL]: https://github.com/itsmontoya/mustache/actions/workflows/ci.yml
[Go Version Badge]: https://img.shields.io/badge/Go-1.24+-00ADD8?logo=go&logoColor=white
[Go Version URL]: go.mod
[License Badge]: https://img.shields.io/badge/license-MIT-blue.svg
[License URL]: LICENSE

![Mustache billboard](billboard.webp)

High-throughput, pure-Go [Mustache](https://mustache.github.io/) template parser and streaming `io.Writer` encoder built exclusively on the Go standard library.

## Highlights

- **Zero external dependencies**: Pure standard-library implementation with no third-party runtime packages or `unsafe` reflection; external comparison dependencies live in an isolated [`benchmarks/`](benchmarks/README.md) module.
- **Zero-allocation warm rendering**: Template-cached reflection metadata, pooled internal buffers (64 KiB by default, configurable per encoder), and direct fast-paths for common Go maps and `Marshaler` providers deliver `0 B/op` and `0 allocs/op` on the measured warm `io.Writer` paths. The benchmarks below compare rendering time and allocations with `cbroglie/mustache`, `text/template`, and `html/template`.
- **Ergonomic reflection + zero-reflection `Marshaler`**: Pass ordinary Go structs (`mustache:"..."` tags), pointers, slices, arrays, scalars, and maps directly to `Encoder.Encode`, or implement `mustache.Marshaler` for direct callback lookup.
- **Concurrency-safe template reuse**: Share a parsed `*mustache.Template` (and its lazy type-metadata cache) concurrently across goroutines using per-writer `*mustache.Encoder` instances.

**Scope & Mustache Spec compliance:** `mustache` achieves **100% complete Mustache Spec v1.4.2 compliance** (**194/194** official spec tests passing across all **6 core modules**—interpolation, comments, delimiters, sections, inverted sections, and partials—**plus** all **3 optional modules**: `~lambdas`, `~dynamic-names` `{{>*name}}`, and `~inheritance` `{{<parent}}...{{/parent}}` / `{{$block}}...{{/block}}`): HTML-escaped interpolation (`{{name}}` emitting named HTML entities `&amp;`, `&quot;`, `&lt;`, `&gt;`), unescaped interpolation (`{{{html}}}` and `{{&html}}`), comments (`{{!comment}}`), custom delimiters (`{{=<% %>=}}`), truthy/list sections (`{{#section}}...{{/section}}`) and inverted sections (`{{^inverted}}...{{/inverted}}`) with parent-context stack fallback and dotted-name resolution, current-item scalars (`{{.}}` and `{{{.}}}`), standalone tag whitespace stripping, partials (`{{>partial}}`) and dynamic partials (`{{>*name}}`) with standalone indentation preservation, template inheritance (`{{<parent}}...{{/parent}}`, `{{<*parent}}...{{/*parent}}`, `{{$block}}...{{/block}}`), and lambdas, with file loading via `Parse` and in-memory loading via `ParseWithPartials`. Section nesting and runtime partial/lambda/block recursion are capped at 1024 levels, returning `ErrInvalidSyntax` when exceeded.

## Install

Requires **Go 1.24+** ([go.mod](go.mod)).

```sh
go get github.com/itsmontoya/mustache
```

## Quickstart

Parse a template once, then render it to any `io.Writer` through an `*Encoder`:

```go
package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/itsmontoya/mustache"
)

func main() {
	tmpl, err := mustache.Parse([]byte("<p>Hello {{name}}!</p>"), "")
	if err != nil {
		log.Fatal(err)
	}

	var out bytes.Buffer
	enc := mustache.NewEncoder(&out)
	if err := enc.Encode(tmpl, map[string]string{"name": "Gopher"}); err != nil {
		log.Fatal(err)
	}

	fmt.Println(out.String()) // <p>Hello Gopher!</p>
}
```

## API & Documentation Map

### Core Public Surface

| Symbol | Signature / Kind | Role & Contract |
| :--- | :--- | :--- |
| `mustache.Parse` | `func Parse(source []byte, baseDir string) (*Template, error)` | Parses `source` and snapshots any referenced file partials under `baseDir` (pass `""` when unused). Retains `source` bytes—do not mutate `source` after parsing |
| `mustache.ParseWithPartials` | `func ParseWithPartials(source []byte, partials map[string][]byte) (*Template, error)` | Parses `source` using an in-memory map of partial templates (missing partial keys render empty per the Mustache spec) |
| `mustache.NewEncoder` | `func NewEncoder(w io.Writer) *Encoder` | Creates a reusable sequential encoder writing rendered bytes to `w` without trailing newlines |
| `(*Encoder).Encode` | `func (e *Encoder) Encode(t *Template, data any) error` | Renders `t` into an internal buffer (pooled up to 64 KiB) before writing to `w` |
| `mustache.Marshaler` | `MarshalMustache(*Renderer) error` | Optional custom data provider interface taking precedence over reflection at roots, sections, and list items |
| `(*Renderer).ForEach` | `func (r *Renderer) ForEach(fn func(key string) any) error` | Resolves requested keys inside `MarshalMustache`; must be called once per invocation (a second call returns `ErrForEachSet`) |
| `StringMap` / `BytesMap` / `InterfaceMap` | Built-in `Marshaler` map wrappers | Exact-key provider wrappers avoiding reflection map overhead (`StringSlice`, `IntSlice`, etc. also expose `.Values()`) |
| `ErrInvalidSyntax` / `ErrUnsupportedType` / `ErrForEachSet` | Sentinel errors (`errors.Is`) | Identify parser/partial load failures, unsupported data (`func`, `chan`, `unsafe.Pointer`, `[]Marshaler{nil}`), and duplicate `ForEach` calls |

### Repository Guides & Reports

- **Coding agents & conventions**: [AGENTS.md](AGENTS.md) (repository instructions for coding agents) and [STYLEGUIDE.md](STYLEGUIDE.md) (coding conventions for contributors and agents).
- **Testing & coverage**: [TESTING.md](TESTING.md) (race checks, statement coverage metrics, and remaining coverage gaps).
- **Benchmarks & internals**: [benchmarks/README.md](benchmarks/README.md) (suite overview and historical `hoisie` archive), [benchmarks/COMPARISON.md](benchmarks/COMPARISON.md) (four-engine parse and render report), [benchmarks/REFLECTION.md](benchmarks/REFLECTION.md) (reflection vs. provider lookup costs), and [benchmarks/RENDERING.md](benchmarks/RENDERING.md) (warmed rendering and buffer-retention analysis).

## Parsing, Encoding & Lifecycle Contracts

- **Source ownership**: `Parse(source, baseDir)` retains slices of `source`; keep the backing byte slice immutable for the lifetime of the `*Template`.
- **Buffered writes & error atomicity**: `Encoder.Encode` completes template rendering in an internal buffer before touching the destination `io.Writer` (`bytes.Buffer`, `*os.File`, `http.ResponseWriter`, etc.). Template/data rendering errors leave the writer untouched. Underlying writer failures may leave partial output, wrap the writer's error, and report short writes as a wrapped `io.ErrShortWrite`. Passing a `nil` writer or `nil` `*Template` returns an error.
- **Encoder reuse & buffer retention**: Reuse an `*Encoder` across sequential renders (with the same or different templates); output appends to its writer, so reset a `bytes.Buffer` yourself between independent renders. By default, internal render buffers are retained and reused up to **64 KiB** of capacity; larger buffers are discarded after use. Rendering always supports larger output.
- **Large-output tuning**: Call `enc.SetBufferRetentionLimit(256 * 1024)` between renders to opt into an encoder-specific pool with a 256 KiB capacity limit per retained buffer. Positive values configure that limit, zero restores the default pool, and negative values return an error without changing configuration. This controls reuse, not output size. Larger limits exchange fewer allocations for more retained memory; total retention depends on encoders and pool state, and pool contents remain subject to GC eviction.
- **Concurrency**: A parsed `*Template` and its lazy reflection cache are safe for concurrent use by separate `*Encoder` instances as long as the template's `source` bytes and shared input data are not mutated concurrently and each encoder writes to an independently synchronized `io.Writer`.

## Template Syntax

| Syntax | Behavior |
| :--- | :--- |
| `{{name}}` | Resolves `name` (falling back up the parent-context stack when missing) and HTML-escapes `&`, `"`, `<`, and `>` as named HTML entities (`&amp;`, `&quot;`, `&lt;`, `&gt;`). |
| `{{{html}}}` / `{{&html}}` | Resolves `html` and writes it verbatim without HTML escaping. |
| `{{!comment}}` | Ignores comment text (including multiline comments); standalone comment lines strip surrounding horizontal whitespace and their trailing newline. |
| `{{=<% %>=}}` | Switches opening and closing delimiters for subsequent tags; standalone delimiter lines strip surrounding whitespace and their trailing newline. |
| `{{#section}}...{{/section}}` | Renders a truthy section or iterates a slice/array, with parent-context stack fallback and standalone whitespace stripping. Boolean `true` keeps the current context; other truthy values push a new context onto the stack. |
| `{{^inverted}}...{{/inverted}}` | Renders an inverted section (with parent-context stack fallback and standalone whitespace stripping) for `false`, `nil`/missing keys, or empty strings, maps, slices, and arrays. |
| `{{.}}` / `{{{.}}}` | Renders the current scalar value (root scalar or active list element), HTML-escaped (`{{.}}`) or unescaped (`{{{.}}}`). |
| `{{>partial}}` | Inlines a file partial loaded relative to `baseDir` via `Parse` (or an in-memory partial via `ParseWithPartials`), preserving standalone line indentation and supporting recursive partials. |
| `{{>*name}}` | Dynamically resolves `name` from the active context (with parent-context stack fallback) and renders the resolved partial with standalone indentation preservation. |
| `{{<parent}}...{{/parent}}` / `{{$block}}...{{/block}}` | Template inheritance (including dynamic `{{<*name}}...{{/*name}}`): renders `parent` with overridden `{{$block}}` sections, falling back to each block's default content when not overridden and stripping intrinsic block indentation. |
| Lambdas (`{{fn}}` / `{{#fn}}...{{/fn}}`) | Invokes supported Go function values during interpolation or section rendering, expanding returned Mustache syntax against the active context (see supported signatures below). |

**Tag & path resolution**: Tag names accept ASCII letters, digits, underscores, periods, hyphens, and question marks (`a-z`, `A-Z`, `0-9`, `_`, `.`, `-`, `?`), optionally padded with whitespace (` `, `\t`, `\n`, `\r`). Dotted names (`{{User.Name}}`) split on `.` and resolve the first segment against the current context or parent-context stack before traversing strictly downward through nested fields, maps, or `Marshaler` providers. A `Marshaler` receives the requested key string literally.

### Lambdas

Supported Go lambda signatures:

- **Interpolation lambdas** (`{{fn}}`, `{{{fn}}}`, `{{&fn}}`): `func() string`, `func() (string, error)`, `func() any`, `func() (any, error)`. String/`[]byte` results are parsed and rendered with default delimiters against the active context (HTML-escaped for `{{fn}}` only); other scalar results are formatted directly.
- **Section lambdas** (`{{#fn}}...{{/fn}}`): `func(string) string`, `func(string) (string, error)`, `func(string, func(string) (string, error)) (string, error)`, `func(string, func(string) string) string`. Single-argument section lambdas receive the raw section body and their returned string is parsed and rendered with the section's delimiters; two-argument signatures also receive a `render` callback to render arbitrary template text against the current context.
- Unsupported `func` signatures and non-callable `chan` / `unsafe.Pointer` values return `ErrUnsupportedType` when accessed.

### Sections and Lists

```go
tmpl, err := mustache.Parse(
	[]byte("{{#items}}[{{.}}]{{/items}}{{^items}}No items{{/items}}"),
	"",
)
if err != nil {
	log.Fatal(err)
}

var out bytes.Buffer
enc := mustache.NewEncoder(&out)
if err := enc.Encode(tmpl, mustache.InterfaceMap{
	"items": []string{"Go", "Mustache"},
}); err != nil {
	log.Fatal(err)
}

fmt.Println(out.String()) // [Go][Mustache] (or "No items" when empty)
```

To iterate a slice or array passed directly as root data, wrap the body in `{{#.}}...{{/.}}`. Section nesting (`{{#...}}` and `{{^...}}`) is capped at **1024** levels, returning `ErrInvalidSyntax` when exceeded.

### File Partials

Given `templates/card.mustache` containing `<b>{{name}}</b>`:

```go
tmpl, err := mustache.Parse([]byte("User: {{>card.mustache}}"), "templates")
if err != nil {
	log.Fatal(err)
}

var out bytes.Buffer
if err := mustache.NewEncoder(&out).Encode(tmpl, mustache.StringMap{"name": "Gopher"}); err != nil {
	log.Fatal(err)
}

fmt.Println(out.String()) // User: <b>Gopher</b>
```

- **Path rules & snapshotting**: Partial paths accept letters, digits, underscores, periods, hyphens, question marks, and forward slashes after the first character (e.g., `parts/card.mustache`). Every file partial—including nested partials—is confined to `baseDir` (or `.` when `baseDir` is empty) via `os.OpenInRoot`. Files are read at parse time, and duplicate references to the same resolved path share a single snapshot per `Parse` call (re-parse to pick up disk changes). Use `ParseWithPartials` to load partials from an in-memory `map[string][]byte`.
- **Partial indentation, recursion, & errors**: Standalone partial lines propagate their leading horizontal indentation onto every non-empty line emitted by the partial. Direct and indirect recursive partials share cached `*Template` graphs and are capped at **1024** runtime partial invocations (`ErrInvalidSyntax`). Parent-directory (`..`) traversal and symlinks escaping `baseDir` are rejected with `ErrInvalidSyntax` via `errors.Is`. Partial syntax and I/O failures also match `ErrInvalidSyntax`; file errors wrap the underlying OS cause (such as `os.ErrNotExist`) and preserve both read and close causes alongside the path if both fail.

## Data Binding: Reflection & Custom Providers

Values implementing `Marshaler` take priority over reflection—at the root, inside sections, and inside list elements. All other Go values use standard-library reflection backed by a lazy per-`Template` metadata cache that stores type descriptors, exported field indexes, and converted map keys (without retaining rendered data instances).

| Go Data Type | Behavior |
| :--- | :--- |
| `Marshaler` (`StringMap`, `BytesMap`, `InterfaceMap`, custom types) | Direct callback lookup via `MarshalMustache(*Renderer) error`; exact-key matching unless custom logic is implemented. |
| Structs | Exported fields matched by exact Go field name or `mustache:"..."` struct tag. |
| Maps | String, named-string, interface-held string, boolean, and numeric keys (tag text is converted to the map's key type and cached). |
| Slices & arrays | Iterated directly in `{{#list}}` sections without allocating intermediate `[]Marshaler` slices. |
| `[]byte` (and named byte slices) | Emitted as UTF-8/raw text when interpolated (`{{buf}}`), and iterated as numeric byte elements inside a list section (`{{#buf}}`). |
| Scalars (`string`, `bool`, ints, uints, `uintptr`, floats, `complex`) | Rendered via `{{.}}` at root/list scope or by field/map key (named scalar types included). `fmt.Stringer` / formatting methods are **not** called automatically. |
| Pointers & interfaces | Dereferenced automatically until reaching `nil` (renders empty text) or a `Marshaler` implementation. Pointer/interface cycles are detected. |
| `func` (unsupported signatures), `chan`, `unsafe.Pointer`, `[]Marshaler{nil}` | Rejected with `ErrUnsupportedType` when accessed (unused struct fields are not evaluated). Supported lambda signatures are invoked directly. |

**Section truthiness rules (reflected values)**:
- **Falsy** (skips `{{#...}}`, triggers `{{^...}}`): `false`, `nil`, `""`, and empty maps, slices, or arrays.
- **Truthy**: `true` (retains current data context), numeric `0`, non-empty strings/collections, and non-nil structs. Non-boolean scalar/object sections bind the body to the selected value. Nil elements inside a slice/array supply an empty context (except a nil `Marshaler` interface element, which returns `ErrUnsupportedType`).

### Struct Tags & Fast-Path Reflection

Rename or exclude exported struct fields with the `mustache` tag:

```go
type Person struct {
	Name   string `mustache:"name"`
	Secret string `mustache:"-"`
}

data := struct {
	People []Person `mustache:"people"`
}{
	People: []Person{{Name: "Go"}, {Name: "Mustache"}},
}

tmpl, err := mustache.Parse([]byte("{{#people}}[{{name}}]{{/people}}"), "")
if err != nil {
	log.Fatal(err)
}

var out bytes.Buffer
if err := mustache.NewEncoder(&out).Encode(tmpl, &data); err != nil {
	log.Fatal(err)
}

fmt.Println(out.String()) // [Go][Mustache]
```

- **Tag visibility rules**: Once `Name` is tagged `mustache:"name"`, `{{name}}` selects it while `{{Name}}` and `{{Secret}}` (`mustache:"-"`) match nothing. Unexported fields and duplicate/ambiguous tag names are hidden. Embedded structs follow Go promotion rules unless the embedded field itself carries a name or `"-"` tag.
- **Map & slice allocation profile**: Undotted scalar interpolation from `map[string]any`, `map[string]string`, and `map[string][]byte` uses direct lookups without reflection boxing. Dotted keys and section lookups can still box raw string/byte values; other map types use `reflect.Value.MapIndex`, which allocates on hit. Built-in slice adapters (`StringSlice`, `ByteSlice`, `IntSlice`, `Int32Slice`, `Int64Slice`, `Float32Slice`, `Float64Slice`) retain `.Values()` for `[]Marshaler` compatibility, though ordinary reflected slices need no conversion. See the [scalar-map measurements](benchmarks/SCALAR-MAPS.md).

### Custom `Marshaler` Providers

Implement `MarshalMustache(*mustache.Renderer) error` for zero-reflection key resolution:

```go
type User struct {
	Name string
}

func (u User) MarshalMustache(r *mustache.Renderer) error {
	return r.ForEach(func(key string) any {
		switch key {
		case "name":
			return u.Name
		default:
			return nil
		}
	})
}
```

## Benchmarks

Measured on **2026-12-15** on **Apple M3** (`darwin/arm64`, macOS 26.5.2, Go 1.27.3, `GOMAXPROCS=1`, default GC settings) at merged commit `e5b34b3` against [`cbroglie/mustache v1.4.2`](https://github.com/cbroglie/mustache/tree/v1.4.2) ([benchmarks/go.mod](benchmarks/go.mod)) and Go 1.27.3 `text/template` / `html/template`. Figures report medians across five sequential 200 ms runs without race or coverage flags; minor differences do not imply statistical significance, and numbers reflect single-threaded in-memory fixtures on this host rather than universal performance across workloads.

### Four-Engine Rendering Comparison (Owned `string` Output)

All four engines render equivalent raw map/list fixtures into a reset `strings.Builder` (parse, setup, output verification, and warmup execution excluded from the timer; no custom `Marshaler` providers used). Local encoders use the default 64 KiB retention policy; the opt-in larger-buffer setting is not enabled. `text/template + html` pipes escaped fields through `html`; `html/template` uses contextual auto-escaping with preconstructed `html.HTML` for unescaped fixtures. (Note: `itsmontoya/mustache` emits numeric entities for `<`, `>`, and `&`, whereas the other three emit named entities.)

**Latency (`ns/op`, lower is better):**

| Workload | `itsmontoya/mustache` | `cbroglie/mustache` | `text/template + html` | `html/template` |
| --- | ---: | ---: | ---: | ---: |
| Literal | **19.18** | 52.7 | 54.81 | 59.37 |
| Value | **80.55** | 189.7 | 440.2 | 452.3 |
| RepeatedValues | **453.8** | 2178 | 5799 | 5968 |
| Escaped | **136.9** | 414 | 664.8 | 625.6 |
| EscapeDense | **1129** | 5341 | 5573 | 5120 |
| Unescaped | **66.83** | 140.9 | 164.3 | 403.5 |
| Numbers | **154.3** | 471 | 1328 | 1419 |
| MissingValue | **69.15** | 108.7 | 130.4 | 424.6 |
| Section | **126.7** | 345.7 | 533.9 | 547.5 |
| Inverted | **101.7** | 187.7 | 323.2 | 336.2 |
| LargeTemplate | **3247** | 18103 | 48973 | 49039 |
| List10 | **743.8** | 2086 | 4267 | 4275 |
| List100 | **6527** | 18503 | 40376 | 39989 |
| NestedSections | **283.5** | 685 | 991.4 | 1046 |

**Allocations (`B/op / allocs/op`, lower is better—the single local allocation is the final `strings.Builder` buffer):**

| Workload | `itsmontoya/mustache` | `cbroglie/mustache` | `text/template + html` | `html/template` |
| --- | ---: | ---: | ---: | ---: |
| Literal | **16 / 1** | 56 / 3 | 144 / 3 | 144 / 3 |
| Value | **16 / 1** | 112 / 8 | 264 / 10 | 296 / 11 |
| RepeatedValues | **112 / 1** | 1056 / 71 | 2168 / 103 | 2680 / 119 |
| Escaped | **80 / 1** | 552 / 15 | 624 / 17 | 568 / 14 |
| EscapeDense | **2048 / 1** | 9824 / 19 | 7816 / 21 | 6096 / 14 |
| Unescaped | **16 / 1** | 88 / 5 | 176 / 5 | 256 / 9 |
| Numbers | **16 / 1** | 208 / 16 | 504 / 25 | 600 / 28 |
| MissingValue | **16 / 1** | 80 / 5 | 168 / 5 | 280 / 10 |
| Section | **16 / 1** | 216 / 13 | 296 / 12 | 328 / 13 |
| Inverted | **8 / 1** | 152 / 8 | 224 / 8 | 224 / 8 |
| LargeTemplate | **3072 / 1** | 14616 / 524 | 22897 / 780 | 26993 / 908 |
| List10 | **160 / 1** | 1776 / 64 | 1816 / 71 | 2136 / 81 |
| List100 | **1536 / 1** | 17088 / 521 | 16760 / 615 | 19960 / 715 |
| NestedSections | **16 / 1** | 424 / 23 | 472 / 21 | 536 / 23 |

See [benchmarks/COMPARISON.md](benchmarks/COMPARISON.md) for parse, parse-plus-render (where `html/template` pays its one-time contextual-escaping pass), methodology, and raw samples.

### Local Reflection vs. `Marshaler` Costs (`io.Discard`)

Warm buffered renders to `io.Discard` reusing a parsed `*Template`, `*Encoder`, and preconstructed data (`{{Name}}/{{Count}}` for single-item fixtures; `InterfaceMap` for `Provider`), contrasted against a cold parse + first-render pass:

| Workload | `ns/op` | `B/op` | `allocs/op` |
| --- | ---: | ---: | ---: |
| Provider (`InterfaceMap`) | 68.27 | 0 | 0 |
| Struct | 109.7 | 0 | 0 |
| StructPointer | 114.1 | 0 | 0 |
| RawMap (`map[string]any`) | 86.98 | 0 | 0 |
| Array | 174.2 | 0 | 0 |
| ProviderList100 | 3073 | 0 | 0 |
| TypedList100 | 4173 | 0 | 0 |
| Cold parse + first render | 1042 | 2315 | 28 |

*(Note: Buffer growth, pool misses, caller-side interface boxing, complex number formatting, and non-fast-path map types can still allocate on warm runs. See [raw samples](benchmarks/results/readme-2026-12-15-pr28-reflection.txt) and the [current comparison report](benchmarks/COMPARISON.md).)*

### Reproducing Benchmarks

```sh
# Set GOMAXPROCS before process startup as well as passing -cpu=1.
# Four-engine comparison (use -bench . for parse, render, and combined phases)
(cd benchmarks && GOMAXPROCS=1 go test -run '^$' -bench '^BenchmarkRender$' -benchmem -benchtime=200ms -count=5 -cpu=1 ./...)

# Local reflection & provider streaming benchmarks
GOMAXPROCS=1 go test -run '^$' -bench '^BenchmarkEncoderReflection' -benchmem -benchtime=200ms -count=5 -cpu=1 .
```

## Development & Package Layout

- **Root package (`mustache`)**: Public `Template`, `Encoder`, `Renderer`, `Marshaler`, and map/slice adapters (primary types keep definitions and methods in a single file; standalone helpers live in `utils.go`).
- **[`internal/syntax`](internal/syntax)**: Lexing, parsing, and parse-time partial loading.
- **[`internal/data`](internal/data)**: Lazy, concurrency-safe reflection metadata cache.
- **[`internal/buffer`](internal/buffer)**: Pooled render-buffer management (64 KiB default retention, configurable per encoder).

Standard verification commands:

```sh
gofmt -l .
go vet ./...
go test ./...
```

Run `make lint` to check formatting with `gofmt`, run `go vet` and `staticcheck`,
and check `gopls` diagnostics. Formatting checks do not rewrite files. Static
analysis covers the root module; the separate benchmark module has its own
verification commands in [benchmarks/README.md](benchmarks/README.md).

The target requires `staticcheck` and `gopls` on `PATH`, in addition to Go and Make.
If needed, install them with:

```sh
go install honnef.co/go/tools/cmd/staticcheck@latest
go install golang.org/x/tools/gopls@latest
```

Follow [AGENTS.md](AGENTS.md), [STYLEGUIDE.md](STYLEGUIDE.md), and [TESTING.md](TESTING.md) for contributor and coding-agent conventions.

Licensed under the [MIT License](LICENSE).
