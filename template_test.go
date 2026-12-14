package mustache

import (
	"errors"
	"strings"
	"sync"
	"testing"
)

func Test_Template_Render(t *testing.T) {
	providerErr := errors.New("provider failed")
	var tests = []struct {
		name     string
		src      string
		data     interface{}
		want     string
		err      error
		callback bool
	}{
		{name: "nil", src: "literal{{missing}}", want: "literal", callback: true},
		{name: "string map", src: "{{name}}", data: map[string]string{"name": "Panda"}, want: "Panda", callback: true},
		{name: "byte map", src: "{{name}}", data: map[string][]byte{"name": []byte("Panda")}, want: "Panda", callback: true},
		{name: "interface map", src: "{{name}}", data: map[string]interface{}{"name": "Panda"}, want: "Panda", callback: true},
		{name: "custom value", src: "{{.}}/{{missing}}", data: Value{42}, want: "42/", callback: true},
		{name: "value error", src: "before{{.}}after", data: Value{struct{}{}}, want: "before", err: ErrUnsupportedType, callback: true},
		{name: "provider error", src: "literal", data: failingAficionado{err: providerErr}, err: providerErr, callback: true},
		{name: "unsupported root", src: "literal", data: make(chan int), err: ErrUnsupportedType},
		{name: "nil list element", src: "literal", data: []interface{}{nil}, want: "literal", callback: true},
		{name: "scalar list element", src: "{{#.}}{{.}}{{/.}}", data: []interface{}{42}, want: "42", callback: true},
		{name: "unsupported list element", src: "before{{#.}}{{.}}{{/.}}", data: []interface{}{make(chan int)}, want: "before", err: ErrUnsupportedType, callback: true},
		{name: "true root", src: "literal", data: true, want: "literal", callback: true},
		{name: "false root", src: "literal", data: false, want: "literal", callback: true},
		{name: "list root", src: "{{#.}}{{name}},{{/.}}", data: []interface{}{map[string]string{"name": "a"}, map[string]string{"name": "b"}}, want: "a,b,", callback: true},
		{name: "string slice", src: "{{#.}}{{.}},{{/.}}", data: []string{"a", "b"}, want: "a,b,", callback: true},
		{name: "bytes", src: "{{#.}}{{.}},{{/.}}", data: []byte{1, 2}, want: "1,2,", callback: true},
		{name: "int64 slice", src: "{{#.}}{{.}},{{/.}}", data: []int64{-1, 2}, want: "-1,2,", callback: true},
		{name: "int32 slice", src: "{{#.}}{{.}},{{/.}}", data: []int32{-1, 2}, want: "-1,2,", callback: true},
		{name: "int slice", src: "{{#.}}{{.}},{{/.}}", data: []int{-1, 2}, want: "-1,2,", callback: true},
		{name: "float64 slice", src: "{{#.}}{{.}},{{/.}}", data: []float64{-1.5, 2.5}, want: "-1.5,2.5,", callback: true},
		{name: "float32 slice", src: "{{#.}}{{.}},{{/.}}", data: []float32{-1.5, 2.5}, want: "-1.5,2.5,", callback: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpl, err := Parse([]byte(tt.src), "")
			if err != nil {
				t.Fatal(err)
			}

			var (
				got   string
				calls int
			)

			err = tmpl.Render(tt.data, func(b []byte) {
				got = string(b)
				calls++
			})
			if !errors.Is(err, tt.err) {
				t.Errorf("Render error = %v, want %v", err, tt.err)
			}

			var wantCalls int
			if tt.callback {
				wantCalls = 1
			}

			if got != tt.want || calls != wantCalls {
				t.Errorf("rendered (%q, %d callbacks), want (%q, %d callbacks)", got, calls, tt.want, wantCalls)
			}
		})
	}
}

func Test_Template_setBaseLen(t *testing.T) {
	var tests = []struct {
		name   string
		src    string
		base   int
		shared bool
	}{
		{name: "small default", src: "{{name}}", base: -1, shared: true},
		{name: "large default", src: strings.Repeat("x", 40) + "{{name}}", base: -1},
		{name: "zero", src: "{{name}}", shared: true},
		{name: "below threshold", src: "{{name}}", base: 24, shared: true},
		{name: "above threshold", src: "{{name}}", base: 25},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpl, err := Parse([]byte(tt.src), "")
			if err != nil {
				t.Fatal(err)
			}

			tmpl.setBaseLen(tt.base)
			if shared := tmpl.bp == bp; shared != tt.shared {
				t.Errorf("uses shared pool = %t, want %t", shared, tt.shared)
			}

			var got string
			if err = tmpl.Render(StringMap{"name": "Panda"}, func(b []byte) { got = string(b) }); err != nil {
				t.Fatal(err)
			}

			if want := strings.ReplaceAll(tt.src, "{{name}}", "Panda"); got != want {
				t.Errorf("rendered %q, want %q", got, want)
			}
		})
	}
}

func Test_Template_RenderConcurrent(t *testing.T) {
	tmpl, err := Parse([]byte("{{name}}:{{#items}}{{.}},{{/items}}"), "")
	if err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				var got string
				if renderErr := tmpl.Render(InterfaceMap{"name": "Panda", "items": []int{1, 2}}, func(b []byte) { got = string(b) }); renderErr != nil {
					t.Error(renderErr)
					return
				}

				if got != "Panda:1,2," {
					t.Errorf("rendered %q, want Panda:1,2,", got)
					return
				}
			}
		}()
	}

	wg.Wait()
}
