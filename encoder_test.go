package mustache

import (
	"bytes"
	"errors"
	"io"
	"math"
	"strconv"
	"strings"
	"testing"
)

func Test_Encoder_EncodeScalarReuse(t *testing.T) {
	large := strconv.FormatFloat(math.MaxFloat64, 'f', -1, 64)
	small := strconv.FormatFloat(math.SmallestNonzeroFloat64, 'f', -1, 64)
	var tests = []struct {
		name  string
		value interface{}
		want  string
	}{
		{name: "string", value: "<&\x00\xff世界", want: "&#60;&#38;\x00\xff世界/<&\x00\xff世界"},
		{name: "bytes", value: []byte("<&\x00\xff世界"), want: "&#60;&#38;\x00\xff世界/<&\x00\xff世界"},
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

func Test_Encoder_Encode(t *testing.T) {
	var tests = []struct {
		name string
		src  string
		data interface{}
		want string
	}{
		{name: "empty"},
		{name: "literal", src: "literal", want: "literal"},
		{name: "values", src: "{{name}}/{{{html}}}", data: StringMap{"name": "<&", "html": "<b>ok</b>"}, want: "&#60;&#38;/<b>ok</b>"},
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
		{name: "unsupported root", src: "before", data: 42, err: ErrUnsupportedType},
		{name: "nil list item", src: "before", data: []interface{}{nil}, err: ErrUnsupportedType},
		{name: "nil provider", src: "before{{#.}}item{{/.}}after", data: []Aficionado{nil}, err: ErrUnsupportedType},
		{name: "map value", src: "before{{value}}after", data: InterfaceMap{"value": struct{}{}}, err: ErrUnsupportedType},
		{name: "root list section", src: "before{{#items}}bad{{/items}}", data: []Aficionado{}, err: ErrUnsupportedType},
		{name: "nil root section", src: "before{{#items}}bad{{/items}}", err: ErrUnsupportedType},
		{name: "provider", src: "before", data: failingAficionado{err: providerErr}, err: providerErr},
		{name: "first list provider", src: "before{{#.}}item{{/.}}after", data: []Aficionado{failingAficionado{err: providerErr}, StringMap{}}, err: providerErr},
		{name: "nested list provider", src: "before{{#items}}item{{/items}}after", data: InterfaceMap{"items": []Aficionado{failingAficionado{err: providerErr}, StringMap{}}}, err: providerErr},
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
