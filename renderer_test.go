package mustache

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/itsmontoya/mustache/internal/data"
)

func newRenderer(t *Template, a Marshaler) (out *Renderer) {
	out = new(Renderer)
	out.t = &t.tree
	out.a = a
	out.cache = t.cache
	out.buf = t.bp.Get()
	return out
}

func Test_Renderer_ForEach(t *testing.T) {
	providerErr := errors.New("provider failed")
	var tests = []struct {
		name string
		src  string
		data InterfaceMap
		want string
		err  error
	}{
		{name: "values", src: "{{text}}/{{{text}}}/{{missing}}", data: InterfaceMap{"text": "<&"}, want: "&lt;&amp;/<&/"},
		{name: "invalid value", src: "before{{value}}after", data: InterfaceMap{"value": struct{}{}}, want: "before", err: ErrUnsupportedType},
		{name: "true section", src: "{{#show}}{{name}}{{/show}}", data: InterfaceMap{"show": true, "name": "Panda"}, want: "Panda"},
		{name: "false section", src: "{{#show}}hidden{{/show}}", data: InterfaceMap{"show": false}},
		{name: "missing section", src: "{{#show}}hidden{{/show}}", data: InterfaceMap{}},
		{name: "invalid section", src: "{{#show}}hidden{{/show}}", data: InterfaceMap{"show": make(chan int)}, err: ErrUnsupportedType},
		{name: "slice section", src: "{{#items}}{{.}},{{/items}}", data: InterfaceMap{"items": []string{"a", "b"}}, want: "a,b,"},
		{name: "section provider error", src: "{{#item}}hidden{{/item}}", data: InterfaceMap{"item": failingMarshaler{err: providerErr}}, err: providerErr},
		{name: "list provider error", src: "{{#items}}hidden{{/items}}", data: InterfaceMap{"items": []Marshaler{failingMarshaler{err: providerErr}}}, err: providerErr},
		{name: "dot section", src: "{{#.}}present{{/.}}", data: InterfaceMap{}, want: "present"},
		{name: "false inverted", src: "{{^show}}{{name}}{{/show}}", data: InterfaceMap{"show": false, "name": "Panda"}, want: "Panda"},
		{name: "true inverted", src: "{{^show}}hidden{{/show}}", data: InterfaceMap{"show": true}},
		{name: "missing inverted", src: "{{^show}}missing{{/show}}", data: InterfaceMap{}, want: "missing"},
		{name: "invalid inverted", src: "{{^show}}hidden{{/show}}", data: InterfaceMap{"show": make(chan int)}, err: ErrUnsupportedType},
		{name: "dot inverted", src: "{{^.}}hidden{{/.}}", data: InterfaceMap{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpl, err := Parse([]byte(tt.src), "")
			if err != nil {
				t.Fatal(err)
			}

			r := newRenderer(tmpl, tt.data)
			defer tmpl.bp.Put(r.buf)
			if err = r.ForEach(tt.data.Get); !errors.Is(err, tt.err) {
				t.Errorf("ForEach error = %v, want %v", err, tt.err)
			}

			if got := r.buf.String(); got != tt.want {
				t.Errorf("rendered %q, want %q", got, tt.want)
			}

			if err = r.ForEach(tt.data.Get); !errors.Is(err, ErrForEachSet) {
				t.Errorf("second ForEach = %v, want ErrForEachSet", err)
			}
		})
	}
}

func Test_Renderer_ForEachReentrant(t *testing.T) {
	tmpl, err := Parse([]byte("{{name}}"), "")
	if err != nil {
		t.Fatal(err)
	}

	r := newRenderer(tmpl, StringMap{})
	defer tmpl.bp.Put(r.buf)
	if err = r.ForEach(func(key string) (v interface{}) {
		if nestedErr := r.ForEach(nil); nestedErr != ErrForEachSet {
			t.Errorf("nested ForEach = %v, want ErrForEachSet", nestedErr)
		}

		return "Gopher"
	}); err != nil {
		t.Fatal(err)
	}

	if got := r.buf.String(); got != "Gopher" {
		t.Errorf("rendered %q, want Gopher", got)
	}
}

