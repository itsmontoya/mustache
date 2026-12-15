package mustache

import (
	"bytes"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func test(src []byte, data interface{}, want string) (err error) {
	var (
		t   *Template
		out strings.Builder
	)

	if t, err = Parse(src, ""); err != nil {
		return fmt.Errorf("parse template: %w", err)
	}

	enc := NewEncoder(&out)
	if err = enc.Encode(t, data); err != nil {
		return fmt.Errorf("render template: %w", err)
	}

	if got := out.String(); got != want {
		return fmt.Errorf("rendered %q, want %q", got, want)
	}

	return nil
}

func Test_renderNilMarshaler(t *testing.T) {
	tmpl, err := Parse([]byte("before{{name}}after"), "")
	if err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	buf.WriteString("existing output")
	if err = render(&tmpl.tree, nil, &buf, tmpl.cache, nil, renderState{}); err != ErrUnsupportedType {
		t.Errorf("render nil marshaler = %v, want ErrUnsupportedType", err)
	}

	if got := buf.String(); got != "existing output" {
		t.Errorf("nil marshaler changed output to %q", got)
	}
}

func Test_getValueBytes(t *testing.T) {
	var tests = []struct {
		name    string
		value   interface{}
		want    string
		ok      bool
		invalid bool
	}{
		{name: "bytes", value: []byte("bytes"), want: "bytes", ok: true},
		{name: "nil bytes", value: []byte(nil), ok: true},
		{name: "string", value: "hello", want: "hello", ok: true},
		{name: "empty string", value: "", ok: true},
		{name: "int64", value: int64(-9223372036854775808), want: "-9223372036854775808", ok: true},
		{name: "int32", value: int32(-2147483648), want: "-2147483648", ok: true},
		{name: "int16", value: int16(-32768), want: "-32768", ok: true},
		{name: "int8", value: int8(-128), want: "-128", ok: true},
		{name: "int", value: -42, want: "-42", ok: true},
		{name: "uint64", value: uint64(18446744073709551615), want: "18446744073709551615", ok: true},
		{name: "uint32", value: uint32(4294967295), want: "4294967295", ok: true},
		{name: "uint16", value: uint16(65535), want: "65535", ok: true},
		{name: "uint8", value: uint8(255), want: "255", ok: true},
		{name: "uint", value: uint(0), want: "0", ok: true},
		{name: "float64", value: float64(-123.125), want: "-123.125", ok: true},
		{name: "float32", value: float32(1.25), want: "1.25", ok: true},
		{name: "large float", value: math.MaxFloat64, want: strconv.FormatFloat(math.MaxFloat64, 'f', -1, 64), ok: true},
		{name: "small float", value: math.SmallestNonzeroFloat64, want: strconv.FormatFloat(math.SmallestNonzeroFloat64, 'f', -1, 64), ok: true},
		{name: "infinity", value: math.Inf(1), want: "+Inf", ok: true},
		{name: "nan", value: math.NaN(), want: "NaN", ok: true},
		{name: "true", value: true, want: "true", ok: true},
		{name: "false", value: false, want: "false", ok: true},
		{name: "nil"},
		{name: "unsupported", value: struct{}{}, invalid: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			buf.Grow(32)
			buf.WriteString("prefix:")
			b, ok, invalid := getValueBytes(tt.value, buf.AvailableBuffer())
			if string(b) != tt.want || ok != tt.ok || invalid != tt.invalid {
				t.Errorf("getValueBytes(%#v) = (%q, %t, %t), want (%q, %t, %t)", tt.value, b, ok, invalid, tt.want, tt.ok, tt.invalid)
			}

			buf.Write(b)
			if got, want := buf.String(), "prefix:"+tt.want; got != want {
				t.Errorf("buffer = %q, want %q", got, want)
			}
		})
	}
}

