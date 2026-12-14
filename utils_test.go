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
		slice interface{ Values() []Aficionado }
		want  []Aficionado
	}{
		{name: "bytes", slice: ByteSlice{0, 255}, want: []Aficionado{Value{uint8(0)}, Value{uint8(255)}}},
		{name: "strings", slice: StringSlice{"a", "b"}, want: []Aficionado{Value{"a"}, Value{"b"}}},
		{name: "int64s", slice: Int64Slice{-1, 2}, want: []Aficionado{Value{int64(-1)}, Value{int64(2)}}},
		{name: "int32s", slice: Int32Slice{-1, 2}, want: []Aficionado{Value{int32(-1)}, Value{int32(2)}}},
		{name: "ints", slice: IntSlice{-1, 2}, want: []Aficionado{Value{-1}, Value{2}}},
		{name: "float64s", slice: Float64Slice{-1.5, 2.5}, want: []Aficionado{Value{float64(-1.5)}, Value{float64(2.5)}}},
		{name: "float32s", slice: Float32Slice{-1.5, 2.5}, want: []Aficionado{Value{float32(-1.5)}, Value{float32(2.5)}}},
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
		slice interface{ Values() []Aficionado }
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
		{name: "all special", in: "'\"&<>", want: "&#39;&#34;&#38;&#60;&#62;"},
		{name: "mixed", in: "a<b&c>d\"e'f", want: "a&#60;b&#38;c&#62;d&#34;e&#39;f"},
		{name: "existing entity", in: "&amp;", want: "&#38;amp;"},
		{name: "unicode", in: "こんにちは <世界>", want: "こんにちは &#60;世界&#62;"},
		{name: "other punctuation", in: "`!=+{}[]", want: "`!=+{}[]"},
		{name: "binary", in: "\x00\xff<\x80", want: "\x00\xff&#60;\x80"},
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
