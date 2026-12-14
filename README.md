# Mustache &emsp; [![GoDoc][GoDoc Badge]][GoDoc URL] [![Coverage][Coverage Badge]][Coverage URL] [![CI][CI Badge]][CI URL] [![Go Version][Go Version Badge]][Go Version URL]

[GoDoc Badge]: https://pkg.go.dev/badge/github.com/itsmontoya/mustache
[GoDoc URL]: https://pkg.go.dev/github.com/itsmontoya/mustache
[Coverage Badge]: https://codecov.io/gh/itsmontoya/mustache/branch/master/graph/badge.svg
[Coverage URL]: https://codecov.io/gh/itsmontoya/mustache
[CI Badge]: https://github.com/itsmontoya/mustache/actions/workflows/ci.yml/badge.svg
[CI URL]: https://github.com/itsmontoya/mustache/actions/workflows/ci.yml
[Go Version Badge]: https://img.shields.io/badge/Go-1.27.3+-00ADD8?logo=go&logoColor=white
[Go Version URL]: go.mod

![Mustache billboard](billboard.webp)

Mustache is a Go template parser and renderer with escaped values, sections, inverted sections, file partials, and custom data providers. It implements a subset of [Mustache syntax](https://mustache.github.io/) and uses only the Go standard library. External comparison tooling lives in the separate [benchmark module](benchmarks/README.md).

## Installation

Use Go 1.27.3 or newer, as specified in [go.mod](go.mod):

```sh
go get github.com/itsmontoya/mustache
```

## Quick start

Parse a template, then create an encoder that writes to an `io.Writer`:

```go
package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/itsmontoya/mustache"
)

func main() {
	var (
		tmpl *mustache.Template
		out  bytes.Buffer
		err  error
	)

	if tmpl, err = mustache.Parse([]byte("<p>Hello {{name}}!</p>"), ""); err != nil {
		log.Fatal(err)
	}

	enc := mustache.NewEncoder(&out)
	if err = enc.Encode(tmpl, map[string]string{"name": "Gopher"}); err != nil {
		log.Fatal(err)
	}

	fmt.Println(out.String())
}
```

Output:

```html
<p>Hello Gopher!</p>
```

`Parse(source, baseDir)` takes template bytes and a directory for partial files. Pass `""` when no explicit directory is needed. The parsed template retains the source bytes, so keep them unchanged while using it.

`NewEncoder(writer)` returns an `*Encoder`. `Encoder.Encode(template, data)` renders into an internal buffer, then writes the result without adding a newline. Writers can include a `bytes.Buffer`, file, or HTTP response writer. Rendering errors leave the writer untouched. A writer failure may leave partial output; returned write errors wrap the underlying error, and a short write returns a wrapped `io.ErrShortWrite`.

Reuse an encoder for sequential calls with the same or different parsed templates; output appends to its writer, so reset a buffer yourself when starting a new result. A nil writer or a nil template passed to `Encode` is reported as an error. Separate encoders may share a parsed template concurrently when its source and shared data stay unchanged and their writers are independently synchronized.

Rendering buffers are reused up to 64 KiB of capacity. Larger results render normally, but their buffers are discarded after use to bound retained memory. Repeated large renders therefore allocate new buffers.

## Template syntax

| Syntax | Behavior |
| --- | --- |
| `{{name}}` | Looks up a value and escapes `&`, `<`, `>`, double quotes, and single quotes. |
| `{{{html}}}` | Inserts a value without escaping. |
| `{{#enabled}}...{{/enabled}}` | Renders a section with its data or repeats it for list elements. A boolean `true` retains the current data; `false` or a missing value skips the section. |
| `{{^items}}...{{/items}}` | Renders an inverted section for `false`, nil/missing values, or reflected empty strings, maps, slices, and arrays. |
| `{{.}}` | Reads the current scalar, including scalar root data and list elements. |
| `{{>card.mustache}}` | Includes a partial file loaded during parsing. |

Variable names accept ASCII letters, digits, underscores, and periods. Reflection resolves dotted paths through structs and maps, preferring an exact field or map key before traversal. A `Marshaler` receives the requested key literally and controls its own lookups. Spaces, tabs, and newlines may surround tag names.

### Sections and lists

This example renders each string through `{{.}}` and supplies an empty-list message:

```go
var (
	tmpl *mustache.Template
	out  bytes.Buffer
	err  error
)

if tmpl, err = mustache.Parse([]byte("{{#items}}[{{.}}]{{/items}}{{^items}}No items{{/items}}"), ""); err != nil {
	log.Fatal(err)
}

enc := mustache.NewEncoder(&out)
if err = enc.Encode(tmpl, mustache.InterfaceMap{
	"items": []string{"Go", "Mustache"},
}); err != nil {
	log.Fatal(err)
}

fmt.Println(out.String()) // [Go][Mustache]
```

With `"items": []string{}`, the output is `No items`. To iterate a list supplied as the root data, wrap its body in `{{#.}}...{{/.}}`.

### Partials

Given `templates/card.mustache` containing `<b>{{name}}</b>`, parse a template with that directory as the base:

```go
var (
	tmpl *mustache.Template
	out  bytes.Buffer
	err  error
)

if tmpl, err = mustache.Parse([]byte("User: {{>card.mustache}}"), "templates"); err != nil {
	log.Fatal(err)
}

enc := mustache.NewEncoder(&out)
if err = enc.Encode(tmpl, mustache.StringMap{"name": "Gopher"}); err != nil {
	log.Fatal(err)
}

fmt.Println(out.String()) // User: <b>Gopher</b>
```

Partial paths may contain letters, digits, underscores, periods, and forward slashes, such as `parts/card.mustache`. They are joined to the base directory passed to `Parse`. Nested partials use that same base directory. Files are read during parsing, and repeated references to the same resolved path share one snapshot within a `Parse` call. Parse again to pick up file changes. Recursive partial inclusion returns an error. Partial syntax and file failures match `ErrInvalidSyntax` through `errors.Is`. File failures also wrap their underlying cause, such as `os.ErrNotExist`. Read and close errors retain the partial path and both causes when they fail together.

## Supported data

Data that implements `Marshaler` uses that provider directly. Every other type uses reflection metadata cached by the parsed template and shared safely across its encoders. The cache stores type descriptions, exported field indexes, and converted map lookup keys; it does not retain rendered data instances. Reuse parsed templates to amortize metadata construction.

| Data | Use |
| --- | --- |
| `Marshaler` | Supply data directly, with priority over reflection at roots and inside sections and lists. |
| Structs | Look up exported fields by their exact names or `mustache` tags. |
| Maps | Look up string, named-string, interface-held string, boolean, or numeric keys. Keys are converted from tag text to the map's key type. |
| Slices and arrays | Iterate elements with a list section, including typed structs, pointers, scalars, providers, and mixed interface values. |
| Strings, booleans, integers, unsigned integers, `uintptr`, floats, and complex numbers | Render a root scalar with `{{.}}`, or interpolate a selected field or map value. Named types are supported. |
| Pointers and interfaces | Follow the contained value, stopping when a value implements `Marshaler`. Nil values produce no interpolated text. |

A byte slice, including a named byte slice, is emitted as text when interpolated and as numeric bytes when iterated. Other collections, structs, and maps are data contexts rather than scalar text: access their fields or use sections instead of interpolating the object itself. String formatting methods are not invoked automatically. Functions, channels, and unsafe pointers return `ErrUnsupportedType` when used. Pointer/interface cycles are detected. Unused field values are not evaluated. Map keys without a supported textual conversion cannot be selected by name, and all tag names remain subject to the syntax above.

For reflected sections, false, nil, empty strings, and empty collections skip the body. Numeric zero and non-nil structs are truthy. A true boolean retains the current data; other nonempty scalar/object sections use the selected value. Arrays and slices iterate directly without allocating provider slices. Inverted sections retain the parent data when their value is empty or missing. Nil list elements supply an empty context; a nil `Marshaler` interface element still returns `ErrUnsupportedType`. Providers control their own receiver behavior, including typed nil receivers.

### Struct fields

Use exact exported names, or rename fields with a `mustache` tag:

```go
type User struct {
	Name   string `mustache:"name"`
	Secret string `mustache:"-"`
}
```

`{{name}}` selects `Name`; `{{Name}}` and `{{Secret}}` select nothing. Unexported fields are hidden. Embedded fields follow Go's promoted-field visibility; naming or excluding an embedded field with a tag prevents its children from being promoted. Duplicate tag names are treated as ambiguous and hidden. Nested objects are available through sections or dotted paths such as `{{User.Name}}`; dotted traversal stops at providers, which should be entered with a section.

The existing map wrappers (`StringMap`, `BytesMap`, and `InterfaceMap`) remain providers with exact-key lookups. The exported slice adapters (`StringSlice`, `ByteSlice`, `IntSlice`, `Int32Slice`, `Int64Slice`, `Float32Slice`, and `Float64Slice`) still expose `Values()` to convert a slice to `[]Marshaler`. Conversion is unnecessary for ordinary reflected lists. Providers retain the direct callback formatting path; reflection map lookups have additional costs, detailed in the [reflection measurements](benchmarks/REFLECTION.md).

### Using the reflection path

Pass ordinary Go data directly to `Encode`; no provider implementation or registration is required. For example, using the imports from the quick start:

```go
type Person struct {
	Name   string `mustache:"name"`
	Secret string `mustache:"-"`
}

var (
	tmpl *mustache.Template
	out  bytes.Buffer
	err  error
	data = struct {
		People []Person `mustache:"people"`
	}{
		People: []Person{{Name: "Go"}, {Name: "Mustache"}},
	}
)

if tmpl, err = mustache.Parse([]byte("{{#people}}[{{name}}]{{/people}}"), ""); err != nil {
	log.Fatal(err)
}

enc := mustache.NewEncoder(&out)
if err = enc.Encode(tmpl, &data); err != nil {
	log.Fatal(err)
}

fmt.Println(out.String()) // [Go][Mustache]
```

The pointer root, tagged struct fields, and typed list all use reflection. If a selected object implements `Marshaler`, its provider takes precedence when entered as a section or list element. Dotted paths stop at providers; use a section to invoke one.

Metadata is built lazily for the types and keys encountered during rendering. The cache belongs to the parsed template, is shared with sections and partials, and supports concurrent use by separate encoders. Reusing a template avoids rebuilding metadata; each render still reads the current data, so sequential changes to field or map values are visible. Cache entries retain types and lookup keys until the template is collected, never rendered data instances. Callers must synchronize concurrent data mutations.

Reflection uses standard Go APIs without unsafe access. Struct fields and typed list elements reuse cached descriptions without building provider slices. Common `map[string]interface{}`, `map[string]string`, and `map[string][]byte` inputs use direct key lookups, including inside sections and lists. Interface-valued map lookups avoid copying values through reflection; raw string and byte maps still box selected values. Other map types use `reflect.Value.MapIndex`, whose successful lookups allocate even after metadata is warm. `StringMap` and `BytesMap` render scalar values directly without changing their public `Get` behavior. See the [optimization measurements](benchmarks/RENDERING.md) for warmed rendering, parsing, and buffer-retention tradeoffs.

### Custom data providers

The provider interface is now named `Marshaler` (formerly `Aficionado`), following Go's `encoding/json` naming convention. Update explicit type references, including `[]Aficionado`, to `Marshaler` and `[]Marshaler`. The method remains `MarshalMustache(*Renderer) error`, so existing provider implementations need no method changes.

Implement `Marshaler.MarshalMustache` and return the result of `Renderer.ForEach`. The callback resolves each key requested by the template:

```go
// User supplies a name to templates.
type User struct {
	Name string
}

// MarshalMustache renders the user's values.
func (u User) MarshalMustache(r *mustache.Renderer) (err error) {
	return r.ForEach(u.get)
}

func (u User) get(key string) (v interface{}) {
	switch key {
	case "name":
		return u.Name
	default:
		return nil
	}
}
```

Pass a template containing `{{name}}` and `User{Name: "Gopher"}` to `Encoder.Encode(template, data)`. Call `ForEach` once per provider invocation; a second call returns `ErrForEachSet`.

## Current limitations

- Comments, delimiter changes, lambdas, and the `{{&name}}` unescaped form are unsupported. Use triple braces for unescaped values.
- Map providers use exact keys. Reflected objects support dotted traversal. Section bodies receive the selected section value without a parent-context lookup stack.
- Parser validation is incomplete: some unfinished tags and mismatched section names may be accepted.
- `ErrUnsupportedType` identifies unsupported data, including `[]Marshaler{nil}`, and `ErrInvalidSyntax` identifies parser failures. Missing or invalid partial files match `ErrInvalidSyntax` through `errors.Is`.

## Migrating from callback rendering

`Template.Render(data, callback)` and the package-level `mustache.Render` helper have been removed. Parse the source with `mustache.Parse`, then render with `mustache.NewEncoder(writer).Encode(template, data)`.

To capture output, use a `bytes.Buffer` as the writer and read its bytes or string after a successful `Encode` call. Rendering errors leave the writer untouched; writer failures may leave partial output.

Rendering errors from built-in map providers, root lists, and list sections now propagate instead of being discarded or overwritten. Custom providers should return the error from `Renderer.ForEach`, as in the example above.

## Benchmarks

Measured on 2026-12-14 using an Apple M3, macOS 26.5.2, Go 1.27.3 (`darwin/arm64`), one Go CPU, and default GC/memory-limit settings. The local production code is from `69e2cf8`; the comparison harness is unchanged, and `hoisie/mustache` is pinned to `6375acf62c69` (`v0.0.0-20160804235033-6375acf62c69`) in [benchmarks/go.mod](benchmarks/go.mod). Tables report medians of five 200 ms samples run sequentially without race or coverage instrumentation. Lower values are better; small timing differences do not establish statistical significance.

The [optimization report](benchmarks/RENDERING.md) records before/after results for map lookup, reflection, list rendering, escaping, parsing, partials, buffer retention, and parallel rendering, including measured regressions and memory tradeoffs.

### Rendering compared with hoisie/mustache

Both libraries render the same templates and raw maps/lists to owned strings after parsing and warm-up. Local rendering reuses an encoder with a `strings.Builder` reset per operation; hoisie returns a string. Construction and output checks are outside the render timer. Common interface-valued maps use direct local key lookups, including maps inside lists. No custom providers are substituted for the comparison.

| Workload | Local ns/op | Hoisie ns/op | Local B/op | Hoisie B/op | Local allocs/op | Hoisie allocs/op |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Literal | 51.24 | 75.56 | 16 | 168 | 1 | 5 |
| Value | 118.7 | 186.3 | 16 | 216 | 1 | 9 |
| RepeatedValues | 810.3 | 1836 | 112 | 1160 | 1 | 70 |
| Escaped | 205.2 | 302.5 | 80 | 456 | 1 | 10 |
| EscapeDense | 1887 | 3011 | 2048 | 6712 | 1 | 14 |
| Unescaped | 107.4 | 159.2 | 16 | 200 | 1 | 7 |
| Numbers | 255.3 | 458.4 | 16 | 312 | 1 | 17 |
| MissingValue | 103.6 | 115 | 16 | 184 | 1 | 6 |
| Section | 201.9 | 304.2 | 16 | 288 | 1 | 13 |
| Inverted | 130.4 | 180.6 | 8 | 232 | 1 | 9 |
| LargeTemplate | 5843 | 14796 | 3072 | 17432 | 1 | 523 |
| List10 | 1031 | 1823 | 160 | 1896 | 1 | 62 |
| List100 | 9486 | 15810 | 1536 | 17304 | 1 | 518 |
| NestedSections | 388.8 | 597.8 | 16 | 496 | 1 | 23 |

Local rendering allocates less in these fixtures, with one allocation for owned output. Escaping fixtures have different output lengths: local rendering emits numeric entities for `<`, `>`, and `&`, while hoisie emits named entities. Both representations are checked explicitly before timing.

The [raw comparison samples](benchmarks/results/rendering-comparison-after.txt) include every render fixture. Parsing uses resident source; combined benchmarks include local encoder construction and an owned output string. Those paths are covered by the benchmark smoke check, while the [optimization report](benchmarks/RENDERING.md) separately measures literal/nested parsing and partial file I/O. These results do not demonstrate Mustache specification conformance or guarantee performance on other hosts. See the [benchmark methodology](benchmarks/README.md) for fixture details and historical results.

### Reflection and provider costs

These local fixtures reuse preconstructed data and write to `io.Discard`, excluding owned-string output costs. Warm rows reuse a parsed template and encoder after output validation. The cold row parses a fresh template and builds its first metadata on every operation, so it includes parsing as well as first rendering. These numbers are separate from the hoisie comparison above.

| Workload | ns/op | B/op | allocs/op |
| --- | ---: | ---: | ---: |
| Struct | 125.6 | 0 | 0 |
| StructPointer | 131.3 | 0 | 0 |
| TypedList100 | 4743 | 0 | 0 |
| ProviderList100 | 4218 | 0 | 0 |
| RawMap | 143.1 | 0 | 0 |
| Provider | 67.4 | 0 | 0 |
| Array | 188 | 0 | 0 |
| Cold parse + first render | 1095 | 2123 | 31 |

Struct, StructPointer, RawMap, and Provider each render `{{Name}}/{{Count}}`; Provider uses `InterfaceMap`. TypedList100 and ProviderList100 each render one name per item, using a typed struct slice and a provider slice respectively. Warm zero-allocation results apply to these fixtures: buffer growth, pool misses, caller-side boxing, complex-number formatting, and other map types can allocate. See the [raw root samples](benchmarks/results/rendering-root-after.txt), [current optimization report](benchmarks/RENDERING.md), and [historical reflection measurements](benchmarks/REFLECTION.md).

### Reproducing the measurements

From the repository root:

```sh
# Same raw map/list workloads for both libraries; includes output ownership.
(cd benchmarks && GOMAXPROCS=1 go test -run '^$' -bench '^BenchmarkRender$' -benchmem -benchtime=200ms -count=5 -cpu=1 ./...)

# Local reflection/provider workloads writing to io.Discard.
GOMAXPROCS=1 go test -run '^$' -bench '^BenchmarkEncoderReflection' -benchmem -benchtime=200ms -count=5 -cpu=1 .
```

Close other intensive workloads and compare runs on the same machine and Go version. The comparison dependency stays in the separate benchmark module; the library uses only the standard library.

## Development

Run the tests and static checks:

```sh
go test ./...
go vet ./...
```

See [TESTING.md](TESTING.md) for race checks, coverage measurement, and the current statement coverage and remaining gaps. The separate [benchmark suite](benchmarks/README.md) compares parsing and rendering with `hoisie/mustache` and records reproducible baseline measurements. Contributions should follow [AGENTS.md](AGENTS.md) and [STYLEGUIDE.md](STYLEGUIDE.md).

The root package owns the public encoder, template, renderer, and data adapters. [internal/syntax](internal/syntax) owns parsing and partial loading; [internal/data](internal/data) owns cached reflection; [internal/buffer](internal/buffer) owns buffer reuse. Primary types keep their definitions and methods in one file, and each package's standalone helpers live in `utils.go`.

## License

The repository's [LICENCE](LICENCE) file is currently empty.
