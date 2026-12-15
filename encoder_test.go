package mustache

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"unsafe"
)

func Test_Encoder_EncodeData(t *testing.T) {
	providerErr := errors.New("provider failed")
	var tests = []struct {
		name string
		src  string
		data interface{}
		want string
		err  error
	}{
		{name: "nil", src: "literal{{missing}}", want: "literal"},
		{name: "string map", src: "{{name}}", data: map[string]string{"name": "Panda"}, want: "Panda"},
		{name: "byte map", src: "{{name}}", data: map[string][]byte{"name": []byte("Panda")}, want: "Panda"},
		{name: "interface map", src: "{{name}}", data: map[string]interface{}{"name": "Panda"}, want: "Panda"},
		{name: "custom value", src: "{{.}}/{{missing}}", data: Value{42}, want: "42/"},
		{name: "value error", src: "before{{.}}after", data: Value{struct{}{}}, err: ErrUnsupportedType},
		{name: "provider error", src: "literal", data: failingMarshaler{err: providerErr}, err: providerErr},
		{name: "unsupported root", src: "literal", data: make(chan int), err: ErrUnsupportedType},
		{name: "nil list element", src: "literal", data: []interface{}{nil}, want: "literal"},
		{name: "scalar list element", src: "{{#.}}{{.}}{{/.}}", data: []interface{}{42}, want: "42"},
		{name: "unsupported list element", src: "before{{#.}}{{.}}{{/.}}", data: []interface{}{make(chan int)}, err: ErrUnsupportedType},
		{name: "true root", src: "literal", data: true, want: "literal"},
		{name: "false root", src: "literal", data: false, want: "literal"},
		{name: "list root", src: "{{#.}}{{name}},{{/.}}", data: []interface{}{map[string]string{"name": "a"}, map[string]string{"name": "b"}}, want: "a,b,"},
		{name: "string slice", src: "{{#.}}{{.}},{{/.}}", data: []string{"a", "b"}, want: "a,b,"},
		{name: "bytes", src: "{{#.}}{{.}},{{/.}}", data: []byte{1, 2}, want: "1,2,"},
		{name: "int64 slice", src: "{{#.}}{{.}},{{/.}}", data: []int64{-1, 2}, want: "-1,2,"},
		{name: "int32 slice", src: "{{#.}}{{.}},{{/.}}", data: []int32{-1, 2}, want: "-1,2,"},
		{name: "int slice", src: "{{#.}}{{.}},{{/.}}", data: []int{-1, 2}, want: "-1,2,"},
		{name: "float64 slice", src: "{{#.}}{{.}},{{/.}}", data: []float64{-1.5, 2.5}, want: "-1.5,2.5,"},
		{name: "float32 slice", src: "{{#.}}{{.}},{{/.}}", data: []float32{-1.5, 2.5}, want: "-1.5,2.5,"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpl, err := Parse([]byte(tt.src), "")
			if err != nil {
				t.Fatal(err)
			}

			w := outputWriter{limit: -1, data: []byte("existing output:")}
			if err = NewEncoder(&w).Encode(tmpl, tt.data); !errors.Is(err, tt.err) {
				t.Errorf("Encode error = %v, want %v", err, tt.err)
			}

			var wantCalls int
			if tt.err == nil {
				wantCalls = 1
			}

			if got, want := string(w.data), "existing output:"+tt.want; got != want || w.calls != wantCalls {
				t.Errorf("encoded (%q, %d writes), want (%q, %d writes)", got, w.calls, want, wantCalls)
			}
		})
	}
}

