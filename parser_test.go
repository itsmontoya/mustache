package mustache

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	var tests = []struct {
		name string
		src  string
		want string
	}{
		{name: "empty"},
		{name: "literal", src: "hello", want: "hello"},
		{name: "single braces", src: "a {b} { c", want: "a {b} { c"},
		{name: "adjacent values", src: "{{name}}{{name}}", want: "PandaPanda"},
		{name: "value whitespace", src: "{{ \t\nname \t\n}}", want: "Panda"},
		{name: "dotted key", src: "{{person.name}}", want: "Gopher"},
		{name: "unescaped whitespace", src: "{{{ \t\nhtml \t\n}}}", want: "<b>hello</b>"},
		{name: "unescaped dotted key", src: "{{{person.html}}}", want: "<i>hi</i>"},
		{name: "ampersand", src: "{{&html}}", want: "<b>hello</b>"},
		{name: "ampersand whitespace", src: "{{& \t\nhtml \t\n}}", want: "<b>hello</b>"},
		{name: "ampersand dotted key", src: "{{&person.html}}", want: "<i>hi</i>"},
		{name: "comment", src: "a{{! ignore me }}b", want: "ab"},
		{name: "section", src: "{{#show}}{{name}}{{/show}}", want: "Panda"},
		{name: "section whitespace", src: "{{# \tshow \t\n}}{{name}}{{/show}}", want: "Panda"},
		{name: "inverted", src: "{{^hidden}}visible{{/hidden}}", want: "visible"},
		{name: "inverted whitespace", src: "{{^ \thidden \t\n}}visible{{/hidden}}", want: "visible"},
		{name: "nested sections", src: "{{#show}}a{{#show}}b{{/show}}{{^hidden}}c{{/hidden}}d{{/show}}", want: "abcd"},
		{name: "nested closing whitespace", src: "{{#show}}a{{^hidden}}b{{ / hidden }}c{{ / show }}", want: "abc"},
	}

	data := InterfaceMap{"name": "Panda", "person.name": "Gopher", "html": "<b>hello</b>", "person.html": "<i>hi</i>", "show": true, "hidden": false}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := test([]byte(tt.src), data, tt.want); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestParsePartial(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0o700); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(dir, "sub", "part.mustache"), []byte("Hi {{name}}"), 0o600); err != nil {
		t.Fatal(err)
	}

	var sources = []string{
		"before {{>sub/part.mustache}} after",
		"before {{> \t\nsub/part.mustache \t\n}} after",
	}

	for _, src := range sources {
		t.Run(src, func(t *testing.T) {
			tmpl, err := Parse([]byte(src), dir)
			if err != nil {
				t.Fatal(err)
			}

			var out bytes.Buffer
			if err = NewEncoder(&out).Encode(tmpl, StringMap{"name": "Panda"}); err != nil {
				t.Fatal(err)
			}

			if got, want := out.String(), "before Hi Panda after"; got != want {
				t.Errorf("rendered %q, want %q", got, want)
			}
		})
	}
}

func TestParsePartialErrors(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "invalid.mustache"), []byte("{{@}} trailing"), 0o600); err != nil {
		t.Fatal(err)
	}

	var sources = []string{
		"{{>missing.mustache}}",
		"{{>missing.mustache}} tail",
		"{{>invalid.mustache}}",
		"{{>invalid.mustache}} tail",
	}

	for _, src := range sources {
		t.Run(src, func(t *testing.T) {
			tmpl, err := Parse([]byte(src), dir)
			if !errors.Is(err, ErrInvalidSyntax) || tmpl != nil {
				t.Errorf("Parse(%q) = (%v, %v), want (nil, ErrInvalidSyntax)", src, tmpl, err)
			}
		})
	}
}

func TestParseRepeatedPartials(t *testing.T) {
	dir := t.TempDir()
	name := filepath.Join(dir, "card")
	source := []byte("{{#show}}{{>card}}{{/show}}{{>card}}{{^hidden}}{{>card}}{{/hidden}}")
	for _, word := range []string{"first", "second"} {
		if err := os.WriteFile(name, []byte(word+" {{name}};"), 0o600); err != nil {
			t.Fatal(err)
		}

		tmpl, err := Parse(source, dir)
		if err != nil {
			t.Fatal(err)
		}

		var out bytes.Buffer
		if err = NewEncoder(&out).Encode(tmpl, InterfaceMap{"show": true, "name": "Go"}); err != nil {
			t.Fatal(err)
		}

		if got, want := out.String(), strings.Repeat(word+" Go;", 3); got != want {
			t.Errorf("rendered %q, want %q", got, want)
		}
	}
}