func Test_sliceValues(t *testing.T) {
	var tests = []struct {
		name  string
		slice interface{ Values() []Marshaler }
		want  []Marshaler
	}{
		{name: "bytes", slice: ByteSlice{0, 255}, want: []Marshaler{Value{uint8(0)}, Value{uint8(255)}}},
		{name: "strings", slice: StringSlice{"a", "b"}, want: []Marshaler{Value{"a"}, Value{"b"}}},
		{name: "int64s", slice: Int64Slice{-1, 2}, want: []Marshaler{Value{int64(-1)}, Value{int64(2)}}},
		{name: "int32s", slice: Int32Slice{-1, 2}, want: []Marshaler{Value{int32(-1)}, Value{int32(2)}}},
		{name: "ints", slice: IntSlice{-1, 2}, want: []Marshaler{Value{-1}, Value{2}}},
		{name: "float64s", slice: Float64Slice{-1.5, 2.5}, want: []Marshaler{Value{float64(-1.5)}, Value{float64(2.5)}}},
		{name: "float32s", slice: Float32Slice{-1.5, 2.5}, want: []Marshaler{Value{float32(-1.5)}, Value{float32(2.5)}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.slice.Values(); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Values = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func Test_sliceValuesEmpty(t *testing.T) {
	var tests = []struct {
		name  string
		slice interface{ Values() []Marshaler }
	}{
		{name: "nil bytes", slice: ByteSlice(nil)},
		{name: "empty bytes", slice: ByteSlice{}},
		{name: "nil strings", slice: StringSlice(nil)},
		{name: "empty strings", slice: StringSlice{}},
		{name: "nil int64s", slice: Int64Slice(nil)},
		{name: "empty int64s", slice: Int64Slice{}},
		{name: "nil int32s", slice: Int32Slice(nil)},
		{name: "empty int32s", slice: Int32Slice{}},
		{name: "nil ints", slice: IntSlice(nil)},
		{name: "empty ints", slice: IntSlice{}},
		{name: "nil float64s", slice: Float64Slice(nil)},
		{name: "empty float64s", slice: Float64Slice{}},
		{name: "nil float32s", slice: Float32Slice(nil)},
		{name: "empty float32s", slice: Float32Slice{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.slice.Values(); got == nil || len(got) != 0 {
				t.Errorf("Values() = %#v, want an empty non-nil slice", got)
			}
		})
	}
}

func Test_writeEscaped(t *testing.T) {
	var tests = []struct {
		name string
		in   string
		want string
	}{
		{name: "empty"},
		{name: "plain", in: "hello Gopher", want: "hello Gopher"},
		{name: "all special", in: "'\"&<>", want: "'&quot;&amp;&lt;&gt;"},
		{name: "mixed", in: "a<b&c>d\"e'f", want: "a&lt;b&amp;c&gt;d&quot;e'f"},
		{name: "existing entity", in: "&amp;", want: "&amp;amp;"},
		{name: "unicode", in: "こんにちは <世界>", want: "こんにちは &lt;世界&gt;"},
		{name: "other punctuation", in: "`!=+{}[]", want: "`!=+{}[]"},
		{name: "binary", in: "\x00\xff<\x80", want: "\x00\xff&lt;\x80"},
		{name: "dense", in: strings.Repeat("<&>", 128), want: strings.Repeat("&lt;&amp;&gt;", 128)},
		{name: "sparse", in: strings.Repeat("a", 4096) + "<", want: strings.Repeat("a", 4096) + "&lt;"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			in := []byte(tt.in)
			buf.WriteString("prefix:")
			writeEscaped(&buf, in)
			if got, want := buf.String(), "prefix:"+tt.want; got != want {
				t.Errorf("writeEscaped = %q, want %q", got, want)
			}

			buf.Reset()
			writeEscaped(&buf, tt.in)
			if got := buf.String(); got != tt.want {
				t.Errorf("writeEscaped string = %q, want %q", got, tt.want)
			}

			if string(in) != tt.in {
				t.Fatal("input bytes changed")
			}
		})
	}
}

func Test_writeEscapedOverlappingBuffer(t *testing.T) {
	for _, capacity := range []int{32, 1024} {
		var buf bytes.Buffer
		buf.Grow(capacity)
		buf.WriteString("prefix:")
		in := append(buf.AvailableBuffer(), "a<&>z"...)
		writeEscaped(&buf, in)
		if got, want := buf.String(), "prefix:a&lt;&amp;&gt;z"; got != want {
			t.Errorf("overlapping input = %q, want %q", got, want)
		}
	}
}

func BenchmarkEscaping(b *testing.B) {
	var tests = []struct {
		name string
		in   string
		want string
	}{
		{name: "Empty"},
		{name: "OnePlain", in: "x", want: "x"},
		{name: "ShortPlain", in: "Gopher", want: "Gopher"},
		{name: "ShortDense", in: "<&>", want: "&lt;&amp;&gt;"},
		{name: "Plain", in: strings.Repeat("text ", 128), want: strings.Repeat("text ", 128)},
		{name: "Sparse", in: strings.Repeat("text ", 128) + "<", want: strings.Repeat("text ", 128) + "&lt;"},
		{name: "Dense", in: strings.Repeat("<&>", 128), want: strings.Repeat("&lt;&amp;&gt;", 128)},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			b.Run("String", func(b *testing.B) { benchmarkEscaping(b, tt.in, tt.want) })
			b.Run("Bytes", func(b *testing.B) { benchmarkEscaping(b, []byte(tt.in), tt.want) })
		})
	}
}

func benchmarkEscaping[T ~string | ~[]byte](b *testing.B, in T, want string) {
	var buf bytes.Buffer
	writeEscaped(&buf, in)
	if buf.String() != want {
		b.Fatal("incorrect escaping")
	}

	b.ReportAllocs()
	b.SetBytes(int64(len(in)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buf.Reset()
		writeEscaped(&buf, in)
	}
}

func Test_escapedByte(t *testing.T) {
	for i := 0; i < 256; i++ {
		b := byte(i)
		var want string
		switch b {
		case '"':
			want = "&quot;"
		case '&':
			want = "&amp;"
		case '<':
			want = "&lt;"
		case '>':
			want = "&gt;"
		}
		if got := escapedByte(b); got != want {
			t.Fatalf("escape byte %d = %q, want %q", i, got, want)
		}
	}
}

func Test_renderProviderTypeMismatch(t *testing.T) {
	tmpl, err := Parse([]byte("{{.}}"), "")
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	buf.WriteString("prefix:")
	if err = renderProvider(&tmpl.tree, tmpl.cache.MakeValue(42), &buf, tmpl.cache, nil, renderState{}); err != ErrUnsupportedType {
		t.Fatalf("renderProvider = %v, want unsupported", err)
	}
	if buf.String() != "prefix:" {
		t.Fatalf("renderProvider changed output to %q", buf.String())
	}
}

func Test_templatePartialSettingsDefaultPool(t *testing.T) {
	partials, baseDir, pool := templatePartialSettings(&Template{})
	if partials != nil || baseDir != "" || pool != bp {
		t.Fatalf("templatePartialSettings(&Template{}) = (%v, %q, %p), want (nil, \"\", %p)", partials, baseDir, pool, bp)
	}
}
