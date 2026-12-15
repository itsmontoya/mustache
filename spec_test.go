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

var specSkipReasons = map[string]string{
	// TODO(milestone 1.3): dotted names must not resolve exact dotted map keys.
	"interpolation.json/Dotted Names are never single keys": "TODO(milestone 1.3): dotted names must not resolve exact dotted map keys",
	"interpolation.json/Dotted Names - No Masking":          "TODO(milestone 1.3): dotted names must not be masked by exact dotted map keys",

	// TODO(milestone 1.2): standalone comment line and newline stripping.
	"comments.json/Standalone":                       "TODO(milestone 1.2): standalone tag whitespace stripping",
	"comments.json/Indented Standalone":              "TODO(milestone 1.2): standalone tag whitespace stripping",
	"comments.json/Standalone Line Endings":          "TODO(milestone 1.2): standalone tag CRLF handling",
	"comments.json/Standalone Without Previous Line": "TODO(milestone 1.2): standalone tag whitespace stripping",
	"comments.json/Standalone Without Newline":       "TODO(milestone 1.2): standalone tag whitespace stripping",
	"comments.json/Multiline Standalone":             "TODO(milestone 1.2): standalone tag whitespace stripping",
	"comments.json/Indented Multiline Standalone":    "TODO(milestone 1.2): standalone tag whitespace stripping",

	// TODO(milestone 1.2): custom delimiter tags ({{= ... =}}).
	"delimiters.json/Pair Behavior":                    "TODO(milestone 1.2): custom delimiters",
	"delimiters.json/Special Characters":               "TODO(milestone 1.2): custom delimiters",
	"delimiters.json/Sections":                         "TODO(milestone 1.2): custom delimiters",
	"delimiters.json/Inverted Sections":                "TODO(milestone 1.2): custom delimiters",
	"delimiters.json/Partial Inheritence":              "TODO(milestone 1.2): custom delimiters",
	"delimiters.json/Post-Partial Behavior":            "TODO(milestone 1.2): custom delimiters",
	"delimiters.json/Surrounding Whitespace":           "TODO(milestone 1.2): custom delimiters",
	"delimiters.json/Outlying Whitespace (Inline)":     "TODO(milestone 1.2): custom delimiters",
	"delimiters.json/Standalone Tag":                   "TODO(milestone 1.2): custom delimiters",
	"delimiters.json/Indented Standalone Tag":          "TODO(milestone 1.2): custom delimiters",
	"delimiters.json/Standalone Line Endings":          "TODO(milestone 1.2): custom delimiters",
	"delimiters.json/Standalone Without Previous Line": "TODO(milestone 1.2): custom delimiters",
	"delimiters.json/Standalone Without Newline":       "TODO(milestone 1.2): custom delimiters",
	"delimiters.json/Pair with Padding":                "TODO(milestone 1.2): custom delimiters",

	// TODO(milestone 1.3): parent-context lookup stack for sections.
	"sections.json/Parent contexts":        "TODO(milestone 1.3): parent-context lookup stack",
	"sections.json/Variable test":          "TODO(milestone 1.3): parent-context lookup stack",
	"sections.json/List Contexts":          "TODO(milestone 1.3): parent-context lookup stack",
	"sections.json/Deeply Nested Contexts": "TODO(milestone 1.3): parent-context lookup stack",

	// TODO(milestone 1.2): standalone section tag whitespace stripping.
	"sections.json/Doubled":                          "TODO(milestone 1.2): standalone section tag whitespace stripping",
	"sections.json/Standalone Lines":                 "TODO(milestone 1.2): standalone section tag whitespace stripping",
	"sections.json/Indented Standalone Lines":        "TODO(milestone 1.2): standalone section tag whitespace stripping",
	"sections.json/Standalone Line Endings":          "TODO(milestone 1.2): standalone section tag CRLF handling",
	"sections.json/Standalone Without Previous Line": "TODO(milestone 1.2): standalone section tag whitespace stripping",
	"sections.json/Standalone Without Newline":       "TODO(milestone 1.2): standalone section tag whitespace stripping",

	// TODO(milestone 1.2): standalone inverted section tag whitespace stripping.
	"inverted.json/Doubled":                          "TODO(milestone 1.2): standalone inverted section tag whitespace stripping",
	"inverted.json/Standalone Lines":                 "TODO(milestone 1.2): standalone inverted section tag whitespace stripping",
	"inverted.json/Standalone Indented Lines":        "TODO(milestone 1.2): standalone inverted section tag whitespace stripping",
	"inverted.json/Standalone Line Endings":          "TODO(milestone 1.2): standalone inverted section tag CRLF handling",
	"inverted.json/Standalone Without Previous Line": "TODO(milestone 1.2): standalone inverted section tag whitespace stripping",
	"inverted.json/Standalone Without Newline":       "TODO(milestone 1.2): standalone inverted section tag whitespace stripping",

	// TODO(milestone 1.4): missing partials, recursive partials, and standalone partial indentation.
	"partials.json/Failed Lookup":                    "TODO(milestone 1.4): missing partials render empty string",
	"partials.json/Recursion":                        "TODO(milestone 1.4): recursive partials",
	"partials.json/Standalone Line Endings":          "TODO(milestone 1.2): standalone partial tag CRLF handling",
	"partials.json/Standalone Without Previous Line": "TODO(milestone 1.4): standalone partial indentation",
	"partials.json/Standalone Without Newline":       "TODO(milestone 1.4): standalone partial indentation",
	"partials.json/Standalone Indentation":           "TODO(milestone 1.4): standalone partial indentation",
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
			if reason, skip := specSkipReasons[name+"/"+tc.Name]; skip {
				t.Skip(reason)
			}

			baseDir := writeSpecPartials(t, tc.Partials)
			tmpl, parseErr := Parse([]byte(tc.Template), baseDir)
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

func writeSpecPartials(t *testing.T, partials map[string]string) (dir string) {
	t.Helper()
	if len(partials) == 0 {
		return ""
	}

	dir = t.TempDir()
	for name, content := range partials {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatalf("create partial dir %q: %v", name, err)
		}

		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatalf("write partial %q: %v", name, err)
		}
	}

	return dir
}