func Test_Renderer_mapAdapters(t *testing.T) {
	var tests = []struct {
		name string
		data interface{}
		want string
	}{
		{name: "strings", data: StringMap{"value": "<&"}, want: "&lt;&amp;/<&//[60][38]/empty"},
		{name: "bytes", data: BytesMap{"value": []byte("<&")}, want: "&lt;&amp;/<&//[60][38]/empty"},
		{name: "nil strings", data: StringMap(nil), want: "////empty"},
		{name: "nil bytes", data: BytesMap(nil), want: "////empty"},
	}

	src := "{{value}}/{{{value}}}/{{missing}}/{{#value}}[{{.}}]{{/value}}/{{^missing}}empty{{/missing}}"
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := test([]byte(src), tt.data, tt.want); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func Test_Renderer_render(t *testing.T) {
	var tests = []struct {
		name string
		src  string
		as   []Marshaler
		want string
		err  error
	}{
		{name: "values without context", src: "a{{name}}b", want: "ab"},
		{name: "list", src: "{{#.}}{{name}}{{/.}}", as: []Marshaler{StringMap{"name": "a"}, StringMap{"name": "b"}}, want: "ab"},
		{name: "named list section", src: "{{#items}}hidden{{/items}}", as: []Marshaler{}, err: ErrUnsupportedType},
		{name: "inverted nil", src: "{{^.}}empty{{/.}}", want: "empty"},
		{name: "inverted empty", src: "{{^.}}empty{{/.}}", as: []Marshaler{}, want: "empty"},
		{name: "inverted full", src: "{{^.}}hidden{{/.}}", as: []Marshaler{StringMap{}}},
		{name: "named inverted list", src: "{{^items}}hidden{{/items}}", as: []Marshaler{}, err: ErrUnsupportedType},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpl, err := Parse([]byte(tt.src), "")
			if err != nil {
				t.Fatal(err)
			}

			r := newRenderer(tmpl, nil)
			defer tmpl.bp.Put(r.buf)
			r.value = tmpl.cache.MakeValue(tt.as)
			if err = r.render(nil); !errors.Is(err, tt.err) {
				t.Errorf("render error = %v, want %v", err, tt.err)
			}

			if got := r.buf.String(); got != tt.want {
				t.Errorf("rendered %q, want %q", got, tt.want)
			}
		})
	}
}

func Test_Renderer_renderValueProviderMismatch(t *testing.T) {
	tmpl, err := Parse([]byte("{{.}}"), "")
	if err != nil {
		t.Fatal(err)
	}
	r := newRenderer(tmpl, nil)
	defer tmpl.bp.Put(r.buf)
	c := data.NewCache(reflect.TypeFor[fmt.Stringer]())
	if err = r.renderValue(c.MakeValue(time.Second)); err != ErrUnsupportedType {
		t.Fatalf("renderValue = %v, want unsupported provider", err)
	}
}