func Test_Encoder_EncodeReflected(t *testing.T) {
	type text string
	type number int16
	type words []text
	type key string
	type Person struct {
		Name string
		Next *Person
	}
	person := Person{Name: "Go", Next: &Person{Name: "Mustache"}}
	pointer := &person
	var boxed interface{} = &pointer
	var tests = []struct {
		name string
		src  string
		data interface{}
		want string
	}{
		{name: "struct", src: "{{Name}}/{{missing}}", data: person, want: "Go/"},
		{name: "pointers and interfaces", src: "{{Name}}/{{Next.Name}}", data: &boxed, want: "Go/Mustache"},
		{name: "recursive type", src: "{{Next.Next.Name}}", data: person},
		{name: "tags", src: "{{name}}/{{Name}}/{{Secret}}/{{private}}", data: struct {
			Name    string `mustache:"name"`
			Secret  string `mustache:"-"`
			private string
		}{"Go", "hidden", "hidden"}, want: "Go///"},
		{name: "nil embedded", src: "a{{Name}}b", data: struct{ *Person }{}, want: "ab"},
		{name: "named string", src: "{{.}}", data: text("<&"), want: "&lt;&amp;"},
		{name: "unescaped dot", src: "{{{.}}}", data: "<b>Go</b>", want: "<b>Go</b>"},
		{name: "unescaped dot in slice", src: "{{#items}}{{{.}}}{{/items}}", data: map[string][]string{"items": {"<b>Go</b>", "<i>!</i>"}}, want: "<b>Go</b><i>!</i>"},
		{name: "named integer", src: "{{.}}", data: number(-42), want: "-42"},
		{name: "uintptr", src: "{{.}}", data: uintptr(42), want: "42"},
		{name: "complex", src: "{{.}}", data: complex(1, -2), want: "(1-2i)"},
		{name: "boolean", src: "{{.}}", data: false, want: "false"},
		{name: "scalar section", src: "{{#value}}[{{.}}]{{/value}}", data: map[string]int{"value": 0}, want: "[0]"},
		{name: "empty string section", src: "{{#value}}hidden{{/value}}{{^value}}empty{{/value}}", data: map[string]string{"value": ""}, want: "empty"},
		{name: "typed list", src: "{{#.}}[{{Name}}]{{/.}}", data: []Person{person, {Name: "Two"}}, want: "[Go][Two]"},
		{name: "array", src: "{{#.}}[{{.}}]{{/.}}", data: [2]uint16{1, 65535}, want: "[1][65535]"},
		{name: "named list", src: "{{#.}}[{{.}}]{{/.}}", data: words{"Go", "Mustache"}, want: "[Go][Mustache]"},
		{name: "mixed list", src: "{{#.}}[{{.}}]{{/.}}", data: []interface{}{42, "Go", true}, want: "[42][Go][true]"},
		{name: "nested list", src: "{{#.}}{{#.}}{{.}}{{/.}}{{/.}}", data: [][]uint16{{1, 2}, {3}}, want: "123"},
		{name: "named map keys", src: "{{name}}", data: map[key]text{"name": "Go"}, want: "Go"},
		{name: "numeric map keys", src: "{{42}}", data: map[uint16]string{42: "Go"}, want: "Go"},
		{name: "Go field names", src: "{{Name_2}}", data: struct{ Name_2 string }{"Go"}, want: "Go"},
		{name: "Go section names", src: "{{#item_2}}{{.}}{{/item_2}}", data: map[string][]uint16{"item_2": {42}}, want: "42"},
		{name: "dotted section names", src: "{{#person.Items}}{{.}}{{/person.Items}}", data: map[string]interface{}{"person": struct{ Items []int }{[]int{42}}}, want: "42"},
		{name: "interface map keys", src: "{{name}}", data: map[interface{}]text{"name": "Go"}, want: "Go"},
		{name: "dotted key never single", src: "{{person.Name}}", data: map[string]interface{}{"person.Name": "exact"}, want: ""},
		{name: "dotted key no masking", src: "{{person.Name}}", data: map[string]interface{}{"person.Name": "exact", "person": person}, want: "Go"},
		{name: "nested map", src: "{{person.Name}}", data: map[string]Person{"person": person}, want: "Go"},
		{name: "pointer scalar", src: "{{value}}", data: map[string]*Person{"value": nil}},
		{name: "nil pointer", src: "a{{.}}{{^.}}empty{{/.}}b", data: (*Person)(nil), want: "aemptyb"},
		{name: "inverted parent", src: "{{^missing}}{{Name}}{{/missing}}", data: person, want: "Go"},
		{name: "empty array", src: "{{^.}}empty{{/.}}", data: [0]int{}, want: "empty"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := test([]byte(tt.src), tt.data, tt.want); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func Test_Encoder_EncodeReflectionErrors(t *testing.T) {
	var cycle interface{}
	cycle = &cycle
	n := 42
	var values = []interface{}{make(chan int), func() {}, unsafe.Pointer(&n), cycle}
	for _, value := range values {
		t.Run(fmt.Sprintf("%T", value), func(t *testing.T) {
			for _, root := range []bool{true, false} {
				var (
					src              = "before{{value}}after"
					data interface{} = InterfaceMap{"value": value}
				)

				if root {
					src = "before"
					data = value
				}

				tmpl, err := Parse([]byte(src), "")
				if err != nil {
					t.Fatal(err)
				}

				var out bytes.Buffer
				if err = NewEncoder(&out).Encode(tmpl, data); !errors.Is(err, ErrUnsupportedType) {
					t.Errorf("Encode = %v, want ErrUnsupportedType", err)
				}

				if out.Len() != 0 {
					t.Errorf("error wrote %q", out.String())
				}
			}
		})
	}
}

func Test_Encoder_EncodeMixedContexts(t *testing.T) {
	items := []interface{}{
		StringMap{"Name": "adapter"},
		struct{ Name string }{"field"},
		reflectionProvider{Name: "ignored"},
		&struct{ Name string }{"pointer"},
		map[string]interface{}{"Name": "map"},
		nil,
	}
	if err := test([]byte("{{#.}}[{{Name}}]{{/.}}"), items, "[adapter][field][custom][pointer][map][]"); err != nil {
		t.Fatal(err)
	}
}

func Test_Encoder_EncodeParentContext(t *testing.T) {
	type childStruct struct {
		Child string
	}
	type deepNode struct {
		Val  string
		Next *deepNode
	}

	var root deepNode
	cur := &root
	for i := 0; i < 12; i++ {
		cur.Val = strconv.Itoa(i)
		cur.Next = &deepNode{}
		cur = cur.Next
	}
	cur.Val = "leaf"

	var deepSrc strings.Builder
	for i := 0; i < 12; i++ {
		deepSrc.WriteString("{{#Next}}")
	}
	deepSrc.WriteString("{{Val}}")
	for i := 0; i < 12; i++ {
		deepSrc.WriteString("{{/Next}}")
	}

	var tests = []struct {
		name string
		src  string
		data interface{}
		want string
	}{
		{
			name: "map nil masks parent",
			src:  "{{#child}}[{{a}}][{{b}}]{{/child}}",
			data: map[string]interface{}{"a": "parent", "b": "parent", "child": map[string]interface{}{"a": nil}},
			want: "[][parent]",
		},
		{
			name: "string map empty masks parent",
			src:  "{{#child}}[{{a}}][{{b}}]{{/child}}",
			data: map[string]interface{}{"a": "parent", "b": "parent", "child": map[string]string{"a": ""}},
			want: "[][parent]",
		},
		{
			name: "bytes map empty masks parent",
			src:  "{{#child}}[{{a}}][{{b}}]{{/child}}",
			data: map[string]interface{}{"a": "parent", "b": "parent", "child": map[string][]byte{"a": nil}},
			want: "[][parent]",
		},
		{
			name: "provider child inside struct",
			src:  "{{#Child}}[{{Parent}}][{{Local}}][{{.}}]{{/Child}}",
			data: struct {
				Parent string
				Child  StringMap
			}{Parent: "root", Child: StringMap{"Local": "yes"}},
			want: "[root][yes][]",
		},
		{
			name: "provider child dotted does not walk up when first found",
			src:  "{{#Child}}[{{a.b}}][{{Parent}}]{{/Child}}",
			data: map[string]interface{}{
				"Parent": "root",
				"a":      map[string]string{"b": "wrong"},
				"Child":  StringMap{"a": "scalar"},
			},
			want: "[][root]",
		},
		{
			name: "interface map nil masks parent",
			src:  "{{#Child}}[{{a}}][{{b}}]{{/Child}}",
			data: InterfaceMap{"a": "parent", "b": "parent", "Child": InterfaceMap{"a": nil}},
			want: "[][parent]",
		},
		{
			name: "interface map nested dotted path",
			src:  "{{#sec}}{{p.Name}}{{/sec}}",
			data: map[string]interface{}{
				"sec": struct{}{},
				"p":   InterfaceMap{"Name": "Go"},
			},
			want: "Go",
		},
		{
			name: "custom provider parent",
			src:  "{{#sec}}[{{Name}}][{{Child}}]{{/sec}}",
			data: map[string]interface{}{
				"Name": "mapName",
				"sec":  childStruct{Child: "leaf"},
			},
			want: "[mapName][leaf]",
		},

		{
			name: "list bool section accesses ancestor",
			src:  "{{#items}}{{#show}}[{{root}}]{{/show}}{{^missing}}!{{/missing}}{{/items}}",
			data: map[string]interface{}{
				"root":  "ok",
				"items": []map[string]interface{}{{"show": true}},
			},
			want: "[ok]!",
		},
		{
			name: "list value provider dot stays local",
			src:  "{{#items}}[{{.}}][{{root}}]{{/items}}",
			data: map[string]interface{}{
				"root":  "ok",
				"items": []Marshaler{Value{42}},
			},
			want: "[42][ok]",
		},
		{
			name: "deep nesting beyond inline stack",
			src:  deepSrc.String(),
			data: &root,
			want: "leaf",
		},
		{
			name: "deep nesting fallback to root",
			src:  strings.Repeat("{{#Next}}", 12) + "{{RootOnly}}:{{Val}}" + strings.Repeat("{{/Next}}", 12),
			data: struct {
				RootOnly string
				Next     *deepNode
			}{RootOnly: "top", Next: root.Next},
			want: "top:leaf",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := test([]byte(tt.src), tt.data, tt.want); err != nil {
				t.Fatal(err)
			}
		})
	}

	// Custom Marshaler as parent of a reflected section and a list section.
	customParent := parentMarshaler{
		values: map[string]interface{}{
			"Name":  "custom-parent",
			"Child": childStruct{Child: "leaf"},
			"Items": []childStruct{{Child: "one"}, {Child: "two"}},
		},
	}
	if err := test([]byte("{{#Child}}[{{Name}}][{{Child}}]{{/Child}}"), customParent, "[custom-parent][leaf]"); err != nil {
		t.Fatal(err)
	}

	if err := test([]byte("{{#Items}}[{{Name}}:{{Child}}]{{/Items}}"), customParent, "[custom-parent:one][custom-parent:two]"); err != nil {
		t.Fatal(err)
	}
}

type parentMarshaler struct {
	values map[string]interface{}
}

func (p parentMarshaler) MarshalMustache(r *Renderer) (err error) {
	return r.ForEach(p.get)
}

func (p parentMarshaler) get(key string) (out interface{}) {
	return p.values[key]
}

func Test_Encoder_EncodeCyclicSections(t *testing.T) {
	var cycle interface{}
	cycle = &cycle
	for _, src := range []string{"before{{#value}}body{{/value}}", "before{{^value}}body{{/value}}", "before{{#.}}{{.}}{{/.}}"} {
		tmpl, err := Parse([]byte(src), "")
		if err != nil {
			t.Fatal(err)
		}

		var value interface{} = InterfaceMap{"value": cycle}
		if src == "before{{#.}}{{.}}{{/.}}" {
			value = []interface{}{cycle}
		}

		var out bytes.Buffer
		if err = NewEncoder(&out).Encode(tmpl, value); !errors.Is(err, ErrUnsupportedType) {
			t.Errorf("Encode = %v, want ErrUnsupportedType", err)
		}

		if out.Len() != 0 {
			t.Errorf("error wrote %q", out.String())
		}
	}
}

func Test_Encoder_EncodeReflectedReuse(t *testing.T) {
	tmpl, err := Parse([]byte("{{Name}}"), "")
	if err != nil {
		t.Fatal(err)
	}

	value := struct{ Name string }{}
	var out bytes.Buffer
	enc := NewEncoder(&out)
	for _, name := range []string{"Go", "Mustache", "Again"} {
		value.Name = name
		out.Reset()
		if err = enc.Encode(tmpl, &value); err != nil {
			t.Fatal(err)
		}

		if out.String() != name {
			t.Errorf("cached value = %q, want %q", out.String(), name)
		}
	}
}

func Test_Encoder_EncodeReflectedConcurrent(t *testing.T) {
	tmpl, err := Parse([]byte("{{Name}}{{#Items}}[{{.}}]{{/Items}}"), "")
	if err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 16; i++ {
		t.Run("cold cache", func(t *testing.T) {
			t.Parallel()
			value := struct {
				Name  string
				Items []uint16
			}{Name: t.Name(), Items: []uint16{1, 2}}
			var out bytes.Buffer
			enc := NewEncoder(&out)
			for j := 0; j < 20; j++ {
				out.Reset()
				if renderErr := enc.Encode(tmpl, &value); renderErr != nil {
					t.Fatal(renderErr)
				}

				if got, want := out.String(), value.Name+"[1][2]"; got != want {
					t.Errorf("Encode = %q, want %q", got, want)
				}
			}
		})
	}
}

func Test_Encoder_EncodeReflectedPartial(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "part"), []byte("partial{{Name}}"), 0o600); err != nil {
		t.Fatal(err)
	}

	tmpl, err := Parse([]byte("{{>part}}"), dir)
	if err != nil {
		t.Fatal(err)
	}

	var values = []interface{}{map[string]string{}, struct{ Name string }{"Go"}, false}
	for _, value := range values {
		var out bytes.Buffer
		if err = NewEncoder(&out).Encode(tmpl, value); err != nil {
			t.Fatal(err)
		}

		if !strings.HasPrefix(out.String(), "partial") {
			t.Errorf("partial output = %q", out.String())
		}
	}
}

