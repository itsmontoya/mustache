package mustache

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

type specFile struct {
	Tests []specCase `json:"tests"`
}

type specCase struct {
	Name     string            `json:"name"`
	Desc     string            `json:"desc"`
	Data     interface{}       `json:"data"`
	Partials map[string]string `json:"partials"`
	Template string            `json:"template"`
	Expected string            `json:"expected"`
}

func TestMustacheSpec(t *testing.T) {
	var files = []string{
		"interpolation.json",
		"comments.json",
		"delimiters.json",
		"sections.json",
		"inverted.json",
		"partials.json",
	}

	for _, name := range files {
		t.Run(name, func(t *testing.T) {
			runSpecFile(t, name)
		})
	}
}

func runSpecFile(t *testing.T, name string) {
	t.Helper()

	raw, err := os.ReadFile(filepath.Join("testdata", "spec", name))
	if err != nil {
		t.Fatalf("read spec %q: %v", name, err)
	}

	var spec specFile
	if err = json.Unmarshal(raw, &spec); err != nil {
		t.Fatalf("unmarshal spec %q: %v", name, err)
	}

	for _, tc := range spec.Tests {
		t.Run(tc.Name, func(t *testing.T) {
			var (
				tmpl     *Template
				parseErr error
			)

			switch {
			case tc.Partials != nil || name == "partials.json":
				tmpl, parseErr = ParseWithPartials([]byte(tc.Template), specPartials(tc.Partials))
			default:
				tmpl, parseErr = Parse([]byte(tc.Template), "")
			}

			if parseErr != nil {
				t.Fatalf("%s: Parse(%q) failed: %v", tc.Desc, tc.Template, parseErr)
			}

			var out bytes.Buffer
			if encodeErr := NewEncoder(&out).Encode(tmpl, tc.Data); encodeErr != nil {
				t.Fatalf("%s: Encode failed: %v", tc.Desc, encodeErr)
			}

			if got := out.String(); got != tc.Expected {
				t.Errorf("%s:\ntemplate: %q\ngot:      %q\nwant:     %q", tc.Desc, tc.Template, got, tc.Expected)
			}
		})
	}
}

func specPartials(partials map[string]string) (out map[string][]byte) {
	out = make(map[string][]byte, len(partials))
	for name, content := range partials {
		out[name] = []byte(content)
	}

	return out
}
