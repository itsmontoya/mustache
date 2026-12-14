package mustache

import (
	"bytes"
	"strings"
	"testing"
)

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

			var out bytes.Buffer
			if err = NewEncoder(&out).Encode(tmpl, StringMap{"name": "Panda"}); err != nil {
				t.Fatal(err)
			}

			if got, want := out.String(), strings.ReplaceAll(tt.src, "{{name}}", "Panda"); got != want {
				t.Errorf("rendered %q, want %q", got, want)
			}
		})
	}
}