func Test_Encoder_EncodeScalarReuse(t *testing.T) {
	large := strconv.FormatFloat(math.MaxFloat64, 'f', -1, 64)
	small := strconv.FormatFloat(math.SmallestNonzeroFloat64, 'f', -1, 64)
	var tests = []struct {
		name  string
		value interface{}
		want  string
	}{
		{name: "string", value: "<&\x00\xff世界", want: "&lt;&amp;\x00\xff世界/<&\x00\xff世界"},
		{name: "bytes", value: []byte("<&\x00\xff世界"), want: "&lt;&amp;\x00\xff世界/<&\x00\xff世界"},
		{name: "long string", value: strings.Repeat("x", 4096), want: strings.Repeat("x", 4096) + "/" + strings.Repeat("x", 4096)},
		{name: "integer", value: int64(math.MinInt64), want: "-9223372036854775808/-9223372036854775808"},
		{name: "unsigned", value: uint64(math.MaxUint64), want: "18446744073709551615/18446744073709551615"},
		{name: "large float", value: math.MaxFloat64, want: large + "/" + large},
		{name: "small float", value: math.SmallestNonzeroFloat64, want: small + "/" + small},
		{name: "boolean", value: true, want: "true/true"},
		{name: "nil", want: "/"},
	}

	tmpl, err := Parse([]byte("prefix:{{value}}/{{{value}}}:suffix"), "")
	if err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	enc := NewEncoder(&out)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Reuse both the encoder and its pooled output after different value sizes.
			for i := 0; i < 2; i++ {
				out.Reset()
				if err = enc.Encode(tmpl, InterfaceMap{"value": tt.value}); err != nil {
					t.Fatal(err)
				}

				if got, want := out.String(), "prefix:"+tt.want+":suffix"; got != want {
					t.Errorf("Encode = %q, want %q", got, want)
				}
			}
		})
	}
}

