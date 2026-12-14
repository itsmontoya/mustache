# Mustache &emsp; [![GoDoc][GoDoc Badge]][GoDoc URL] [![Coverage][Coverage Badge]][Coverage URL] [![CI][CI Badge]][CI URL] [![Go Version][Go Version Badge]][Go Version URL]

Mustache is a Go template parser and renderer with escaped values, sections, inverted sections, file partials, and custom data providers. It implements a subset of Mustache syntax and uses only the Go standard library. External comparison tooling lives in the separate [benchmark module](benchmarks/README.md).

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

## Template syntax

| Syntax | Behavior |
| --- | --- |
| `{{name}}` | Looks up a value and escapes `&`, `<`, `>`, double quotes, and single quotes. |
| `{{{html}}}` | Inserts a value without escaping. |
| `{{#enabled}}...{{/enabled}}` | Renders a section with its data or repeats it for list elements. A boolean `true` retains the current data; `false` or a missing value skips the section. |
| `{{^items}}...{{/items}}` | Renders an inverted section for `false`, nil/missing values, or supported empty strings, maps, and slices. |
| `{{.}}` | Reads the current scalar inside a primitive list section. |
| `{{>card.mustache}}` | Includes a partial file loaded during parsing. |

Variable names accept ASCII letters and periods. A dotted key such as `{{person.name}}` is passed to the data provider literally; built-in maps do not traverse nested objects. Digits and underscores in variable names are unsupported. Spaces, tabs, and newlines may surround tag names.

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

Partial paths may contain letters, periods, and forward slashes, such as `parts/card.mustache`. They are joined to the base directory passed to `Parse`. Nested partials use that same base directory. Files are read during parsing; parse again to pick up file changes. Partial syntax and file failures match `ErrInvalidSyntax` through `errors.Is`. File failures also wrap their underlying cause, such as `os.ErrNotExist`. Read and close errors retain the partial path and both causes when they fail together.

## Supported data

Root data and section values can use the following forms:

| Data | Use |
| --- | --- |
| `map[string]string`, `map[string][]byte`, `map[string]interface{}` | Look up values by key. The package also provides `StringMap`, `BytesMap`, and `InterfaceMap` wrappers. |
| `Aficionado` | Supply values through a custom provider. |
| `[]Aficionado` | Iterate providers with a list section. |
| `[]interface{}` | Iterate supported maps and providers. |
| `[]string`, `[]byte`, `[]int`, `[]int32`, `[]int64`, `[]float32`, `[]float64` | Iterate primitive values through `{{.}}`. A byte slice used as a list produces numeric byte values. |

Interpolated values support strings, byte slices, booleans, all built-in signed and unsigned integer types except `uintptr`, and `float32`/`float64`. A byte slice used as an interpolated value is emitted as text. Nil or missing values render no text. Arbitrary structs require an `Aficionado` implementation.

The exported slice adapters (`StringSlice`, `ByteSlice`, `IntSlice`, `Int32Slice`, `Int64Slice`, `Float32Slice`, and `Float64Slice`) also expose `Values()` to convert a slice to `[]Aficionado`.

### Custom data providers

Implement `Aficionado.MarshalMustache` and return the result of `Renderer.ForEach`. The callback resolves each key requested by the template:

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
- Built-in maps use exact keys. Section bodies receive the selected section value without a parent-context lookup stack.
- Parser validation is incomplete: some unfinished tags and mismatched section names may be accepted.
- `ErrUnsupportedType` identifies unsupported data, including `[]Aficionado{nil}`, and `ErrInvalidSyntax` identifies parser failures. Missing or invalid partial files match `ErrInvalidSyntax` through `errors.Is`.

## Migrating from callback rendering

Use `mustache.NewEncoder(writer).Encode(template, data)` for new code. `Template.Render` remains as a deprecated compatibility API; its callback receives borrowed bytes that must be copied before retaining them, and it can receive partial output alongside an error. The deprecated package-level `mustache.Render` helper remains a no-op.

Rendering errors from built-in map providers, root lists, and list sections now propagate instead of being discarded or overwritten. Custom providers should return the error from `Renderer.ForEach`, as in the example above.

## Development

Run the tests and static checks:

```sh
go test ./...
go vet ./...
```

See [TESTING.md](TESTING.md) for race checks, coverage measurement, and the remaining gaps behind the current 99.1% statement coverage. The separate [benchmark suite](benchmarks/README.md) compares parsing and rendering with `hoisie/mustache` and records reproducible baseline measurements. Contributions should follow [AGENTS.md](AGENTS.md) and [STYLEGUIDE.md](STYLEGUIDE.md).

The root package owns the public encoder, template, renderer, and data adapters. [internal/syntax](internal/syntax) owns parsing and partial loading; [internal/buffer](internal/buffer) owns buffer reuse. Primary types keep their definitions and methods in one file, and each package's standalone helpers live in `utils.go`.

## License

The repository's [LICENCE](LICENCE) file is currently empty.

[GoDoc Badge]: https://pkg.go.dev/badge/github.com/itsmontoya/mustache
[GoDoc URL]: https://pkg.go.dev/github.com/itsmontoya/mustache
[Coverage Badge]: https://codecov.io/gh/itsmontoya/mustache/branch/master/graph/badge.svg
[Coverage URL]: https://codecov.io/gh/itsmontoya/mustache
[CI Badge]: https://github.com/itsmontoya/mustache/actions/workflows/ci.yml/badge.svg
[CI URL]: https://github.com/itsmontoya/mustache/actions/workflows/ci.yml
[Go Version Badge]: https://img.shields.io/badge/Go-1.27.3+-00ADD8?logo=go&logoColor=white
[Go Version URL]: go.mod
