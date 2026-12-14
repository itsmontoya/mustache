package mustache

import (
	"errors"
	"testing"
)

func Test_Template_RenderErrors(t *testing.T) {
	providerErr := errors.New("provider failed")
	var tests = []struct {
		name string
		src  string
		data interface{}
		err  error
	}{
		{name: "map value", src: "before{{value}}after", data: InterfaceMap{"value": struct{}{}}, err: ErrUnsupportedType},
		{name: "root list section", src: "before{{#items}}bad{{/items}}", data: []Aficionado{}, err: ErrUnsupportedType},
		{name: "nil root section", src: "before{{#items}}bad{{/items}}", err: ErrUnsupportedType},
		{name: "first list error", src: "before{{#.}}bad{{/.}}after", data: []Aficionado{failingAficionado{err: providerErr}, StringMap{}}, err: providerErr},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpl, err := Parse([]byte(tt.src), "")
			if err != nil {
				t.Fatal(err)
			}

			var got string
			if err = tmpl.Render(tt.data, func(b []byte) { got = string(b) }); !errors.Is(err, tt.err) {
				t.Errorf("Render = %v, want %v", err, tt.err)
			}

			if got != "before" {
				t.Errorf("partial output = %q, want before", got)
			}
		})
	}
}

func Test_mapMarshalMustacheErrors(t *testing.T) {
	var providers = []Aficionado{StringMap{}, BytesMap{}, InterfaceMap{}}
	for _, a := range providers {
		r := Renderer{get: func(string) interface{} { return nil }}
		if err := a.MarshalMustache(&r); !errors.Is(err, ErrForEachSet) {
			t.Errorf("%T.MarshalMustache = %v, want ErrForEachSet", a, err)
		}
	}
}