func Test_Encoder_EncodeLargeBufferReuse(t *testing.T) {
	tmpl, err := Parse([]byte("[{{value}}]"), "")
	if err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	enc := NewEncoder(&out)
	for _, size := range []int{1, 128 * 1024, 1, 128 * 1024, 1} {
		value := strings.Repeat("x", size)
		out.Reset()
		if err = enc.Encode(tmpl, InterfaceMap{"value": value}); err != nil {
			t.Fatal(err)
		}

		if got, want := out.String(), "["+value+"]"; got != want {
			t.Errorf("output with %d bytes was corrupted", size)
		}
	}
}

func Test_Encoder_Encode(t *testing.T) {
	var tests = []struct {
		name string
		src  string
		data interface{}
		want string
	}{
		{name: "empty"},
		{name: "literal", src: "literal", want: "literal"},
		{name: "byte provider", src: "{{name}}", data: BytesMap{"name": []byte("<&")}, want: "&lt;&amp;"},
		{name: "values", src: "{{name}}/{{{html}}}", data: StringMap{"name": "<&", "html": "<b>ok</b>"}, want: "&lt;&amp;/<b>ok</b>"},
		{name: "list", src: "{{#.}}{{.}},{{/.}}", data: []int{1, 2}, want: "1,2,"},
		{name: "inverted", src: "{{^.}}empty{{/.}}", want: "empty"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpl, err := Parse([]byte(tt.src), "")
			if err != nil {
				t.Fatal(err)
			}

			var out bytes.Buffer
			enc := NewEncoder(&out)
			if err = enc.Encode(tmpl, tt.data); err != nil {
				t.Fatal(err)
			}

			if got := out.String(); got != tt.want {
				t.Errorf("Encode = %q, want %q", got, tt.want)
			}
		})
	}
}

func Test_Encoder_EncodeErrors(t *testing.T) {
	providerErr := errors.New("provider failed")
	var tests = []struct {
		name string
		src  string
		data interface{}
		err  error
	}{
		{name: "unsupported root", src: "before", data: make(chan int), err: ErrUnsupportedType},
		{name: "unsupported list item", src: "before{{#.}}{{.}}{{/.}}", data: []interface{}{make(chan int)}, err: ErrUnsupportedType},
		{name: "nil provider", src: "before{{#.}}item{{/.}}after", data: []Marshaler{nil}, err: ErrUnsupportedType},
		{name: "map value", src: "before{{value}}after", data: InterfaceMap{"value": struct{}{}}, err: ErrUnsupportedType},
		{name: "root list section", src: "before{{#items}}bad{{/items}}", data: []Marshaler{}, err: ErrUnsupportedType},
		{name: "nil root section", src: "before{{#items}}bad{{/items}}", err: ErrUnsupportedType},
		{name: "provider", src: "before", data: failingMarshaler{err: providerErr}, err: providerErr},
		{name: "first list provider", src: "before{{#.}}item{{/.}}after", data: []Marshaler{failingMarshaler{err: providerErr}, StringMap{}}, err: providerErr},
		{name: "nested list provider", src: "before{{#items}}item{{/items}}after", data: InterfaceMap{"items": []Marshaler{failingMarshaler{err: providerErr}, StringMap{}}}, err: providerErr},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpl, err := Parse([]byte(tt.src), "")
			if err != nil {
				t.Fatal(err)
			}

			w := outputWriter{limit: -1}
			enc := NewEncoder(&w)
			if err = enc.Encode(tmpl, tt.data); !errors.Is(err, tt.err) {
				t.Errorf("Encode = %v, want %v", err, tt.err)
			}

			if w.calls != 0 || len(w.data) != 0 {
				t.Errorf("render error wrote %q in %d calls", w.data, w.calls)
			}

			// A failed render must release renderer state before the next call.
			if err = enc.Encode(tmpl, InterfaceMap{}); err != nil {
				t.Fatalf("Encode after failure = %v", err)
			}
		})
	}
}

func Test_Encoder_EncodeWriterErrors(t *testing.T) {
	tmpl, err := Parse([]byte("hello"), "")
	if err != nil {
		t.Fatal(err)
	}

	writeErr := errors.New("write failed")
	var tests = []struct {
		name  string
		limit int
		err   error
		want  error
	}{
		{name: "short write", limit: 2, want: io.ErrShortWrite},
		{name: "no progress", limit: 0, want: io.ErrShortWrite},
		{name: "write failure", limit: -1, err: writeErr, want: writeErr},
		{name: "partial failure", limit: 2, err: writeErr, want: writeErr},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := outputWriter{limit: tt.limit, err: tt.err}
			enc := NewEncoder(&w)
			if err = enc.Encode(tmpl, nil); !errors.Is(err, tt.want) {
				t.Errorf("Encode = %v, want wrapped %v", err, tt.want)
			}

			if w.calls != 1 {
				t.Errorf("Write called %d times, want once", w.calls)
			}
		})
	}
}

func Test_Encoder_EncodeReuse(t *testing.T) {
	tmpl, err := Parse([]byte("{{name}}"), "")
	if err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	enc := NewEncoder(&out)
	for _, name := range []string{"Go", "pher"} {
		if err = enc.Encode(tmpl, StringMap{"name": name}); err != nil {
			t.Fatal(err)
		}
	}

	if got := out.String(); got != "Gopher" {
		t.Errorf("repeated Encode = %q, want Gopher without a newline", got)
	}
}

