# Mustache &emsp; [![GoDoc][GoDoc Badge]][GoDoc URL] [![Coverage][Coverage Badge]][Coverage URL] [![CI][CI Badge]][CI URL] [![Go Version][Go Version Badge]][Go Version URL]

Mustache is a Go template parser and renderer with escaped values, sections, inverted sections, file partials, and custom data providers. It implements a subset of Mustache syntax and uses only the Go standard library. External comparison tooling lives in the separate [benchmark module](benchmarks/README.md).

## Installation

Use Go 1.27.3 or newer, as specified in [go.mod](go.mod):

```sh
go get github.com/itsmontoya/mustache
```

## Quick start

Parse a template, then render it with a map:

```go
package main

import (
	"fmt"
	"log"

	"github.com/itsmontoya/mustache"
)

func main() {
	var (
		tmpl *mustache.Template
		out  string
		err  error
	)

	if tmpl, err = mustache.Parse([]byte("<p>Hello {{name}}!</p>"), ""); err != nil {
		log.Fatal(err)
	}

	if err = tmpl.Render(map[string]string{"name": "Gopher"}, func(b []byte) {
		out = string(b)
	}); err != nil {
		log.Fatal(err)
	}

	fmt.Println(out)
}
```

Output:

```html
<p>Hello Gopher!</p>
```

`Parse(source, baseDir)` takes template bytes and a directory for partial files. Pass `""` when no explicit directory is needed. The parsed template retains the source bytes, so keep them unchanged while using it.

`Template.Render(data, callback)` delivers output to a non-nil callback. Its byte slice belongs to a buffer pool and is valid only during that callback. Convert it to a string or copy it before retaining it. A callback can receive partial output even when rendering returns an error; check the error before using that output.

Parse once and reuse the template for subsequent renders. Concurrent rendering is supported when callers keep the template source unchanged and manage their data and callbacks without races.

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
	out  string
	err  error
)

if tmpl, err = mustache.Parse([]byte("{{#items}}[{{.}}]{{/items}}{{^items}}No items{{/items}}"), ""); err != nil {
	log.Fatal(err)
}

if err = tmpl.Render(mustache.InterfaceMap{
	"items": []string{"Go", "Mustache"},
}, func(b []byte) {
	out = string(b)
}); err != nil {
	log.Fatal(err)
}

fmt.Println(out) // [Go][Mustache]
```

With `"items": []string{}`, the output is `No items`. To iterate a list supplied as the root data, wrap its body in `{{#.}}...{{/.}}`.

### Partials

Given `templates/card.mustache` containing `<b>{{name}}</b>`, parse a template with that directory as the base:

```go
var (
	tmpl *mustache.Template
	out  string
	err  error
)

if tmpl, err = mustache.Parse([]byte("User: {{>card.mustache}}"), "templates"); err != nil {
	log.Fatal(err)
}

if err = tmpl.Render(mustache.StringMap{"name": "Gopher"}, func(b []byte) {
	out = string(b)
}); err != nil {
	log.Fatal(err)
}

fmt.Println(out) // User: <b>Gopher</b>
```

Partial paths may contain letters, periods, and forward slashes, such as `parts/card.mustache`. They are joined to the base directory passed to `Parse`. Nested partials use that same base directory. Files are read during parsing; parse again to pick up file changes. Missing files and partial syntax failures return `ErrInvalidSyntax`.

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

Pass `User{Name: "Gopher"}` to `Template.Render` with a template containing `{{name}}`. Call `ForEach` once per provider invocation; a second call returns `ErrForEachSet`.

## Current limitations

- The package-level `mustache.Render` function is a no-op placeholder. Use `mustache.Parse` followed by `Template.Render`.
- Comments, delimiter changes, lambdas, and the `{{&name}}` unescaped form are unsupported. Use triple braces for unescaped values.
- Built-in maps use exact keys. Section bodies receive the selected section value without a parent-context lookup stack.
- Parser validation is incomplete: some unfinished tags and mismatched section names may be accepted.
- `ErrUnsupportedType` identifies unsupported data and `ErrInvalidSyntax` identifies parser failures, but error propagation is incomplete. Built-in map providers and root list rendering discard renderer errors; list sections can overwrite an earlier provider error. A nil error therefore does not guarantee complete output for invalid data.

## Development

Run the tests and static checks:

```sh
go test ./...
go vet ./...
```

See [TESTING.md](TESTING.md) for race checks, coverage measurement, and the remaining gaps behind the current 98.6% statement coverage. The separate [benchmark suite](benchmarks/README.md) compares parsing and rendering with `hoisie/mustache` and records reproducible baseline measurements. Contributions should follow [AGENTS.md](AGENTS.md) and [STYLEGUIDE.md](STYLEGUIDE.md).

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
