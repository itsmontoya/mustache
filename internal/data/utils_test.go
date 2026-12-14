package data

import (
	"reflect"
	"testing"
)

func Test_makeKey(t *testing.T) {
	var tests = []struct {
		key  string
		want interface{}
		ok   bool
	}{
		{key: "true", want: true, ok: true},
		{key: "invalid", want: false},
		{key: "-128", want: int8(-128), ok: true},
		{key: "128", want: int8(0)},
		{key: "65535", want: uint16(65535), ok: true},
		{key: "-1", want: uint16(0)},
		{key: "1.25", want: float32(1.25), ok: true},
		{key: "invalid", want: float32(0)},
		{key: "2i", want: complex128(2i), ok: true},
		{key: "invalid", want: complex128(0)},
		{key: "unsupported", want: struct{}{}},
	}

	for _, tt := range tests {
		t.Run(tt.key, func(t *testing.T) {
			v, ok := makeKey(tt.key, reflect.TypeOf(tt.want))
			if ok != tt.ok {
				t.Fatalf("makeKey valid = %t, want %t", ok, tt.ok)
			}

			if ok && v.Interface() != tt.want {
				t.Errorf("makeKey = %v, want %v", v.Interface(), tt.want)
			}
		})
	}
}