func Test_Encoder_EncodeInvalidConfiguration(t *testing.T) {
	tmpl, err := Parse([]byte("hello"), "")
	if err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	var tests = []struct {
		name string
		enc  *Encoder
		tmpl *Template
		want string
	}{
		{name: "nil writer", enc: NewEncoder(nil), tmpl: tmpl, want: "nil writer"},
		{name: "nil template", enc: NewEncoder(&out), want: "nil template"},
		{name: "zero encoder", enc: new(Encoder), tmpl: tmpl, want: "nil writer"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.enc.Encode(tt.tmpl, nil); got == nil || !strings.Contains(got.Error(), tt.want) {
				t.Errorf("Encode = %v, want error containing %q", got, tt.want)
			}
		})
	}
}

func Test_Encoder_EncodeConcurrent(t *testing.T) {
	tmpl, err := Parse([]byte("{{name}}:{{#items}}{{.}},{{/items}}"), "")
	if err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 16; i++ {
		t.Run("shared template", func(t *testing.T) {
			t.Parallel()
			var out bytes.Buffer
			enc := NewEncoder(&out)
			for j := 0; j < 20; j++ {
				out.Reset()
				if encodeErr := enc.Encode(tmpl, InterfaceMap{"name": "Go", "items": []int{1, 2}}); encodeErr != nil {
					t.Fatal(encodeErr)
				}

				if got := out.String(); got != "Go:1,2," {
					t.Fatalf("Encode = %q, want Go:1,2,", got)
				}
			}
		})
	}
}

func Test_Encoder_EncodeTemplates(t *testing.T) {
	var (
		greeting *Template
		number   *Template
		err      error
		out      bytes.Buffer
	)

	if greeting, err = Parse([]byte("Hello {{name}}!"), ""); err != nil {
		t.Fatal(err)
	}

	if number, err = Parse([]byte(" [{{value}}]"), ""); err != nil {
		t.Fatal(err)
	}

	enc := NewEncoder(&out)
	if err = enc.Encode(nil, nil); err == nil {
		t.Fatal("Encode with a nil template succeeded")
	}

	if out.Len() != 0 {
		t.Fatalf("nil template wrote %q", out.String())
	}

	var calls = []struct {
		tmpl *Template
		data interface{}
	}{
		{tmpl: greeting, data: StringMap{"name": "Go"}},
		{tmpl: number, data: InterfaceMap{"value": 42}},
		{tmpl: greeting, data: StringMap{"name": "Gopher"}},
	}

	for _, call := range calls {
		if err = enc.Encode(call.tmpl, call.data); err != nil {
			t.Fatal(err)
		}
	}

	if got, want := out.String(), "Hello Go! [42]Hello Gopher!"; got != want {
		t.Errorf("Encode with different templates = %q, want %q", got, want)
	}
}

func Test_Encoder_EncodeLiteralFastPath(t *testing.T) {
	var (
		providerErr = errors.New("provider failed")
		writeErr    = errors.New("write failed")
	)

	type testcase struct {
		name      string
		src       string
		data      interface{}
		limit     int
		writeErr  error
		want      string
		wantErr   error
		wantCalls int
	}

	var tests = []testcase{
		{
			name:      "empty template nil data",
			src:       "",
			limit:     -1,
			wantCalls: 1,
		},
		{
			name:      "literal template nil data",
			src:       "literal text",
			limit:     -1,
			want:      "literal text",
			wantCalls: 1,
		},
		{
			name:    "literal template marshaler error",
			src:     "literal text",
			data:    failingMarshaler{err: providerErr},
			limit:   -1,
			wantErr: providerErr,
		},
		{
			name:    "literal template unsupported data",
			src:     "literal text",
			data:    make(chan int),
			limit:   -1,
			wantErr: ErrUnsupportedType,
		},
		{
			name:      "literal template short write",
			src:       "literal text",
			limit:     3,
			want:      "lit",
			wantErr:   io.ErrShortWrite,
			wantCalls: 1,
		},
		{
			name:      "literal template write error",
			src:       "literal text",
			limit:     -1,
			writeErr:  writeErr,
			want:      "literal text",
			wantErr:   writeErr,
			wantCalls: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var (
				tmpl *Template
				err  error
			)

			if tmpl, err = Parse([]byte(tt.src), ""); err != nil {
				t.Fatal(err)
			}

			if !tmpl.literal {
				t.Fatalf("tmpl.literal = false, want true for %q", tt.src)
			}

			w := outputWriter{limit: tt.limit, err: tt.writeErr}
			if err = NewEncoder(&w).Encode(tmpl, tt.data); !errors.Is(err, tt.wantErr) {
				t.Fatalf("Encode = %v, want %v", err, tt.wantErr)
			}

			if got := string(w.data); got != tt.want || w.calls != tt.wantCalls {
				t.Fatalf("Encode wrote (%q, %d calls), want (%q, %d calls)", got, w.calls, tt.want, tt.wantCalls)
			}
		})
	}
}

