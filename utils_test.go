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

func Test_getAficionado(t *testing.T) {
	parent := StringMap{"name": "parent"}
	var tests = []struct {
		name    string
		value   interface{}
		want    Aficionado
		ok      bool
		invalid bool
	}{
		{name: "aficionado", value: parent, want: parent, ok: true},
		{name: "true", value: true, want: parent, ok: true},
		{name: "false", value: false, ok: true},
		{name: "strings", value: map[string]string{"a": "b"}, want: StringMap{"a": "b"}, ok: true},
		{name: "interfaces", value: map[string]interface{}{"a": 2}, want: InterfaceMap{"a": 2}, ok: true},
		{name: "bytes", value: map[string][]byte{"a": []byte("b")}, want: BytesMap{"a": []byte("b")}, ok: true},
		{name: "nil"},
		{name: "unsupported", value: 42, invalid: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a, ok, invalid := getAficionado(parent, tt.value)
			if !reflect.DeepEqual(a, tt.want) || ok != tt.ok || invalid != tt.invalid {
				t.Errorf("getAficionado = (%#v, %t, %t), want (%#v, %t, %t)", a, ok, invalid, tt.want, tt.ok, tt.invalid)
			}
		})
	}
}

func Test_getSection(t *testing.T) {
	parent := StringMap{"name": "parent"}
	var tests = []struct {
		name    string
		value   interface{}
		want    interface{}
		ok      bool
		invalid bool
	}{
		{name: "nil"},
		{name: "aficionado", value: parent, want: parent, ok: true},
		{name: "aficionados", value: []Aficionado{parent}, want: []Aficionado{parent}, ok: true},
		{name: "interfaces", value: []interface{}{map[string]string{"a": "b"}, true, false}, want: []Aficionado{StringMap{"a": "b"}, parent, nil}, ok: true},
		{name: "empty interfaces", value: []interface{}{}, want: []Aficionado{}, ok: true},
		{name: "nil element", value: []interface{}{nil}},
		{name: "invalid element", value: []interface{}{parent, 1}, invalid: true},
		{name: "bytes", value: []byte{0, 255}, want: []Aficionado{Value{uint8(0)}, Value{uint8(255)}}, ok: true},
		{name: "strings", value: []string{"a", "b"}, want: []Aficionado{Value{"a"}, Value{"b"}}, ok: true},
		{name: "int64s", value: []int64{-1, 2}, want: []Aficionado{Value{int64(-1)}, Value{int64(2)}}, ok: true},
		{name: "int32s", value: []int32{-1, 2}, want: []Aficionado{Value{int32(-1)}, Value{int32(2)}}, ok: true},
		{name: "ints", value: []int{-1, 2}, want: []Aficionado{Value{-1}, Value{2}}, ok: true},
		{name: "float64s", value: []float64{-1.5, 2.5}, want: []Aficionado{Value{float64(-1.5)}, Value{float64(2.5)}}, ok: true},
		{name: "float32s", value: []float32{-1.5, 2.5}, want: []Aficionado{Value{float32(-1.5)}, Value{float32(2.5)}}, ok: true},
		{name: "unsupported", value: 42, invalid: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, ok, invalid := getSection(parent, tt.value)
			if !reflect.DeepEqual(s, tt.want) || ok != tt.ok || invalid != tt.invalid {
				t.Errorf("getSection = (%#v, %t, %t), want (%#v, %t, %t)", s, ok, invalid, tt.want, tt.ok, tt.invalid)
			}
		})
	}
}

func Test_getInvertedSection(t *testing.T) {
	parent := StringMap{"name": "parent"}
	var tests = []struct {
		name  string
		empty interface{}
		full  interface{}
	}{
		{name: "bool", empty: false, full: true},
		{name: "string", empty: "", full: "hello"},
		{name: "string map", empty: map[string]string{}, full: map[string]string{"a": "b"}},
		{name: "interface map", empty: map[string]interface{}{}, full: map[string]interface{}{"a": 1}},
		{name: "byte map", empty: map[string][]byte{}, full: map[string][]byte{"a": nil}},
		{name: "strings", empty: []string(nil), full: []string{"a"}},
		{name: "int64s", empty: []int64{}, full: []int64{1}},
		{name: "int32s", empty: []int32{}, full: []int32{1}},
		{name: "ints", empty: []int{}, full: []int{1}},
		{name: "float64s", empty: []float64{}, full: []float64{1}},
		{name: "float32s", empty: []float32{}, full: []float32{1}},
		{name: "bytes", empty: []byte(nil), full: []byte{1}},
		{name: "interfaces", empty: []interface{}{}, full: []interface{}{parent}},
		{name: "aficionados", empty: []Aficionado(nil), full: []Aficionado{parent}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, ok, invalid := getInvertedSection(parent, tt.empty)
			if !reflect.DeepEqual(s, parent) || !ok || invalid {
				t.Errorf("empty: got (%#v, %t, %t), want parent and (true, false)", s, ok, invalid)
			}

			s, ok, invalid = getInvertedSection(parent, tt.full)
			if s != nil || ok || invalid {
				t.Errorf("nonempty: got (%#v, %t, %t), want (nil, false, false)", s, ok, invalid)
			}
		})
	}

	s, ok, invalid := getInvertedSection(parent, nil)
	if s != nil || !ok || invalid {
		t.Errorf("nil: got (%#v, %t, %t), want (nil, true, false)", s, ok, invalid)
	}

	s, ok, invalid = getInvertedSection(parent, parent)
	if s != nil || ok || invalid {
		t.Errorf("aficionado: got (%#v, %t, %t), want (nil, false, false)", s, ok, invalid)
	}

	s, ok, invalid = getInvertedSection(parent, 42)
	if s != nil || ok || !invalid {
		t.Errorf("unsupported: got (%#v, %t, %t), want (nil, false, true)", s, ok, invalid)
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