func TestParseInvalidSyntaxSentinel(t *testing.T) {
	var sources = []string{
		"{{@}} trailing",
		"{{#show}}ok{{/other}}",
		"{{#show}}a{{^hidden}}b{{ / other }}c{{ / show }}",
	}

	for _, src := range sources {
		t.Run(src, func(t *testing.T) {
			tmpl, err := Parse([]byte(src), "")
			if err != ErrInvalidSyntax || tmpl != nil {
				t.Fatalf("Parse(%q) = (%v, %v), want (nil, ErrInvalidSyntax)", src, tmpl, err)
			}
		})
	}
}

func TestParseMaxSectionDepth(t *testing.T) {
	var tests = []struct {
		name  string
		depth int
		valid bool
	}{
		{name: "at limit", depth: 1024, valid: true},
		{name: "over limit", depth: 1025},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := strings.Repeat("{{#x}}", tt.depth) + "body" + strings.Repeat("{{/x}}", tt.depth)
			tmpl, err := Parse([]byte(source), "")
			if tt.valid {
				if err != nil || tmpl == nil {
					t.Fatalf("Parse depth %d = (%v, %v), want non-nil template and nil error", tt.depth, tmpl, err)
				}

				return
			}

			if !errors.Is(err, ErrInvalidSyntax) || tmpl != nil {
				t.Errorf("Parse depth %d = (%v, %v), want (nil, ErrInvalidSyntax)", tt.depth, tmpl, err)
			}
		})
	}
}

func TestParsePartialIOErrors(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "directory"), 0o700); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(dir, "nested.mustache"), []byte("{{>missing.mustache}}"), 0o600); err != nil {
		t.Fatal(err)
	}

	var tests = []struct {
		name    string
		source  string
		path    string
		errPath string
		missing bool
	}{
		{name: "open", source: "{{>missing.mustache}}", path: "missing.mustache", errPath: "missing.mustache", missing: true},
		{name: "read", source: "{{>directory}}", path: "directory", errPath: filepath.Join(dir, "directory")},
		{name: "nested partial", source: "{{>nested.mustache}}", path: "missing.mustache", errPath: "missing.mustache", missing: true},
		{name: "section body", source: "{{#show}}{{>missing.mustache}}{{/show}}", path: "missing.mustache", errPath: "missing.mustache", missing: true},
		{name: "inverted body", source: "{{^show}}{{>missing.mustache}}{{/show}}", path: "missing.mustache", errPath: "missing.mustache", missing: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpl, err := Parse([]byte(tt.source), dir)
			if tmpl != nil || !errors.Is(err, ErrInvalidSyntax) {
				t.Fatalf("Parse = (%v, %v), want (nil, wrapped ErrInvalidSyntax)", tmpl, err)
			}

			if tt.missing && !errors.Is(err, os.ErrNotExist) {
				t.Errorf("missing-file cause was lost: %v", err)
			}

			wantContext := filepath.Join(dir, tt.path)
			if !strings.Contains(err.Error(), wantContext) {
				t.Errorf("error lacks partial path %q: %v", wantContext, err)
			}

			var pathErr *os.PathError
			if !errors.As(err, &pathErr) || pathErr.Path != tt.errPath {
				t.Errorf("file error was lost or has the wrong path: %v", err)
			}
		})
	}
}