func BenchmarkEncoder(b *testing.B) {
	var items = make([]interface{}, 100)
	for i := range items {
		items[i] = map[string]interface{}{"name": "Gopher"}
	}

	var tests = []struct {
		name string
		src  string
		data interface{}
		want string
	}{
		{name: "Strings", src: strings.Repeat("{{name}} ", 16), data: InterfaceMap{"name": "Gopher"}, want: strings.Repeat("Gopher ", 16)},
		{name: "StringMap", src: "{{name}}", data: StringMap{"name": "Gopher"}, want: "Gopher"},
		{name: "BytesMap", src: "{{name}}", data: BytesMap{"name": []byte("Gopher")}, want: "Gopher"},
		{name: "Numbers", src: "{{count}}/{{price}}/{{enabled}}", data: InterfaceMap{"count": 42, "price": 12.5, "enabled": true}, want: "42/12.5/true"},
		{name: "List100", src: "{{#items}}<li>{{name}}</li>{{/items}}", data: InterfaceMap{"items": items}, want: strings.Repeat("<li>Gopher</li>", 100)},
		{name: "PrimitiveList", src: "{{#.}}{{.}},{{/.}}", data: []string{"Go", "Mustache"}, want: "Go,Mustache,"},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			tmpl, err := Parse([]byte(tt.src), "")
			if err != nil {
				b.Fatal(err)
			}

			var out bytes.Buffer
			if err = NewEncoder(&out).Encode(tmpl, tt.data); err != nil {
				b.Fatal(err)
			}

			if got := out.String(); got != tt.want {
				b.Fatalf("Encode = %q, want %q", got, tt.want)
			}

			enc := NewEncoder(io.Discard)
			b.ReportAllocs()
			b.SetBytes(int64(len(tt.want)))
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if err = enc.Encode(tmpl, tt.data); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkEncoderReflection(b *testing.B) {
	type person struct {
		Name  string
		Count int
	}
	value := person{Name: "Gopher", Count: 42}
	var (
		people    = make([]person, 100)
		providers = make([]Marshaler, 100)
	)

	for i := range people {
		people[i] = value
		providers[i] = InterfaceMap{"Name": "Gopher"}
	}

	var tests = []struct {
		name string
		src  string
		data interface{}
		want string
	}{
		{name: "Struct", src: "{{Name}}/{{Count}}", data: value, want: "Gopher/42"},
		{name: "StructPointer", src: "{{Name}}/{{Count}}", data: &value, want: "Gopher/42"},
		{name: "TypedList100", src: "{{#.}}{{Name}}{{/.}}", data: people, want: strings.Repeat("Gopher", 100)},
		{name: "ProviderList100", src: "{{#.}}{{Name}}{{/.}}", data: providers, want: strings.Repeat("Gopher", 100)},
		{name: "RawMap", src: "{{Name}}/{{Count}}", data: map[string]interface{}{"Name": "Gopher", "Count": 42}, want: "Gopher/42"},
		{name: "Provider", src: "{{Name}}/{{Count}}", data: InterfaceMap{"Name": "Gopher", "Count": 42}, want: "Gopher/42"},
		{name: "Array", src: "{{#.}}{{.}}{{/.}}", data: [3]uint16{1, 2, 3}, want: "123"},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			tmpl, err := Parse([]byte(tt.src), "")
			if err != nil {
				b.Fatal(err)
			}

			var out bytes.Buffer
			if err = NewEncoder(&out).Encode(tmpl, tt.data); err != nil {
				b.Fatal(err)
			}

			if got := out.String(); got != tt.want {
				b.Fatalf("Encode = %q, want %q", got, tt.want)
			}

			enc := NewEncoder(io.Discard)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if err = enc.Encode(tmpl, tt.data); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkEncoderReflectionCold(b *testing.B) {
	source := []byte("{{Name}}/{{Count}}")
	value := struct {
		Name  string
		Count int
	}{Name: "Gopher", Count: 42}
	enc := NewEncoder(io.Discard)
	b.ReportAllocs()
	for b.Loop() {
		tmpl, err := Parse(source, "")
		if err != nil {
			b.Fatal(err)
		}

		if err = enc.Encode(tmpl, &value); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkEncoderParallel(b *testing.B) {
	var tests = []struct {
		name string
		data interface{}
	}{
		{name: "Provider", data: InterfaceMap{"Name": "Gopher"}},
		{name: "Struct", data: &struct{ Name string }{"Gopher"}},
		{name: "RawMap", data: map[string]interface{}{"Name": "Gopher"}},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			tmpl, err := Parse([]byte(strings.Repeat("{{Name}}", 16)), "")
			if err != nil {
				b.Fatal(err)
			}

			var out bytes.Buffer
			if err = NewEncoder(&out).Encode(tmpl, tt.data); err != nil {
				b.Fatal(err)
			}

			if got, want := out.String(), strings.Repeat("Gopher", 16); got != want {
				b.Fatalf("Encode = %q, want %q", got, want)
			}

			b.ReportAllocs()
			b.ResetTimer()
			b.RunParallel(func(pb *testing.PB) {
				enc := NewEncoder(io.Discard)
				for pb.Next() {
					if renderErr := enc.Encode(tmpl, tt.data); renderErr != nil {
						b.Error(renderErr)
						return
					}
				}
			})
		})
	}
}

func Test_Encoder_EncodeProviderConcurrent(t *testing.T) {
	tmpl, err := Parse([]byte("{{name}}:{{#items}}{{.}},{{/items}}"), "")
	if err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var out bytes.Buffer
			enc := NewEncoder(&out)
			for j := 0; j < 20; j++ {
				out.Reset()
				if encodeErr := enc.Encode(tmpl, InterfaceMap{"name": "Panda", "items": []int{1, 2}}); encodeErr != nil {
					t.Error(encodeErr)
					return
				}

				if got := out.String(); got != "Panda:1,2," {
					t.Errorf("encoded %q, want Panda:1,2,", got)
					return
				}
			}
		}()
	}

	wg.Wait()
}

func Test_Encoder_EncodeScalarMaps(t *testing.T) {
	type named map[string]string
	var cycle interface{}
	cycle = &cycle
	var tests = []struct {
		name         string
		data         interface{}
		source, want string
		err          error
	}{
		{name: "strings", data: map[string]string{"v": "<&"}, source: "{{v}}/{{{v}}}/{{missing}}", want: "&lt;&amp;/<&/"},
		{name: "bytes", data: map[string][]byte{"v": []byte("<&")}, source: "{{v}}/{{{v}}}/{{missing}}", want: "&lt;&amp;/<&/"},
		{name: "nil strings", data: map[string]string(nil), source: "a{{v}}b", want: "ab"},
		{name: "nil bytes", data: map[string][]byte(nil), source: "a{{v}}b", want: "ab"},
		{name: "nil interfaces", data: map[string]interface{}(nil), source: "a{{v}}b", want: "ab"},
		{name: "scalar fallback", data: map[string]interface{}{"v": complex(1, -2)}, source: "{{v}}", want: "(1-2i)"},
		{name: "pointer scalar", data: map[string]interface{}{"v": new(int)}, source: "{{v}}", want: "0"},
		{name: "named map", data: named{"v": "Go"}, source: "{{v}}", want: "Go"},
		{name: "dotted nil no masking", data: map[string]interface{}{"p.v": nil, "p": map[string]string{"v": "nested"}}, source: "a{{p.v}}b", want: "anestedb"},
		{name: "dotted empty never single", data: map[string]string{"p.v": ""}, source: "a{{p.v}}b", want: "ab"},
		{name: "dotted bytes never single", data: map[string][]byte{"p.v": []byte("exact")}, source: "{{p.v}}", want: ""},
		{name: "nested path", data: map[string]interface{}{"p": map[string]string{"v": "nested"}}, source: "{{p.v}}", want: "nested"},
		{name: "current map", data: map[string]interface{}{".": "literal key"}, source: "{{.}}", err: ErrUnsupportedType},
		{name: "provider scalar", data: map[string]interface{}{"v": reflectionProvider{}}, source: "before{{v}}", err: ErrUnsupportedType},
		{name: "cycle", data: map[string]interface{}{"v": cycle}, source: "before{{v}}", err: ErrUnsupportedType},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpl, err := Parse([]byte(tt.source), "")
			if err != nil {
				t.Fatal(err)
			}
			w := outputWriter{limit: -1, data: []byte("prefix:")}
			if err = NewEncoder(&w).Encode(tmpl, tt.data); !errors.Is(err, tt.err) {
				t.Fatalf("Encode = %v, want %v", err, tt.err)
			}
			if string(w.data) != "prefix:"+tt.want {
				t.Fatalf("output = %q, want %q", w.data, "prefix:"+tt.want)
			}
			if tt.err != nil && w.calls != 0 {
				t.Fatal("render error wrote output")
			}
		})
	}
}