func Test_Renderer_contextLookup(t *testing.T) {
	var cycle interface{}
	cycle = &cycle

	type nested struct {
		B string
		F bool
	}

	var tests = []struct {
		name string
		src  string
		data interface{}
		want string
	}{
		{
			name: "bytes map parent fallback",
			src:  "{{#child}}{{parent}}|{{own}}{{/child}}",
			data: InterfaceMap{"parent": "ok", "child": BytesMap{"own": []byte("b")}},
			want: "ok|b",
		},
		{
			name: "bytes map dotted fallback and shadow",
			src:  "{{#child}}{{a.b}}|{{c.d}}{{/child}}",
			data: InterfaceMap{
				"a":     InterfaceMap{"b": "shadowed"},
				"c":     InterfaceMap{"d": "parent"},
				"child": BytesMap{"a": []byte("x")},
			},
			want: "|parent",
		},
		{
			name: "string map dotted fallback",
			src:  "{{#child}}{{a.b}}{{/child}}",
			data: InterfaceMap{
				"a":     InterfaceMap{"b": "parent"},
				"child": StringMap{},
			},
			want: "parent",
		},
		{
			name: "typed map parent fallback",
			src:  "{{#Child}}{{Parent}}|{{own}}{{/Child}}",
			data: struct {
				Parent string
				Child  map[string]int
			}{
				Parent: "ok",
				Child:  map[string]int{"own": 7},
			},
			want: "ok|7",
		},
		{
			name: "provider dotted hit and miss",
			src:  "{{a.B}}|{{missing.B}}",
			data: InterfaceMap{"a": nested{B: "hit"}},
			want: "hit|",
		},
		{
			name: "provider dotted parent fallback",
			src:  "{{#child}}{{a.B}}{{/child}}",
			data: InterfaceMap{"a": nested{B: "parent"}, "child": InterfaceMap{}},
			want: "parent",
		},
		{
			name: "provider dotted section hit and miss",
			src:  "{{#a.F}}yes{{/a.F}}|{{#missing.F}}no{{/missing.F}}|{{^missing.F}}empty{{/missing.F}}",
			data: InterfaceMap{"a": nested{F: true}},
			want: "yes||empty",
		},
		{
			name: "provider dotted section parent fallback",
			src:  "{{#child}}{{#a.F}}parent{{/a.F}}{{/child}}",
			data: InterfaceMap{"a": nested{F: true}, "child": InterfaceMap{}},
			want: "parent",
		},
		{
			name: "reflected dotted section miss",
			src:  "{{#missing.key}}hidden{{/missing.key}}",
			data: struct{}{},
		},
		{
			name: "dotted parent miss",
			src:  "{{#child}}{{missing.key}}{{/child}}",
			data: InterfaceMap{"child": StringMap{}},
		},
		{
			name: "marshaler key variants in dotted path",
			src:  "{{im.hit}}|{{im.miss}}|{{sm.hit}}|{{sm.miss}}|{{bm.hit}}|{{bm.miss}}|{{val.miss}}|{{prov.Name}}|{{prov.miss}}|{{fail.Name}}",
			data: InterfaceMap{
				"im":   InterfaceMap{"hit": "i"},
				"sm":   StringMap{"hit": "s"},
				"bm":   BytesMap{"hit": []byte("b")},
				"val":  Value{123},
				"prov": reflectionProvider{},
				"fail": failingMarshaler{err: errors.New("probe failed")},
			},
			want: "i||s||b|||custom||",
		},
		{
			name: "resolvePath cycle and nil marshaler",
			src:  "{{Cycle.Name}}|{{S.Provider.Name}}",
			data: InterfaceMap{
				"Cycle": cycle,
				"S":     struct{ Provider Marshaler }{},
			},
			want: "|",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := test([]byte(tt.src), tt.data, tt.want); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func Test_Renderer_invertedSectionBodyError(t *testing.T) {
	err := test([]byte("{{^show}}{{bad}}{{/show}}"), InterfaceMap{"show": false, "bad": struct{}{}}, "")
	if !errors.Is(err, ErrUnsupportedType) {
		t.Errorf("inverted section error = %v, want ErrUnsupportedType", err)
	}
}

func Test_Renderer_dynamicAndInheritanceEdges(t *testing.T) {
	type customMap map[string]string

	t.Run("reflected dynamic name map variants", func(t *testing.T) {
		partials := map[string][]byte{"card": []byte("[ok]")}
		var tests = []struct {
			name string
			src  string
			data interface{}
			want string
		}{
			{
				name: "string map miss at root",
				src:  "a{{>*missing}}b",
				data: map[string]string{"other": "card"},
				want: "ab",
			},
			{
				name: "custom map hit",
				src:  "{{>*p}}",
				data: customMap{"p": "card"},
				want: "[ok]",
			},
			{
				name: "custom map miss with parent fallback",
				src:  "{{#child}}{{>*p}}{{/child}}",
				data: InterfaceMap{"p": "card", "child": customMap{"other": "x"}},
				want: "[ok]",
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				tmpl, err := ParseWithPartials([]byte(tt.src), partials)
				if err != nil {
					t.Fatal(err)
				}

				r := newRenderer(tmpl, nil)
				defer tmpl.bp.Put(r.buf)
				if err = tmpl.renderData(tt.data, r.buf); err != nil {
					t.Fatal(err)
				}

				if got := r.buf.String(); got != tt.want {
					t.Errorf("got %q, want %q", got, tt.want)
				}
			})
		}
	})

	t.Run("indented non-standalone child cases", func(t *testing.T) {
		partials := map[string][]byte{
			"outerErr":     []byte("x{{>innerErr}}"),
			"innerErr":     []byte("{{bad}}"),
			"outerClose":   []byte("x{{$b}}hello\n{{/b}}\n"),
			"outerInlineC": []byte("  {{$b}}\n  hello{{/b}}after\n"),
		}

		var tests = []struct {
			name    string
			src     string
			data    interface{}
			want    string
			wantErr error
		}{
			{
				name:    "inline child error inside indented partial",
				src:     "  {{>outerErr}}\n",
				data:    InterfaceMap{"bad": struct{}{}},
				wantErr: ErrUnsupportedType,
			},
			{
				name: "inline block with standalone close inside indented partial",
				src:  "  {{>outerClose}}\n",
				want: "  xhello\n",
			},
			{
				name: "standalone block with inline close inside indented partial",
				src:  "  {{>outerInlineC}}\n",
				want: "    helloafter\n",
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				tmpl, err := ParseWithPartials([]byte(tt.src), partials)
				if err != nil {
					t.Fatal(err)
				}

				r := newRenderer(tmpl, nil)
				defer tmpl.bp.Put(r.buf)
				err = tmpl.renderData(tt.data, r.buf)
				if tt.wantErr != nil {
					if !errors.Is(err, tt.wantErr) {
						t.Fatalf("renderData = %v, want %v", err, tt.wantErr)
					}

					return
				}

				if err != nil {
					t.Fatal(err)
				}

				if got := r.buf.String(); got != tt.want {
					t.Errorf("got %q, want %q", got, tt.want)
				}
			})
		}
	})

	t.Run("nil child and nil template guards", func(t *testing.T) {
		tmpl, err := Parse([]byte("{{name}}"), "")
		if err != nil {
			t.Fatal(err)
		}

		r := newRenderer(tmpl, StringMap{"name": "ok"})
		defer tmpl.bp.Put(r.buf)
		if err = r.renderChildTemplate(nil, nil, nil, renderState{}); err != nil {
			t.Fatalf("renderChildTemplate(nil) = %v, want nil", err)
		}

		var nilTmpl *Template
		if out, ok, loadErr := nilTmpl.loadDynamicPartial("x"); out != nil || ok || loadErr != nil {
			t.Fatalf("nil.loadDynamicPartial = (%v, %t, %v), want (nil, false, nil)", out, ok, loadErr)
		}
	})
}
