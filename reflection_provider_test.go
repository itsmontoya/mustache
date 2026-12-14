package mustache

import (
	"errors"
	"testing"
)

type reflectionProvider struct {
	Name string
	err  error
}

func (p reflectionProvider) MarshalMustache(r *Renderer) (err error) {
	if p.err != nil {
		return p.err
	}

	return r.ForEach(p.get)
}

func (p reflectionProvider) get(key string) (out interface{}) {
	if key == "Name" {
		return "custom"
	}

	return nil
}

func Test_reflectionProvider(t *testing.T) {
	p := reflectionProvider{Name: "field"}
	var tests = []struct {
		src  string
		data interface{}
		want string
	}{
		{src: "{{Name}}", data: p, want: "custom"},
		{src: "{{Name}}", data: &p, want: "custom"},
		{src: "{{#Person}}{{Name}}{{/Person}}", data: struct{ Person reflectionProvider }{p}, want: "custom"},
		{src: "{{#Person}}{{Name}}{{/Person}}", data: struct{ Person *reflectionProvider }{&p}, want: "custom"},
		{src: "{{#.}}{{Name}}{{/.}}", data: []reflectionProvider{p, p}, want: "customcustom"},
		{src: "{{#.}}{{Name}}{{/.}}", data: [1]*reflectionProvider{&p}, want: "custom"},
		{src: "{{#.}}{{Name}}{{/.}}", data: []interface{}{p}, want: "custom"},
	}

	for _, tt := range tests {
		t.Run(tt.src, func(t *testing.T) {
			if err := test([]byte(tt.src), tt.data, tt.want); err != nil {
				t.Fatal(err)
			}
		})
	}

	providerErr := errors.New("custom provider failed")
	if err := test([]byte("{{#.}}{{Name}}{{/.}}"), []reflectionProvider{{err: providerErr}}, ""); !errors.Is(err, providerErr) {
		t.Errorf("provider error = %v, want %v", err, providerErr)
	}
}