func Test_Encoder_EncodeScalarMapReuse(t *testing.T) {
	tmpl, err := Parse([]byte("{{v}}"), "")
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	enc := NewEncoder(&out)
	stringsMap := map[string]string{"v": "first"}
	bytesMap := map[string][]byte{"v": []byte("second")}
	for _, value := range []interface{}{stringsMap, bytesMap} {
		out.Reset()
		if err = enc.Encode(tmpl, value); err != nil {
			t.Fatal(err)
		}
	}

	stringsMap["v"] = "changed"
	bytesMap["v"][0] = 'S'
	out.Reset()
	if err = enc.Encode(tmpl, stringsMap); err != nil {
		t.Fatal(err)
	}
	if out.String() != "changed" {
		t.Fatalf("updated string = %q", out.String())
	}
	out.Reset()
	if err = enc.Encode(tmpl, bytesMap); err != nil {
		t.Fatal(err)
	}
	if out.String() != "Second" {
		t.Fatalf("updated bytes = %q", out.String())
	}
	delete(stringsMap, "v")
	out.Reset()
	if err = enc.Encode(tmpl, stringsMap); err != nil {
		t.Fatal(err)
	}
	if out.Len() != 0 {
		t.Fatalf("deleted value = %q", out.String())
	}
}

func BenchmarkEncoderScalarMaps(b *testing.B) {
	type named map[string]string
	var tests = []struct {
		name, key string
		data      interface{}
	}{
		{name: "Strings", key: "name", data: map[string]string{"name": "Gopher"}},
		{name: "Bytes", key: "name", data: map[string][]byte{"name": []byte("Gopher")}},
		{name: "Interfaces", key: "name", data: map[string]interface{}{"name": "Gopher"}},
		{name: "Named", key: "name", data: named{"name": "Gopher"}},
		{name: "Dotted", key: "person.name", data: map[string]interface{}{"person": map[string]interface{}{"name": "Gopher"}}},
		{name: "DottedNoMasking", key: "person.name", data: map[string]interface{}{"person.name": "ignored", "person": map[string]interface{}{"name": "Gopher"}}},
	}
	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			tmpl, err := Parse([]byte(strings.Repeat("{{"+tt.key+"}}", 16)), "")
			if err != nil {
				b.Fatal(err)
			}
			var out bytes.Buffer
			if err = NewEncoder(&out).Encode(tmpl, tt.data); err != nil {
				b.Fatal(err)
			}
			if out.String() != strings.Repeat("Gopher", 16) {
				b.Fatal("incorrect output")
			}
			enc := NewEncoder(io.Discard)
			b.ReportAllocs()
			for b.Loop() {
				if err = enc.Encode(tmpl, tt.data); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func Test_Encoder_EncodeProviderListReuse(t *testing.T) {
	var tests = []struct {
		name, source, want string
		data               interface{}
	}{
		{name: "nil callback after reflected item", source: "{{#.}}[{{Name}}]{{/.}}", data: []interface{}{struct{ Name string }{"field"}, nilMarshaler{}, InterfaceMap{"Name": "last"}}, want: "[field][][last]"},
		{name: "provider followed by reflected context", source: "{{#.}}[{{#show}}{{Name}}{{/show}}{{^missing}}!{{/missing}}]{{/.}}", data: []interface{}{InterfaceMap{"show": true, "Name": "provider"}, struct{ show bool }{}, map[string]interface{}{"show": true, "Name": "map"}}, want: "[provider!][!][map!]"},
		{name: "adapter reset", source: "{{#.}}[{{Name}}]{{/.}}", data: []interface{}{StringMap{"Name": "string"}, BytesMap{"Name": []byte("bytes")}, nilMarshaler{}, reflectionProvider{}, nil}, want: "[string][bytes][][custom][]"},
		{name: "nested providers", source: "{{#.}}{{#Items}}[{{Name}}]{{/Items}}{{/.}}", data: []Marshaler{InterfaceMap{"Items": []Marshaler{InterfaceMap{"Name": "one"}, InterfaceMap{"Name": "two"}}}, InterfaceMap{"Items": []Marshaler{InterfaceMap{"Name": "three"}}}}, want: "[one][two][three]"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := test([]byte(tt.source), tt.data, tt.want); err != nil {
				t.Fatal(err)
			}
		})
	}

	tmpl, err := Parse([]byte("before{{#.}}{{Name}}{{/.}}"), "")
	if err != nil {
		t.Fatal(err)
	}
	providerErr := errors.New("provider list failed")
	w := outputWriter{limit: -1, data: []byte("prefix:")}
	enc := NewEncoder(&w)
	if err = enc.Encode(tmpl, []Marshaler{InterfaceMap{"Name": "first"}, failingMarshaler{err: providerErr}}); !errors.Is(err, providerErr) {
		t.Fatalf("Encode = %v", err)
	}
	if w.calls != 0 || string(w.data) != "prefix:" {
		t.Fatal("provider error changed writer")
	}
	if err = enc.Encode(tmpl, []Marshaler{InterfaceMap{"Name": "next"}}); err != nil {
		t.Fatal(err)
	}
	if string(w.data) != "prefix:beforenext" {
		t.Fatalf("reuse = %q", w.data)
	}
}

func Test_Encoder_SetBufferRetentionLimit(t *testing.T) {
	enc := NewEncoder(io.Discard)
	if err := enc.SetBufferRetentionLimit(256 * 1024); err != nil {
		t.Fatal(err)
	}
	configured := enc.bp
	if configured == nil {
		t.Fatal("positive limit did not select an encoder pool")
	}
	if err := enc.SetBufferRetentionLimit(-1); err == nil {
		t.Fatal("negative capacity accepted")
	}
	if enc.bp != configured {
		t.Fatal("invalid limit changed the configuration")
	}
	if err := enc.SetBufferRetentionLimit(0); err != nil {
		t.Fatal(err)
	}
	if enc.bp != nil {
		t.Fatal("zero did not restore the default pool")
	}
}

func Test_Encoder_EncodeBufferRetention(t *testing.T) {
	var cases = []struct {
		name, source, want string
		data               interface{}
	}{
		{name: "small", source: "{{value}}", data: InterfaceMap{"value": "Go"}, want: "Go"},
		{name: "boundary", source: strings.Repeat("x", 64*1024), data: InterfaceMap{}, want: strings.Repeat("x", 64*1024)},
		{name: "above boundary", source: strings.Repeat("x", 64*1024+1), data: InterfaceMap{}, want: strings.Repeat("x", 64*1024+1)},
		{name: "large literal", source: strings.Repeat("x", 128*1024), data: InterfaceMap{}, want: strings.Repeat("x", 128*1024)},
		{name: "escape expansion", source: "{{value}}", data: InterfaceMap{"value": strings.Repeat("<", 16*1024)}, want: strings.Repeat("&lt;", 16*1024)},
	}
	for _, limit := range []int{0, 1, 64 * 1024, 256 * 1024} {
		t.Run(strconv.Itoa(limit), func(t *testing.T) {
			var out bytes.Buffer
			enc := NewEncoder(&out)
			if err := enc.SetBufferRetentionLimit(limit); err != nil {
				t.Fatal(err)
			}
			for _, tt := range cases {
				t.Run(tt.name, func(t *testing.T) {
					tmpl, err := Parse([]byte(tt.source), "")
					if err != nil {
						t.Fatal(err)
					}
					original := tmpl.bp
					out.Reset()
					if err = enc.Encode(tmpl, tt.data); err != nil {
						t.Fatal(err)
					}
					if out.String() != tt.want {
						t.Fatal("incorrect output")
					}
					if tmpl.bp != original {
						t.Fatal("encoder changed the shared template pool")
					}
				})
			}
		})
	}
}

func Test_Encoder_EncodeBufferRetentionErrors(t *testing.T) {
	tmpl, err := Parse([]byte("before{{value}}after"), "")
	if err != nil {
		t.Fatal(err)
	}
	w := outputWriter{limit: -1, data: []byte("prefix:")}
	enc := NewEncoder(&w)
	if err = enc.SetBufferRetentionLimit(256 * 1024); err != nil {
		t.Fatal(err)
	}
	if err = enc.Encode(tmpl, InterfaceMap{"value": make(chan int)}); err != ErrUnsupportedType {
		t.Fatalf("render error = %v", err)
	}
	if w.calls != 0 || string(w.data) != "prefix:" {
		t.Fatal("rendering error changed the writer")
	}
	if err = enc.Encode(tmpl, InterfaceMap{"value": "valid"}); err != nil {
		t.Fatal(err)
	}
	if string(w.data) != "prefix:beforevalidafter" {
		t.Fatal("encoder did not recover after rendering failure")
	}
	w.limit = 1
	if err = enc.Encode(tmpl, InterfaceMap{"value": "valid"}); !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("short write = %v", err)
	}
	writeErr := errors.New("writer failed")
	w.limit = -1
	w.err = writeErr
	if err = enc.Encode(tmpl, InterfaceMap{"value": "valid"}); !errors.Is(err, writeErr) {
		t.Fatalf("write failure = %v", err)
	}
}

