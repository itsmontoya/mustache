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
		"~lambdas.json",
		"~dynamic-names.json",
		"~inheritance.json",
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
			switch name {
			case "~dynamic-names.json":
				t.Skip("TODO(milestone 2.2): ~dynamic-names not yet implemented")
			case "~inheritance.json":
				t.Skip("TODO(milestone 2.3): ~inheritance not yet implemented")
			case "~lambdas.json":
				resolveSpecLambdas(t, tc.Name, tc.Data)
			}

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

func resolveSpecLambdas(t *testing.T, testName string, data interface{}) {
	t.Helper()

	m, ok := data.(map[string]interface{})
	if !ok {
		return
	}

	raw, ok := m["lambda"].(map[string]interface{})
	if !ok || raw["__tag__"] != "code" {
		return
	}

	m["lambda"] = specLambda(t, testName)
}

func specLambda(t *testing.T, name string) (fn interface{}) {
	t.Helper()

	switch name {
	case "Interpolation":
		return func() string { return "world" }
	case "Interpolation - Expansion":
		return func() string { return "{{planet}}" }
	case "Interpolation - Alternate Delimiters":
		return func() string { return "|planet| => {{planet}}" }
	case "Interpolation - Multiple Calls":
		g := 0
		return func() interface{} {
			g++
			return g
		}
	case "Escaping":
		return func() string { return ">" }
	case "Section":
		return func(text string) string {
			if text == "{{x}}" {
				return "yes"
			}

			return "no"
		}
	case "Section - Expansion":
		return func(text string) string { return text + "{{planet}}" + text }
	case "Section - Alternate Delimiters":
		return func(text string) string { return text + "{{planet}} => |planet|" + text }
	case "Section - Multiple Calls":
		return func(text string) string { return "__" + text + "__" }
	case "Inverted Section":
		return func(text string) string { return "" }
	default:
		t.Fatalf("unhandled lambda spec test %q", name)
		return nil
	}
}

func specPartials(partials map[string]string) (out map[string][]byte) {
	out = make(map[string][]byte, len(partials))
	for name, content := range partials {
		out[name] = []byte(content)
	}

	return out
}
