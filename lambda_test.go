package mustache

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func Test_Lambda_Interpolation(t *testing.T) {
	type customStr string
	type customBytes []byte
	type customInt int

	lambdaErr := errors.New("lambda failed")
	num := 7
	var nilPtr *int
	var cycle interface{}
	cycle = &cycle

	var (
		nilStrFn    func() string
		nilStrErrFn func() (string, error)
		nilAnyFn    func() interface{}
		nilAnyErrFn func() (interface{}, error)
	)

	var tests = []struct {
		name    string
		src     string
		data    interface{}
		want    string
		wantErr error
	}{
		{
			name: "func string reflected",
			src:  "hello {{fn}}",
			data: struct{ Fn func() string }{Fn: func() string { return "{{name}}" }},
			want: "hello ",
		},
		{
			name: "func string with parent context",
			src:  "{{#child}}{{fn}}{{/child}}",
			data: map[string]interface{}{
				"name":  "world",
				"child": map[string]interface{}{"fn": func() string { return "{{name}}" }},
			},
			want: "world",
		},
		{
			name: "func string provider",
			src:  "{{#child}}{{fn}}{{/child}}",
			data: InterfaceMap{
				"name":  "provider",
				"child": InterfaceMap{"fn": func() string { return "{{name}}" }},
			},
			want: "provider",
		},
		{
			name: "func string empty",
			src:  "[{{fn}}]",
			data: InterfaceMap{"fn": func() string { return "" }},
			want: "[]",
		},
		{
			name: "func string nil",
			src:  "[{{fn}}]",
			data: InterfaceMap{"fn": nilStrFn},
			want: "[]",
		},
		{
			name: "func string error ok",
			src:  "{{fn}}",
			data: InterfaceMap{"fn": func() (string, error) { return "<b>{{x}}</b>", nil }, "x": "hi"},
			want: "&lt;b&gt;hi&lt;/b&gt;",
		},
		{
			name:    "func string error fails",
			src:     "{{fn}}",
			data:    InterfaceMap{"fn": func() (string, error) { return "", lambdaErr }},
			wantErr: lambdaErr,
		},
		{
			name: "func string error nil",
			src:  "[{{fn}}]",
			data: InterfaceMap{"fn": nilStrErrFn},
			want: "[]",
		},
		{
			name: "func any nil return",
			src:  "[{{fn}}]",
			data: InterfaceMap{"fn": func() interface{} { return nil }},
			want: "[]",
		},
		{
			name: "func any typed nil func",
			src:  "[{{fn}}]",
			data: InterfaceMap{"fn": nilAnyFn},
			want: "[]",
		},
		{
			name: "func any string",
			src:  "{{fn}}",
			data: InterfaceMap{"fn": func() interface{} { return "{{{x}}}" }, "x": "<tag>"},
			want: "&lt;tag&gt;",
		},
		{
			name: "func any string double escape",
			src:  "{{fn}}",
			data: InterfaceMap{"fn": func() interface{} { return "{{x}}" }, "x": "<tag>"},
			want: "&amp;lt;tag&amp;gt;",
		},
		{
			name: "func any bytes",
			src:  "{{{fn}}}",
			data: InterfaceMap{"fn": func() interface{} { return []byte("{{{x}}}") }, "x": "<tag>"},
			want: "<tag>",
		},
		{
			name: "func any scalar",
			src:  "{{fn}}",
			data: InterfaceMap{"fn": func() interface{} { return 42 }},
			want: "42",
		},
		{
			name: "func any pointer to scalar",
			src:  "{{fn}}",
			data: InterfaceMap{"fn": func() interface{} { return &num }},
			want: "7",
		},
		{
			name: "func any nil pointer",
			src:  "[{{fn}}]",
			data: InterfaceMap{"fn": func() interface{} { return nilPtr }},
			want: "[]",
		},
		{
			name: "func any named string",
			src:  "{{fn}}",
			data: InterfaceMap{"fn": func() interface{} { return customStr("{{x}}") }, "x": "ok"},
			want: "ok",
		},
		{
			name: "func any named bytes",
			src:  "{{fn}}",
			data: InterfaceMap{"fn": func() interface{} { return customBytes("{{x}}") }, "x": "ok"},
			want: "ok",
		},
		{
			name: "func any named int",
			src:  "{{fn}}",
			data: InterfaceMap{"fn": func() interface{} { return customInt(9) }},
			want: "9",
		},
		{
			name:    "func any unsupported struct",
			src:     "{{fn}}",
			data:    InterfaceMap{"fn": func() interface{} { return struct{}{} }},
			wantErr: ErrUnsupportedType,
		},
		{
			name:    "func any provider unsupported",
			src:     "{{fn}}",
			data:    InterfaceMap{"fn": func() interface{} { return StringMap{"a": "b"} }},
			wantErr: ErrUnsupportedType,
		},
		{
			name:    "func any cycle",
			src:     "{{fn}}",
			data:    InterfaceMap{"fn": func() interface{} { return cycle }},
			wantErr: ErrUnsupportedType,
		},
		{
			name: "func any error ok",
			src:  "{{fn}}",
			data: InterfaceMap{"fn": func() (interface{}, error) { return true, nil }},
			want: "true",
		},
		{
			name:    "func any error fails",
			src:     "{{fn}}",
			data:    InterfaceMap{"fn": func() (interface{}, error) { return nil, lambdaErr }},
			wantErr: lambdaErr,
		},
		{
			name: "func any error nil",
			src:  "[{{fn}}]",
			data: InterfaceMap{"fn": nilAnyErrFn},
			want: "[]",
		},
		{
			name: "pointer to lambda",
			src:  "{{fn}}",
			data: func() interface{} {
				fn := func() string { return "ptr" }
				return map[string]interface{}{"fn": &fn}
			}(),
			want: "ptr",
		},
		{
			name: "slice of lambdas",
			src:  "{{#items}}{{.}},{{/items}}",
			data: map[string]interface{}{
				"items": []func() string{
					func() string { return "a" },
					func() string { return "b" },
				},
			},
			want: "a,b,",
		},
		{
			name:    "slice of unsupported funcs",
			src:     "{{#items}}{{.}}{{/items}}",
			data:    map[string]interface{}{"items": []func(){func() {}}},
			wantErr: ErrUnsupportedType,
		},
		{
			name:    "returned invalid syntax",
			src:     "{{fn}}",
			data:    InterfaceMap{"fn": func() string { return "{{unclosed" }},
			wantErr: ErrInvalidSyntax,
		},
		{
			name:    "self recursive interpolation lambda",
			src:     "{{fn}}",
			data:    InterfaceMap{"fn": func() string { return "{{fn}}" }},
			wantErr: ErrInvalidSyntax,
		},
		{
			name:    "self recursive interpolation lambda string error",
			src:     "{{fn}}",
			data:    InterfaceMap{"fn": func() (string, error) { return "{{fn}}", nil }},
			wantErr: ErrInvalidSyntax,
		},
		{
			name:    "self recursive interpolation lambda any",
			src:     "{{fn}}",
			data:    InterfaceMap{"fn": func() interface{} { return "{{fn}}" }},
			wantErr: ErrInvalidSyntax,
		},
		{
			name:    "self recursive interpolation lambda any error",
			src:     "{{fn}}",
			data:    InterfaceMap{"fn": func() (interface{}, error) { return "{{fn}}", nil }},
			wantErr: ErrInvalidSyntax,
		},
		{
			name:    "unsupported func in reflected",
			src:     "{{fn}}",
			data:    map[string]interface{}{"fn": func() {}},
			wantErr: ErrUnsupportedType,
		},
		{
			name:    "section lambda in interpolation",
			src:     "{{fn}}",
			data:    InterfaceMap{"fn": func(s string) string { return s }},
			wantErr: ErrUnsupportedType,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpl, err := Parse([]byte(tt.src), "")
			if err != nil {
				t.Fatal(err)
			}

			var out bytes.Buffer
			err = NewEncoder(&out).Encode(tmpl, tt.data)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("Encode error = %v, want %v", err, tt.wantErr)
				}

				return
			}

			if err != nil {
				t.Fatalf("Encode unexpected error: %v", err)
			}

			if got := out.String(); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func Test_Lambda_Section(t *testing.T) {
	lambdaErr := errors.New("section lambda failed")
	var (
		nilSecFn       func(string) string
		nilSecErrFn    func(string) (string, error)
		nilRenderFn    func(string, func(string) string) string
		nilRenderErrFn func(string, func(string) (string, error)) (string, error)
	)

	var tests = []struct {
		name    string
		src     string
		data    interface{}
		want    string
		wantErr error
	}{
		{
			name: "section func string error ok",
			src:  "{{#fn}}x{{/fn}}",
			data: InterfaceMap{
				"planet": "Mars",
				"fn":     func(s string) (string, error) { return s + ":{{planet}}", nil },
			},
			want: "x:Mars",
		},
		{
			name:    "section func string error fails",
			src:     "{{#fn}}x{{/fn}}",
			data:    InterfaceMap{"fn": func(string) (string, error) { return "", lambdaErr }},
			wantErr: lambdaErr,
		},
		{
			name: "section empty return",
			src:  "a{{#fn}}x{{/fn}}b",
			data: InterfaceMap{"fn": func(string) string { return "" }},
			want: "ab",
		},
		{
			name: "section typed nil funcs",
			src:  "[{{#a}}x{{/a}}{{#b}}x{{/b}}{{#c}}x{{/c}}{{#d}}x{{/d}}]",
			data: InterfaceMap{
				"a": nilSecFn,
				"b": nilSecErrFn,
				"c": nilRenderFn,
				"d": nilRenderErrFn,
			},
			want: "[]",
		},
		{
			name: "section render callback reflected with parent",
			src:  "{{#child}}{{#fn}}<b>{{name}}-{{parent}}</b>{{/fn}}{{/child}}",
			data: map[string]interface{}{
				"parent": "root",
				"child": map[string]interface{}{
					"name": "leaf",
					"fn": func(text string, render func(string) string) string {
						return "[" + render(text) + "|" + render("") + "]"
					},
				},
			},
			want: "[<b>leaf-root</b>|]",
		},
		{
			name: "section render callback provider",
			src:  "{{=<% %>=}}<%#fn%>hello <%name%><%/fn%>",
			data: InterfaceMap{
				"name": "world",
				"fn": func(text string, render func(string) string) string {
					return strings.ToUpper(render(text))
				},
			},
			want: "HELLO WORLD",
		},
		{
			name: "section render callback propagates inner error",
			src:  "{{#fn}}{{bad}}{{/fn}}",
			data: InterfaceMap{
				"bad": struct{}{},
				"fn": func(text string, render func(string) string) string {
					return render(text) + render("ok")
				},
			},
			wantErr: ErrUnsupportedType,
		},
		{
			name: "section render callback syntax error",
			src:  "{{#fn}}{{x}}{{/fn}}",
			data: InterfaceMap{
				"fn": func(_ string, render func(string) string) string {
					return render("{{unclosed")
				},
			},
			wantErr: ErrInvalidSyntax,
		},
		{
			name: "section render error callback ok",
			src:  "{{=<% %>=}}<%#fn%><%name%><%/fn%>",
			data: map[string]interface{}{
				"name": "earth",
				"fn": func(text string, render func(string) (string, error)) (string, error) {
					out, err := render(text + "-<%name%>")
					if err != nil {
						return "", err
					}

					return "(" + out + ")", nil
				},
			},
			want: "(earth-earth)",
		},
		{
			name: "section render error callback fails",
			src:  "{{#fn}}x{{/fn}}",
			data: map[string]interface{}{
				"fn": func(string, func(string) (string, error)) (string, error) {
					return "", lambdaErr
				},
			},
			wantErr: lambdaErr,
		},
		{
			name: "section raw body before standalone stripping",
			src:  "  {{#fn}}\n  {{x}}\n  {{/fn}}\n",
			data: map[string]interface{}{
				"fn": func(text string) string {
					if text != "\n  {{x}}\n  " {
						return "bad:" + text
					}

					return "ok"
				},
			},
			want: "ok",
		},
		{
			name:    "section returned invalid syntax",
			src:     "{{#fn}}x{{/fn}}",
			data:    InterfaceMap{"fn": func(string) string { return "{{unclosed" }},
			wantErr: ErrInvalidSyntax,
		},
		{
			name:    "section self recursive func string",
			src:     "{{#fn}}x{{/fn}}",
			data:    InterfaceMap{"fn": func(string) string { return "{{#fn}}x{{/fn}}" }},
			wantErr: ErrInvalidSyntax,
		},
		{
			name:    "section self recursive func string error",
			src:     "{{#fn}}x{{/fn}}",
			data:    InterfaceMap{"fn": func(string) (string, error) { return "{{#fn}}x{{/fn}}", nil }},
			wantErr: ErrInvalidSyntax,
		},
		{
			name: "section self recursive render error callback",
			src:  "{{#fn}}x{{/fn}}",
			data: InterfaceMap{
				"fn": func(_ string, render func(string) (string, error)) (string, error) {
					return render("{{#fn}}x{{/fn}}")
				},
			},
			wantErr: ErrInvalidSyntax,
		},
		{
			name: "section self recursive render callback",
			src:  "{{#fn}}x{{/fn}}",
			data: InterfaceMap{
				"fn": func(_ string, render func(string) string) string {
					return render("{{#fn}}x{{/fn}}")
				},
			},
			wantErr: ErrInvalidSyntax,
		},
		{
			name:    "interpolation lambda in section",
			src:     "{{#fn}}x{{/fn}}",
			data:    InterfaceMap{"fn": func() string { return "nope" }},
			wantErr: ErrUnsupportedType,
		},
		{
			name:    "unsupported func in section",
			src:     "{{#fn}}x{{/fn}}",
			data:    InterfaceMap{"fn": func() {}},
			wantErr: ErrUnsupportedType,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpl, err := Parse([]byte(tt.src), "")
			if err != nil {
				t.Fatal(err)
			}

			var out bytes.Buffer
			err = NewEncoder(&out).Encode(tmpl, tt.data)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("Encode error = %v, want %v", err, tt.wantErr)
				}

				return
			}

			if err != nil {
				t.Fatalf("Encode unexpected error: %v", err)
			}

			if got := out.String(); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func Test_Lambda_InvertedSection(t *testing.T) {
	var (
		nilInterp       func() string
		nilInterpErr    func() (string, error)
		nilInterpAny    func() interface{}
		nilInterpAnyErr func() (interface{}, error)
		nilSection      func(string) string
		nilSectionErr   func(string) (string, error)
		nilRender       func(string, func(string) string) string
		nilRenderErr    func(string, func(string) (string, error)) (string, error)
	)

	var tests = []struct {
		name    string
		src     string
		data    interface{}
		want    string
		wantErr error
	}{
		{
			name: "non-nil interpolation lambda is truthy",
			src:  "<{{^fn}}hidden{{/fn}}>",
			data: InterfaceMap{"fn": func() string { return "" }},
			want: "<>",
		},
		{
			name: "non-nil section lambda is truthy",
			src:  "<{{^fn}}hidden{{/fn}}>",
			data: InterfaceMap{"fn": func(string, func(string) (string, error)) (string, error) { return "", nil }},
			want: "<>",
		},
		{
			name: "typed nil lambdas are falsy",
			src:  "<{{^a}}A{{/a}}{{^b}}B{{/b}}{{^c}}C{{/c}}{{^d}}D{{/d}}{{^e}}E{{/e}}{{^f}}F{{/f}}{{^g}}G{{/g}}{{^h}}H{{/h}}>",
			data: InterfaceMap{
				"a": nilInterp,
				"b": nilInterpErr,
				"c": nilInterpAny,
				"d": nilInterpAnyErr,
				"e": nilSection,
				"f": nilSectionErr,
				"g": nilRender,
				"h": nilRenderErr,
			},
			want: "<ABCDEFGH>",
		},
		{
			name:    "typed nil lambda body error",
			src:     "{{^a}}{{bad}}{{/a}}",
			data:    InterfaceMap{"a": nilInterp, "bad": struct{}{}},
			wantErr: ErrUnsupportedType,
		},
		{
			name:    "unsupported func in inverted section",
			src:     "{{^fn}}x{{/fn}}",
			data:    InterfaceMap{"fn": func(string) bool { return false }},
			wantErr: ErrUnsupportedType,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpl, err := Parse([]byte(tt.src), "")
			if err != nil {
				t.Fatal(err)
			}

			var out bytes.Buffer
			err = NewEncoder(&out).Encode(tmpl, tt.data)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("Encode error = %v, want %v", err, tt.wantErr)
				}

				return
			}

			if err != nil {
				t.Fatalf("Encode unexpected error: %v", err)
			}

			if got := out.String(); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func Test_Lambda_PartialsAndIndentation(t *testing.T) {
	t.Run("Parse preserves baseDir for lambda partials", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "badge"), []byte("[{{name}}]"), 0o600); err != nil {
			t.Fatal(err)
		}

		tmpl, err := Parse([]byte("{{interp}}|{{#sec}}ignored{{/sec}}"), dir)
		if err != nil {
			t.Fatal(err)
		}

		var out bytes.Buffer
		err = NewEncoder(&out).Encode(tmpl, InterfaceMap{
			"name":   "Go",
			"interp": func() string { return "{{>badge}}" },
			"sec":    func(string) string { return "{{>badge}}" },
		})
		if err != nil {
			t.Fatal(err)
		}

		if got := out.String(); got != "[Go]|[Go]" {
			t.Errorf("got %q, want %q", got, "[Go]|[Go]")
		}
	})

	t.Run("ParseWithPartials preserves partials map", func(t *testing.T) {
		partials := map[string][]byte{
			"outer": []byte("{{#sec}}body{{/sec}}\n"),
			"badge": []byte("line1\nline2"),
		}
		tmpl, err := ParseWithPartials([]byte("  {{>outer}}"), partials)
		if err != nil {
			t.Fatal(err)
		}

		var out bytes.Buffer
		err = NewEncoder(&out).Encode(tmpl, InterfaceMap{
			"sec": func(_ string, render func(string) string) string {
				return render("{{>badge}}")
			},
		})
		if err != nil {
			t.Fatal(err)
		}

		if got := out.String(); got != "  line1\n  line2\n" {
			t.Errorf("got %q, want %q", got, "  line1\n  line2\n")
		}
	})

	t.Run("ParseWithPartials nil preserves in-memory mode", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "secret"), []byte("leaked"), 0o600); err != nil {
			t.Fatal(err)
		}

		t.Chdir(dir)
		tmpl, err := ParseWithPartials([]byte("[{{fn}}]"), nil)
		if err != nil {
			t.Fatal(err)
		}

		var out bytes.Buffer
		err = NewEncoder(&out).Encode(tmpl, InterfaceMap{
			"fn": func() string { return "{{>secret}}" },
		})
		if err != nil {
			t.Fatal(err)
		}

		if got := out.String(); got != "[]" {
			t.Errorf("got %q, want %q", got, "[]")
		}
	})

	t.Run("direct render with nil template state", func(t *testing.T) {
		tmpl, err := Parse([]byte("{{fn}}"), "")
		if err != nil {
			t.Fatal(err)
		}

		var out bytes.Buffer
		err = render(&tmpl.tree, InterfaceMap{"fn": func() string { return "ok" }}, &out, tmpl.cache, nil, renderState{})
		if err != nil {
			t.Fatal(err)
		}

		if got := out.String(); got != "ok" {
			t.Errorf("got %q, want %q", got, "ok")
		}
	})
}