func Test_Encoder_EncodeBufferRetentionConcurrent(t *testing.T) {
	source := strings.Repeat("x", 128*1024)
	tmpl, err := Parse([]byte(source), "")
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var out bytes.Buffer
			enc := NewEncoder(&out)
			if setErr := enc.SetBufferRetentionLimit(256 * 1024); setErr != nil {
				t.Error(setErr)
				return
			}
			for j := 0; j < 4; j++ {
				out.Reset()
				if encodeErr := enc.Encode(tmpl, InterfaceMap{}); encodeErr != nil {
					t.Error(encodeErr)
					return
				}
				if out.String() != source {
					t.Error("incorrect concurrent output")
					return
				}
			}
		}()
	}

	wg.Wait()
}

func BenchmarkEncoderBufferRetention(b *testing.B) {
	var cases = []struct {
		name    string
		size    int
		escaped bool
	}{
		{name: "Literal32K", size: 32 * 1024},
		{name: "Literal64K", size: 64 * 1024},
		{name: "Literal64KPlusOne", size: 64*1024 + 1},
		{name: "Literal128K", size: 128 * 1024},
		{name: "Escaped128K", size: 128 * 1024, escaped: true},
	}
	for _, tt := range cases {
		b.Run(tt.name, func(b *testing.B) {
			for _, limit := range []int{0, 256 * 1024} {
				name := "Default"
				if limit != 0 {
					name = "Retain256KiB"
				}
				b.Run(name, func(b *testing.B) {
					payload := strings.Repeat("x", tt.size)
					source := payload
					if tt.escaped {
						source = "{{value}}"
					}
					tmpl, err := Parse([]byte(source), "")
					if err != nil {
						b.Fatal(err)
					}
					data := InterfaceMap{"value": payload}
					var out bytes.Buffer
					enc := NewEncoder(&out)
					if err = enc.SetBufferRetentionLimit(limit); err != nil {
						b.Fatal(err)
					}
					if err = enc.Encode(tmpl, data); err != nil {
						b.Fatal(err)
					}
					if out.String() != payload {
						b.Fatal("incorrect output")
					}
					enc.w = io.Discard
					b.ReportAllocs()
					b.SetBytes(int64(len(payload)))
					for b.Loop() {
						if err = enc.Encode(tmpl, data); err != nil {
							b.Fatal(err)
						}
					}
				})
			}
		})
	}
}
