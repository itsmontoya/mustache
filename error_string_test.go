package mustache

import (
	"errors"
	"testing"
)

func Test_errorString_Error(t *testing.T) {
	const invalid = ErrInvalidSyntax
	var tests = []struct {
		value errorString
		want  string
	}{
		{value: invalid, want: "invalid syntax"},
		{value: ErrForEachSet, want: "ForEach has already been called for this parser"},
		{value: ErrUnsupportedType, want: "unsupported type provided"},
	}

	for _, tt := range tests {
		if got := tt.value.Error(); got != tt.want {
			t.Errorf("Error() = %q, want %q", got, tt.want)
		}
	}
}

func Test_errorString_Fmt(t *testing.T) {
	var values = []errorString{ErrInvalidSyntax, ErrForEachSet, ErrUnsupportedType}
	for _, v := range values {
		if got := v.Fmt(); !errors.Is(got, v) {
			t.Errorf("Fmt() = %v, want the same sentinel value", got)
		}
	}

	if got := errorString("item %d").Fmt(42).Error(); got != "item 42" {
		t.Errorf("Fmt(42) = %q, want item 42", got)
	}
}
