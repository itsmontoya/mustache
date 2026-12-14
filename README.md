# Mustache &emsp; [![GoDoc][GoDoc Badge]][GoDoc URL] [![Coverage][Coverage Badge]][Coverage URL] [![CI][CI Badge]][CI URL] [![Go Version][Go Version Badge]][Go Version URL] [![MIT licensed][License Badge]][License URL]

[GoDoc Badge]: https://pkg.go.dev/badge/github.com/itsmontoya/mustache
[GoDoc URL]: https://pkg.go.dev/github.com/itsmontoya/mustache
[Coverage Badge]: https://codecov.io/gh/itsmontoya/mustache/branch/master/graph/badge.svg
[Coverage URL]: https://codecov.io/gh/itsmontoya/mustache
[CI Badge]: https://github.com/itsmontoya/mustache/actions/workflows/ci.yml/badge.svg
[CI URL]: https://github.com/itsmontoya/mustache/actions/workflows/ci.yml
[Go Version Badge]: https://img.shields.io/badge/Go-1.27.3+-00ADD8?logo=go&logoColor=white
[Go Version URL]: go.mod
[License Badge]: https://img.shields.io/badge/license-MIT-blue.svg
[License URL]: LICENSE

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

Measured on 2026-12-14 using an Apple M3, macOS 26.5.2, Go 1.27.3 (`darwin/arm64`), one Go CPU, and default GC/memory-limit settings. Local library source is `56bb811`; [cbroglie/mustache v1.4.2](https://github.com/cbroglie/mustache/tree/v1.4.2) is pinned in [benchmarks/go.mod](benchmarks/go.mod). The standard-library engines use Go 1.27.3. Tables report medians of five 200 ms samples, run sequentially without race or coverage instrumentation. Small timing differences do not establish statistical significance.

### Rendering compared with cbroglie and Go templates

All four engines render equivalent fixtures from raw maps/lists into owned strings through a reset `strings.Builder`. Local rendering uses `Encoder.Encode`, cbroglie uses `Template.FRender`, and Go templates use `Template.Execute`. Parsing, setup, output validation, and the first execution are outside the render timer. No custom local providers are substituted.

`text/template + html` applies the built-in `html` function to every escaped Mustache interpolation; these figures include explicit escaping rather than raw text execution. `html/template` uses contextual auto-escaping. Its unescaped fixture receives a preconstructed `html.HTML` value for the same trusted payload. The local library emits numeric entities for `<`, `>`, and `&`; the other engines emit named entities, so escaping output lengths differ. All expected representations are checked before timing.

Time in **ns/op**; lower is better:

| Workload | Local | cbroglie | text/template + html | html/template |
| --- | ---: | ---: | ---: | ---: |
| Literal | 49.64 | 54.46 | 55.82 | 59.32 |
| Value | 116.6 | 187.7 | 441.4 | 451.3 |
| RepeatedValues | 807.8 | 2069 | 5760 | 6117 |
| Escaped | 205.1 | 415.8 | 665.1 | 626 |
| EscapeDense | 1789 | 5366 | 5569 | 5091 |
| Unescaped | 104.9 | 142.3 | 163.8 | 404.1 |
| Numbers | 250.4 | 467.6 | 1335 | 1421 |
| MissingValue | 112.2 | 107.2 | 131.6 | 423.4 |
| Section | 193.8 | 335.3 | 525 | 546.8 |
| Inverted | 130 | 185.3 | 321.7 | 337.8 |
| LargeTemplate | 5935 | 17964 | 49065 | 48922 |
| List10 | 1046 | 2079 | 4182 | 4230 |
| List100 | 9476 | 18670 | 41067 | 40786 |
| NestedSections | 374.8 | 686.7 | 1008 | 1048 |

Memory per operation, shown as **B/op / allocs/op**:

| Workload | Local | cbroglie | text/template + html | html/template |
| --- | ---: | ---: | ---: | ---: |
| Literal | 16 / 1 | 56 / 3 | 144 / 3 | 144 / 3 |
| Value | 16 / 1 | 112 / 8 | 264 / 10 | 296 / 11 |
| RepeatedValues | 112 / 1 | 1056 / 71 | 2168 / 103 | 2680 / 119 |
| Escaped | 80 / 1 | 552 / 15 | 624 / 17 | 568 / 14 |
| EscapeDense | 2048 / 1 | 9824 / 19 | 7816 / 21 | 6096 / 14 |
| Unescaped | 16 / 1 | 88 / 5 | 176 / 5 | 256 / 9 |
| Numbers | 16 / 1 | 208 / 16 | 504 / 25 | 600 / 28 |
| MissingValue | 16 / 1 | 80 / 5 | 168 / 5 | 280 / 10 |
| Section | 16 / 1 | 216 / 13 | 296 / 12 | 328 / 13 |
| Inverted | 8 / 1 | 152 / 8 | 224 / 8 | 224 / 8 |
| LargeTemplate | 3072 / 1 | 14616 / 524 | 22897 / 780 | 26993 / 908 |
| List10 | 160 / 1 | 1776 / 64 | 1816 / 71 | 2136 / 81 |
| List100 | 1536 / 1 | 17088 / 521 | 16760 / 615 | 19960 / 715 |
| NestedSections | 16 / 1 | 424 / 23 | 472 / 21 | 536 / 23 |

The [full comparison report](benchmarks/COMPARISON.md) includes parsing and parse-plus-render results, version details, methodology, and raw samples. Go's templates use native `with`, `range`, and `if not` syntax; source lengths and feature sets differ from Mustache. `html/template`'s first execution performs contextual-escaping work, which is included in the combined benchmark and excluded from warmed rendering. These measurements cover successful single-threaded in-memory fixtures, not general syntax conformance or performance guarantees on other hosts.

### Reflection and provider costs

These local fixtures write to `io.Discard`, excluding ownership of an output string. Warm rows reuse preconstructed data, a parsed template, and an encoder after output validation. The cold row parses a new template and constructs its first metadata on every operation. These figures are separate from the four-engine comparison above.

| Workload | ns/op | B/op | allocs/op |
| --- | ---: | ---: | ---: |
| Struct | 127.3 | 0 | 0 |
| StructPointer | 132.4 | 0 | 0 |
| TypedList100 | 4798 | 0 | 0 |
| ProviderList100 | 4329 | 0 | 0 |
| RawMap | 146.9 | 0 | 0 |
| Provider | 68.29 | 0 | 0 |
| Array | 188.9 | 0 | 0 |
| Cold parse + first render | 1096 | 2123 | 31 |

Struct, StructPointer, RawMap, and Provider render `{{Name}}/{{Count}}`; Provider uses `InterfaceMap`. The list fixtures render one name per item through typed structs or providers. Warm zero-allocation results apply to these fixtures; growth, pool misses, caller-side boxing, complex formatting, and other map types can allocate. See the [raw reflection samples](benchmarks/results/cbroglie-stdlib-reflection.txt) and [historical optimization report](benchmarks/RENDERING.md).

### Reproducing the measurements

From the repository root:

```sh
# Four engines; owned output strings. Use -bench . for all three phases.
(cd benchmarks && GOMAXPROCS=1 go test -run '^$' -bench '^BenchmarkRender$' -benchmem -benchtime=200ms -count=5 -cpu=1 ./...)

# Local reflection/provider workloads writing to io.Discard.
GOMAXPROCS=1 go test -run '^$' -bench '^BenchmarkEncoderReflection' -benchmem -benchtime=200ms -count=5 -cpu=1 .
```

Close other intensive workloads and compare runs on the same machine and Go version. External comparison dependencies stay in the separate benchmark module; the library uses only the standard library. Historical hoisie measurements remain in the [benchmark archive](benchmarks/README.md).

## Development

Run the tests and static checks:

```sh
go test ./...
go vet ./...
```

See [TESTING.md](TESTING.md) for race checks, coverage measurement, and the current statement coverage and remaining gaps. The separate [benchmark suite](benchmarks/README.md) compares parsing and rendering with `cbroglie/mustache`, `text/template`, and `html/template` and records reproducible baseline measurements. Contributions should follow [AGENTS.md](AGENTS.md) and [STYLEGUIDE.md](STYLEGUIDE.md).

The root package owns the public encoder, template, renderer, and data adapters. [internal/syntax](internal/syntax) owns parsing and partial loading; [internal/data](internal/data) owns cached reflection; [internal/buffer](internal/buffer) owns buffer reuse. Primary types keep their definitions and methods in one file, and each package's standalone helpers live in `utils.go`.

## License

The repository's [LICENCE](LICENCE) file is currently empty.
