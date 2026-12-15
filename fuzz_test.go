package mustache

import (
	"bytes"
	"testing"
)

func FuzzParse(f *testing.F) {
	for _, seed := range fuzzSeedCorpus() {
		f.Add([]byte(seed))
	}

	emptyDir := f.TempDir()
	f.Fuzz(func(t *testing.T, src []byte) {
		_, _ = Parse(src, emptyDir)
	})
}

func FuzzEncode(f *testing.F) {
	type fuzzFixture struct {
		Name string
		A    bool
		B    []string
	}

	for _, seed := range fuzzSeedCorpus() {
		f.Add([]byte(seed))
	}

	emptyDir := f.TempDir()
	fixtures := []any{
		nil,
		map[string]any{
			"a":    true,
			"b":    []string{"<x>", "y"},
			"name": "Gopher",
		},
		fuzzFixture{
			Name: "Gopher",
			A:    true,
			B:    []string{"<x>", "y"},
		},
	}

	f.Fuzz(func(t *testing.T, src []byte) {
		tmpl, err := Parse(src, emptyDir)
		if err != nil {
			return
		}

		var out bytes.Buffer
		enc := NewEncoder(&out)
		for _, fixture := range fixtures {
			out.Reset()
			if err = enc.Encode(tmpl, fixture); err != nil && out.Len() != 0 {
				t.Fatalf("Encode(%q) wrote %d bytes on error %v", src, out.Len(), err)
			}
		}
	})
}

func fuzzSeedCorpus() (out []string) {
	return []string{
		"",
		"hello literal",
		"{{name}}",
		"{{{html}}}",
		"{{.}}",
		"{{{.}}}",
		"{{#a}}{{#b}}{{.}}{{/b}}{{/a}}",
		"{{^a}}x{{/a}}",
		"{{",
		"{{{",
		"{{#a}}",
		"{{/a}}",
		"{{a.b.c}}",
		"{{>partial}}",
		"{{#a}}{{name}}{{/a}}",
		"{{#b}}{{.}}{{/b}}",
		"{{#A}}{{Name}}{{/A}}",
		"{{!}}",
	}
}