func TestParsePartialConfinement(t *testing.T) {
	outer := t.TempDir()
	baseDir := filepath.Join(outer, "base")
	subDir := filepath.Join(baseDir, "sub")
	if err := os.MkdirAll(subDir, 0o700); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(outer, "outside.mustache"), []byte("secret"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(baseDir, "local.mustache"), []byte("local {{name}}"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(subDir, "card.mustache"), []byte("card {{name}}"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := os.Symlink("../outside.mustache", filepath.Join(baseDir, "escape.mustache")); err != nil {
		t.Fatal(err)
	}

	var tests = []struct {
		name    string
		source  string
		baseDir string
		chdir   bool
		want    string
		wantErr bool
	}{
		{name: "direct parent traversal", source: "{{>../outside.mustache}}", baseDir: baseDir, wantErr: true},
		{name: "nested parent traversal", source: "{{>sub/../../outside.mustache}}", baseDir: baseDir, wantErr: true},
		{name: "symlink escape", source: "{{>escape.mustache}}", baseDir: baseDir, wantErr: true},
		{name: "subdirectory partial", source: "{{>sub/card.mustache}}", baseDir: baseDir, want: "card Panda"},
		{name: "empty baseDir local partial", source: "{{>local.mustache}}", chdir: true, want: "local Panda"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.chdir {
				t.Chdir(baseDir)
			}

			tmpl, err := Parse([]byte(tt.source), tt.baseDir)
			if tt.wantErr {
				if !errors.Is(err, ErrInvalidSyntax) || tmpl != nil {
					t.Fatalf("Parse(%q) = (%v, %v), want (nil, ErrInvalidSyntax)", tt.source, tmpl, err)
				}

				return
			}

			if err != nil {
				t.Fatal(err)
			}

			var out bytes.Buffer
			if err = NewEncoder(&out).Encode(tmpl, StringMap{"name": "Panda"}); err != nil {
				t.Fatal(err)
			}

			if got := out.String(); got != tt.want {
				t.Errorf("rendered %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseWithPartials(t *testing.T) {
	type treeNode struct {
		Name     string
		Children []treeNode
	}

	treeData := treeNode{
		Name: "root",
		Children: []treeNode{
			{
				Name: "a",
				Children: []treeNode{
					{Name: "a1"},
				},
			},
			{Name: "b"},
		},
	}

	var tests = []struct {
		name     string
		source   string
		partials map[string][]byte
		data     interface{}
		want     string
	}{
		{
			name:     "missing partial nil map",
			source:   "a{{>missing}}b",
			partials: nil,
			want:     "ab",
		},
		{
			name:     "missing standalone indented partial",
			source:   "a\n  {{>missing}}\nb",
			partials: map[string][]byte{},
			want:     "a\nb",
		},
		{
			name:   "guarded recursive tree reflected",
			source: "{{>node}}",
			partials: map[string][]byte{
				"node": []byte("{{Name}}({{#Children}}{{>node}}{{/Children}})"),
			},
			data: treeData,
			want: "root(a(a1())b())",
		},
		{
			name:   "guarded recursive tree indented",
			source: "{{>node}}",
			partials: map[string][]byte{
				"node": []byte("* {{Name}}\n{{#Children}}\n  {{>node}}\n{{/Children}}"),
			},
			data: treeData,
			want: "* root\n  * a\n    * a1\n  * b\n",
		},
		{
			name:   "guarded recursive provider",
			source: "{{>node}}",
			partials: map[string][]byte{
				"node": []byte("{{content}}<{{#nodes}}{{>node}}{{/nodes}}>"),
			},
			data: InterfaceMap{
				"content": "X",
				"nodes": []Marshaler{
					InterfaceMap{"content": "Y", "nodes": []Marshaler{}},
				},
			},
			want: "X<Y<>>",
		},
		{
			name:   "nested standalone and inline partials",
			source: "  {{>outer}}\nend",
			partials: map[string][]byte{
				"outer":  []byte("start\n  {{>inner}}\n{{>inline}}!\n"),
				"inner":  []byte("a\nb\n"),
				"inline": []byte("x\ny"),
			},
			want: "  start\n    a\n    b\n  x\ny!\nend",
		},
		{
			name:   "indented partial with sections and blank lines",
			source: "  {{>body}}",
			partials: map[string][]byte{
				"body": []byte("top\n\n{{#show}}\n{{val}}\n{{/show}}\n{{^hide}}\n{{#items}}{{.}}\n{{/items}}\n{{/hide}}\n{{#off}}\nskip\n{{/off}}after\n{{#off}}\nskip\n{{/off}}\nnext\n{{#off}}x{{/off}}tail\n"),
			},
			data: InterfaceMap{
				"show":  true,
				"val":   "one\ntwo",
				"hide":  false,
				"items": []string{"i1", "i2"},
				"off":   false,
			},
			want: "  top\n  \n  one\ntwo\n  i1\ni2\nafter\n  next\n  tail\n",
		},
		{
			name:   "indented partial with inverted and provider sections",
			source: "  {{>body}}",
			partials: map[string][]byte{
				"body": []byte("{{#p}}{{v}}{{/p}}\n{{^missing}}\nok\n{{/missing}}\n{{^p}}no{{/p}}\n{{^one}}no{{/one}}\n"),
			},
			data: InterfaceMap{
				"p":   StringMap{"v": "hi"},
				"one": true,
			},
			want: "  hi\n  ok\n  \n  \n",
		},
		{
			name:   "indented partial with provider data",
			source: "\\\n {{>partial}}\n/\n",
			partials: map[string][]byte{
				"partial": []byte("|\n{{{content}}}\n|\n"),
			},
			data: StringMap{"content": "<\n->"},
			want: "\\\n |\n <\n->\n |\n/\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpl, err := ParseWithPartials([]byte(tt.source), tt.partials)
			if err != nil {
				t.Fatal(err)
			}

			var out bytes.Buffer
			if err = NewEncoder(&out).Encode(tmpl, tt.data); err != nil {
				t.Fatal(err)
			}

			if got := out.String(); got != tt.want {
				t.Errorf("rendered %q, want %q", got, tt.want)
			}
		})
	}

	t.Run("invalid syntax in partial", func(t *testing.T) {
		tmpl, err := ParseWithPartials([]byte("{{>bad}}"), map[string][]byte{"bad": []byte("{{@}}")})
		if !errors.Is(err, ErrInvalidSyntax) || tmpl != nil {
			t.Fatalf("ParseWithPartials = (%v, %v), want (nil, ErrInvalidSyntax)", tmpl, err)
		}
	})
}

func TestRecursivePartialDepthLimit(t *testing.T) {
	var tests = []struct {
		name     string
		source   string
		partials map[string][]byte
		data     interface{}
	}{
		{
			name:   "direct reflected",
			source: "{{>loop}}",
			partials: map[string][]byte{
				"loop": []byte("{{>loop}}"),
			},
		},
		{
			name:   "indirect reflected",
			source: "{{>first}}",
			partials: map[string][]byte{
				"first":  []byte("{{#x}}{{>second}}{{/x}}"),
				"second": []byte("{{>first}}"),
			},
			data: map[string]interface{}{"x": true},
		},
		{
			name:   "indented infinite recursion",
			source: "  {{>loop}}",
			partials: map[string][]byte{
				"loop": []byte("a\n  {{>loop}}"),
			},
		},
		{
			name:   "provider infinite recursion",
			source: "{{>loop}}",
			partials: map[string][]byte{
				"loop": []byte("{{>loop}}"),
			},
			data: StringMap{"k": "v"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpl, err := ParseWithPartials([]byte(tt.source), tt.partials)
			if err != nil {
				t.Fatal(err)
			}

			var out bytes.Buffer
			if err = NewEncoder(&out).Encode(tmpl, tt.data); !errors.Is(err, ErrInvalidSyntax) {
				t.Fatalf("Encode = %v, want wrapped ErrInvalidSyntax", err)
			}

			if out.Len() != 0 {
				t.Errorf("Encode wrote %d bytes on error, want 0", out.Len())
			}
		})
	}

	t.Run("disk recursive partial guarded and infinite", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "node"), []byte("{{Name}}{{#Next}}{{>node}}{{/Next}}"), 0o600); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(filepath.Join(dir, "loop"), []byte("{{>loop}}"), 0o600); err != nil {
			t.Fatal(err)
		}

		type node struct {
			Name string
			Next *node
		}

		guarded, err := Parse([]byte("{{>node}}"), dir)
		if err != nil {
			t.Fatal(err)
		}

		var out bytes.Buffer
		if err = NewEncoder(&out).Encode(guarded, node{Name: "1", Next: &node{Name: "2"}}); err != nil {
			t.Fatal(err)
		}

		if got := out.String(); got != "12" {
			t.Errorf("guarded disk recursion = %q, want 12", got)
		}

		infinite, err := Parse([]byte("{{>loop}}"), dir)
		if err != nil {
			t.Fatal(err)
		}

		out.Reset()
		if err = NewEncoder(&out).Encode(infinite, nil); !errors.Is(err, ErrInvalidSyntax) {
			t.Fatalf("infinite disk recursion = %v, want wrapped ErrInvalidSyntax", err)
		}
	})
}

func TestDynamicPartials(t *testing.T) {
	type customStr string
	strName := "card"
	var cycle interface{}
	cycle = &cycle

	t.Run("in-memory variants and lookups", func(t *testing.T) {
		partials := map[string][]byte{
			"card":    []byte("[{{value}}]"),
			"custom":  []byte("ok:{{Name}}"),
			"nested":  []byte("{{>card}}|{{>*next}}"),
			"tail":    []byte("end"),
			"delims":  []byte("{{value}}<%value%>"),
			"bad":     []byte("{{@}}"),
			"loop":    []byte("{{>*template}}"),
			"indloop": []byte("a\n  {{>*template}}"),
		}

		type reflectedData struct {
			Dynamic  string
			Next     *string `mustache:"next"`
			Custom   customStr
			Value    string `mustache:"value"`
			Template string
			Child    struct {
				Dynamic string
				Value   string `mustache:"value"`
			}
		}

		var tests = []struct {
			name    string
			src     string
			data    interface{}
			want    string
			wantErr error
		}{
			{
				name: "missing key",
				src:  "a{{>*missing}}b",
				data: InterfaceMap{},
				want: "ab",
			},
			{
				name: "nil value",
				src:  "a{{>*dynamic}}b",
				data: InterfaceMap{"dynamic": nil},
				want: "ab",
			},
			{
				name: "nil interface shadows parent",
				src:  "{{#child}}{{>*dynamic}}{{/child}}",
				data: InterfaceMap{
					"dynamic": "card",
					"value":   "ok",
					"child":   InterfaceMap{"dynamic": nil},
				},
				want: "",
			},
			{
				name: "nil reflected map value shadows parent",
				src:  "{{#child}}{{>*dynamic}}{{/child}}",
				data: map[string]interface{}{
					"dynamic": "card",
					"value":   "ok",
					"child":   map[string]interface{}{"dynamic": nil},
				},
				want: "",
			},
			{
				name: "non-string int bool slice bytes map struct",
				src:  "{{>*i}}|{{>*b}}|{{>*s}}|{{>*by}}|{{>*m}}|{{>*st}}|{{>*p}}",
				data: InterfaceMap{
					"i":  42,
					"b":  true,
					"s":  []string{"card"},
					"by": []byte("card"),
					"m":  map[string]string{"a": "b"},
					"st": struct{ X string }{X: "card"},
					"p":  StringMap{"a": "b"},
				},
				want: "||||||",
			},
			{
				name: "pointer and custom string",
				src:  "{{>*ptr}}|{{>*custom}}",
				data: InterfaceMap{
					"ptr":    &strName,
					"custom": customStr("tail"),
					"value":  "hi",
				},
				want: "[hi]|end",
			},
			{
				name: "dot key string and non-string",
				src:  "{{#.}}[{{>*.}}]{{/.}}",
				data: []interface{}{"tail", 123, "card"},
				want: "[end][][[]]",
			},
			{
				name: "dot key on provider",
				src:  "a{{>*.}}b",
				data: StringMap{"card": "ignored"},
				want: "ab",
			},
			{
				name: "string map and parent fallback",
				src:  "{{#child}}{{>*own}}|{{>*parent}}|{{>*a.b}}|{{>*own.sub}}{{/child}}",
				data: InterfaceMap{
					"parent": "tail",
					"a":      InterfaceMap{"b": "card"},
					"value":  "v",
					"child":  StringMap{"own": "card"},
				},
				want: "[v]|end|[v]|",
			},
			{
				name: "bytes map and parent fallback",
				src:  "{{#child}}{{>*own}}|{{>*parent}}|{{>*a.b}}|{{>*own.sub}}{{/child}}",
				data: InterfaceMap{
					"parent": "tail",
					"a":      InterfaceMap{"b": "card"},
					"value":  "v",
					"child":  BytesMap{"own": []byte("card")},
				},
				want: "|end|[v]|",
			},
			{
				name: "custom marshaler provider",
				src:  "{{>*Name}}|{{>*Missing}}",
				data: reflectionProvider{},
				want: "ok:custom|",
			},
			{
				name: "typed reflected maps",
				src:  "{{#child}}{{>*own}}|{{>*parent}}{{/child}}|{{#bchild}}{{>*bown}}|{{>*parent}}{{/bchild}}",
				data: map[string]interface{}{
					"parent": "tail",
					"value":  "v",
					"child":  map[string]string{"own": "card"},
					"bchild": map[string][]byte{"bown": []byte("card")},
				},
				want: "[v]|end||end",
			},
			{
				name: "reflected struct and nested partials",
				src:  "{{>*Dynamic}}|{{>*Child.Dynamic}}",
				data: reflectedData{
					Dynamic: "nested",
					Next:    &strName,
					Custom:  "tail",
					Value:   "go",
					Child: struct {
						Dynamic string
						Value   string `mustache:"value"`
					}{
						Dynamic: "card",
						Value:   "inner",
					},
				},
				want: "[go]|[go]|[go]",
			},
			{
				name: "custom delimiters do not leak into dynamic partial",
				src:  "{{=<% %>=}}<%>*name%>",
				data: StringMap{"name": "delims", "value": "ok"},
				want: "ok<%value%>",
			},
			{
				name:    "invalid syntax in dynamic partial",
				src:     "{{>*name}}",
				data:    StringMap{"name": "bad"},
				wantErr: ErrInvalidSyntax,
			},
			{
				name:    "infinite dynamic recursion",
				src:     "{{>*template}}",
				data:    StringMap{"template": "loop"},
				wantErr: ErrInvalidSyntax,
			},
			{
				name:    "indented infinite dynamic recursion",
				src:     "  {{>*template}}",
				data:    StringMap{"template": "indloop"},
				wantErr: ErrInvalidSyntax,
			},
			{
				name:    "pointer cycle in dynamic key",
				src:     "{{>*cycle}}",
				data:    InterfaceMap{"cycle": cycle},
				wantErr: ErrUnsupportedType,
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				tmpl, err := ParseWithPartials([]byte(tt.src), partials)
				if err != nil {
					t.Fatal(err)
				}

				var out bytes.Buffer
				err = NewEncoder(&out).Encode(tmpl, tt.data)
				if tt.wantErr != nil {
					if !errors.Is(err, tt.wantErr) {
						t.Fatalf("Encode = %v, want %v", err, tt.wantErr)
					}

					if out.Len() != 0 {
						t.Errorf("Encode wrote %d bytes on error, want 0", out.Len())
					}

					return
				}

				if err != nil {
					t.Fatal(err)
				}

				if got := out.String(); got != tt.want {
					t.Errorf("rendered %q, want %q", got, tt.want)
				}
			})
		}
	})

	t.Run("file-based confinement caching and errors", func(t *testing.T) {
		outer := t.TempDir()
		baseDir := filepath.Join(outer, "base")
		subDir := filepath.Join(baseDir, "sub")
		if err := os.MkdirAll(subDir, 0o700); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(filepath.Join(outer, "outside.mustache"), []byte("secret"), 0o600); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(filepath.Join(baseDir, "local.mustache"), []byte("local {{name}}"), 0o600); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(filepath.Join(subDir, "card.mustache"), []byte("card {{>local.mustache}}"), 0o600); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(filepath.Join(baseDir, "bad.mustache"), []byte("{{@}}"), 0o600); err != nil {
			t.Fatal(err)
		}

		if err := os.Symlink("../outside.mustache", filepath.Join(baseDir, "escape.mustache")); err != nil {
			t.Fatal(err)
		}

		tmpl, err := Parse([]byte("{{>*part}}"), baseDir)
		if err != nil {
			t.Fatal(err)
		}

		var out bytes.Buffer
		enc := NewEncoder(&out)
		if err = enc.Encode(tmpl, StringMap{"part": "sub/card.mustache", "name": "Go"}); err != nil {
			t.Fatal(err)
		}

		if got := out.String(); got != "card local Go" {
			t.Fatalf("first render = %q, want %q", got, "card local Go")
		}

		// Modifying the disk file after first render must use the cached parsed snapshot.
		if err = os.WriteFile(filepath.Join(subDir, "card.mustache"), []byte("changed"), 0o600); err != nil {
			t.Fatal(err)
		}

		out.Reset()
		if err = enc.Encode(tmpl, StringMap{"part": "sub/card.mustache", "name": "Mustache"}); err != nil {
			t.Fatal(err)
		}

		if got := out.String(); got != "card local Mustache" {
			t.Fatalf("cached render = %q, want %q", got, "card local Mustache")
		}

		var badNames = []string{
			"../outside.mustache",
			"escape.mustache",
			"missing.mustache",
			"bad.mustache",
		}

		for _, name := range badNames {
			out.Reset()
			if err = enc.Encode(tmpl, StringMap{"part": name}); !errors.Is(err, ErrInvalidSyntax) {
				t.Errorf("Encode(%q) = %v, want ErrInvalidSyntax", name, err)
			}
		}
	})

	t.Run("concurrent dynamic partial loading", func(t *testing.T) {
		partials := map[string][]byte{
			"a": []byte("A:{{v}}"),
			"b": []byte("B:{{v}}"),
		}
		tmpl, err := ParseWithPartials([]byte("{{>*p}}"), partials)
		if err != nil {
			t.Fatal(err)
		}

		const workers = 8
		errs := make(chan error, workers)
		for i := 0; i < workers; i++ {
			go func(id int) {
				var out bytes.Buffer
				enc := NewEncoder(&out)
				key := "a"
				want := "A:ok"
				if id%2 == 1 {
					key = "b"
					want = "B:ok"
				}

				for j := 0; j < 20; j++ {
					out.Reset()
					if renderErr := enc.Encode(tmpl, StringMap{"p": key, "v": "ok"}); renderErr != nil {
						errs <- renderErr
						return
					}

					if got := out.String(); got != want {
						errs <- errors.New("unexpected output: " + got)
						return
					}
				}

				errs <- nil
			}(i)
		}

		for i := 0; i < workers; i++ {
			if err = <-errs; err != nil {
				t.Fatal(err)
			}
		}
	})
}

func TestInheritanceEdgeCases(t *testing.T) {
	t.Run("in-memory inheritance and dynamic parents", func(t *testing.T) {
		partials := map[string][]byte{
			"base":          []byte("Hi,\n  {{$body}}default{{/body}}\n"),
			"empty-slot":    []byte("Hi,\n  {{$body}}{{/body}}\n"),
			"crlf-slot":     []byte("Hi,\r\n  {{$body}}{{/body}}\r\n"),
			"eof-slot":      []byte("Hi,\n  {{$body}}{{/body}}"),
			"sub/card":      []byte("[{{$val}}none{{/val}}]"),
			"delim":         []byte("{{value}}|{{$x}}d{{/x}}"),
			"self-parent":   []byte("{{<self-parent}}{{/self-parent}}"),
			"self-block":    []byte("{{$a}}x{{/a}}"),
			"parent-ind":    []byte("A\n  {{$inner}}\n    default\n  {{/inner}}\nB\n"),
			"nested-parent": []byte("{{<base}}{{$body}}from nested{{/body}}{{/base}}"),
		}

		var tests = []struct {
			name    string
			src     string
			data    interface{}
			want    string
			wantErr error
		}{
			{
				name: "empty block overrides default",
				src:  "{{<base}}{{$body}}{{/body}}{{/base}}",
				want: "Hi,\n  \n",
			},
			{
				name: "empty standalone block removes line",
				src:  "{{<empty-slot}}{{/empty-slot}}",
				want: "Hi,\n",
			},
			{
				name: "standalone block with CRLF line ending",
				src:  "{{<crlf-slot}}{{$body}}\none\r\ntwo{{/body}}\n{{/crlf-slot}}",
				want: "Hi,\r\n  one\r\n  two\r\n",
			},
			{
				name: "standalone block at EOF without newline",
				src:  "{{<eof-slot}}{{$body}}\none\ntwo{{/body}}\n{{/eof-slot}}",
				want: "Hi,\n  one\n  two",
			},
			{
				name: "subpath parent name",
				src:  "{{<sub/card}}{{$val}}ok{{/val}}{{/sub/card}}",
				want: "[ok]",
			},
			{
				name: "dynamic parent with override",
				src:  "{{<*p}}{{$val}}dyn{{/val}}{{/*p}}",
				data: StringMap{"p": "sub/card"},
				want: "[dyn]",
			},
			{
				name: "dynamic parent missing key",
				src:  "a{{<*missing}}{{$val}}x{{/val}}{{/*missing}}b",
				data: InterfaceMap{},
				want: "ab",
			},
			{
				name: "dynamic parent missing template",
				src:  "a{{<*p}}{{$val}}x{{/val}}{{/*p}}b",
				data: StringMap{"p": "unknown"},
				want: "ab",
			},
			{
				name: "dynamic parent dotted and standalone indented",
				src:  "start\n  {{<*cfg.name}}\n  {{$body}}\n  line1\n  line2\n  {{/body}}\n  {{/*cfg.name}}\nend",
				data: InterfaceMap{"cfg": InterfaceMap{"name": "empty-slot"}},
				want: "start\n  Hi,\n    line1\n    line2\nend",
			},
			{
				name: "indented parent wrapping standalone block",
				src:  "  {{<parent-ind}}{{$inner}}\n\tone\n\ttwo\n{{/inner}}{{/parent-ind}}\n",
				want: "  A\n      one\n      two\n  B\n",
			},
			{
				name: "custom delimiters do not leak into parent and reparse inside block",
				src:  "{{=<% %>=}}\n<%<delim%><%$x%>\n  <%={{ }}=%>\n  {{value}}\n{{/x}}{{/delim}}",
				data: StringMap{"value": "ok"},
				want: "ok|ok\n",
			},
			{
				name: "inline parent inside indented parent indents first line only",
				src:  "  {{<nested-parent}}{{/nested-parent}}\n",
				want: "  Hi,\n  from nested\n",
			},
			{
				name:    "infinite parent recursion",
				src:     "{{<self-parent}}{{/self-parent}}",
				wantErr: ErrInvalidSyntax,
			},
			{
				name:    "self-referencing block recursion",
				src:     "{{<self-block}}{{$a}}{{$a}}x{{/a}}{{/a}}{{/self-block}}",
				wantErr: ErrInvalidSyntax,
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				tmpl, err := ParseWithPartials([]byte(tt.src), partials)
				if err != nil {
					t.Fatal(err)
				}

				var out bytes.Buffer
				err = NewEncoder(&out).Encode(tmpl, tt.data)
				if tt.wantErr != nil {
					if !errors.Is(err, tt.wantErr) {
						t.Fatalf("Encode = %v, want %v", err, tt.wantErr)
					}

					return
				}

				if err != nil {
					t.Fatal(err)
				}

				if got := out.String(); got != tt.want {
					t.Errorf("rendered %q, want %q", got, tt.want)
				}
			})
		}
	})

	t.Run("file-based parent confinement", func(t *testing.T) {
		outer := t.TempDir()
		baseDir := filepath.Join(outer, "base")
		subDir := filepath.Join(baseDir, "sub")
		if err := os.MkdirAll(subDir, 0o700); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(filepath.Join(outer, "secret.mustache"), []byte("secret"), 0o600); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(filepath.Join(subDir, "layout.mustache"), []byte("Hello, {{$who}}world{{/who}}!"), 0o600); err != nil {
			t.Fatal(err)
		}

		tmpl, err := Parse([]byte("{{<sub/layout.mustache}}{{$who}}{{name}}{{/who}}{{/sub/layout.mustache}}"), baseDir)
		if err != nil {
			t.Fatal(err)
		}

		var out bytes.Buffer
		if err = NewEncoder(&out).Encode(tmpl, StringMap{"name": "Go"}); err != nil {
			t.Fatal(err)
		}

		if got, want := out.String(), "Hello, Go!"; got != want {
			t.Errorf("rendered %q, want %q", got, want)
		}

		if _, err = Parse([]byte("{{<../secret.mustache}}{{/../secret.mustache}}"), baseDir); !errors.Is(err, ErrInvalidSyntax) {
			t.Errorf("traversal parent Parse error = %v, want ErrInvalidSyntax", err)
		}
	})
}
