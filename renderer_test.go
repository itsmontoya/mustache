package mustache

import (
	"errors"
	"testing"
)

func Test_Renderer_ForEach(t *testing.T) {
	providerErr := errors.New("provider failed")
	var tests = []struct {
		name string
		src  string
		data InterfaceMap
		want string
		err  error
	}{
		{name: "values", src: "{{text}}/{{{text}}}/{{missing}}", data: InterfaceMap{"text": "<&"}, want: "&#60;&#38;/<&/"},
		{name: "invalid value", src: "before{{value}}after", data: InterfaceMap{"value": struct{}{}}, want: "before", err: ErrUnsupportedType},
		{name: "true section", src: "{{#show}}{{name}}{{/show}}", data: InterfaceMap{"show": true, "name": "Panda"}, want: "Panda"},
		{name: "false section", src: "{{#show}}hidden{{/show}}", data: InterfaceMap{"show": false}},
		{name: "missing section", src: "{{#show}}hidden{{/show}}", data: InterfaceMap{}},
		{name: "invalid section", src: "{{#show}}hidden{{/show}}", data: InterfaceMap{"show": make(chan int)}, err: ErrUnsupportedType},
		{name: "slice section", src: "{{#items}}{{.}},{{/items}}", data: InterfaceMap{"items": []string{"a", "b"}}, want: "a,b,"},
		{name: "section provider error", src: "{{#item}}hidden{{/item}}", data: InterfaceMap{"item": failingAficionado{err: providerErr}}, err: providerErr},
		{name: "list provider error", src: "{{#items}}hidden{{/items}}", data: InterfaceMap{"items": []Aficionado{failingAficionado{err: providerErr}}}, err: providerErr},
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

func Test_Renderer_render(t *testing.T) {
	var tests = []struct {
		name string
		src  string
		as   []Aficionado
		want string
		err  error
	}{
		{name: "values without context", src: "a{{name}}b", want: "ab"},
		{name: "list", src: "{{#.}}{{name}}{{/.}}", as: []Aficionado{StringMap{"name": "a"}, StringMap{"name": "b"}}, want: "ab"},
		{name: "named list section", src: "{{#items}}hidden{{/items}}", as: []Aficionado{}, err: ErrUnsupportedType},
		{name: "inverted nil", src: "{{^.}}empty{{/.}}", want: "empty"},
		{name: "inverted empty", src: "{{^.}}empty{{/.}}", as: []Aficionado{}, want: "empty"},
		{name: "inverted full", src: "{{^.}}hidden{{/.}}", as: []Aficionado{StringMap{}}},
		{name: "named inverted list", src: "{{^items}}hidden{{/items}}", as: []Aficionado{}, err: ErrUnsupportedType},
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
