package mustache

import (
	"bytes"
	"errors"
	"testing"
)

func Test_Template_renderDataErrors(t *testing.T) {
	providerErr := errors.New("provider failed")
	var tests = []struct {
		name string
		src  string
		data interface{}
		err  error
	}{
		{name: "map value", src: "before{{value}}after", data: InterfaceMap{"value": struct{}{}}, err: ErrUnsupportedType},
		{name: "root list section", src: "before{{#items}}bad{{/items}}", data: []Marshaler{}, err: ErrUnsupportedType},
		{name: "nil root section", src: "before{{#items}}bad{{/items}}", err: ErrUnsupportedType},
		{name: "first list error", src: "before{{#.}}bad{{/.}}after", data: []Marshaler{failingMarshaler{err: providerErr}, StringMap{}}, err: providerErr},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpl, err := Parse([]byte(tt.src), "")
			if err != nil {
				t.Fatal(err)
			}

			var out bytes.Buffer
			if _, err = tmpl.renderData(tt.data, &out); !errors.Is(err, tt.err) {
				t.Errorf("renderData = %v, want %v", err, tt.err)
			}

			if got := out.String(); got != "before" {
				t.Errorf("partial output = %q, want before", got)
			}
		})
	}
}

func Test_mapMarshalMustacheErrors(t *testing.T) {
	var providers = []Marshaler{StringMap{}, BytesMap{}, InterfaceMap{}}
	for _, a := range providers {
		r := Renderer{forEachSet: true}
		if err := a.MarshalMustache(&r); !errors.Is(err, ErrForEachSet) {
			t.Errorf("%T.MarshalMustache = %v, want ErrForEachSet", a, err)
		}
	}
}
