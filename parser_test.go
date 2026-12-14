package mustache

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	var tests = []struct {
		name string
		src  string
		want string
	}{
		{name: "empty"},
		{name: "literal", src: "hello", want: "hello"},
		{name: "single braces", src: "a {b} { c", want: "a {b} { c"},
		{name: "adjacent values", src: "{{name}}{{name}}", want: "PandaPanda"},
		{name: "value whitespace", src: "{{ \t\nname \t\n}}", want: "Panda"},
		{name: "dotted key", src: "{{person.name}}", want: "Gopher"},
		{name: "unescaped whitespace", src: "{{{ \t\nhtml \t\n}}}", want: "<b>hello</b>"},
		{name: "unescaped dotted key", src: "{{{person.html}}}", want: "<i>hi</i>"},
		{name: "section", src: "{{#show}}{{name}}{{/show}}", want: "Panda"},
		{name: "section whitespace", src: "{{# \tshow \t\n}}{{name}}{{/show}}", want: "Panda"},
		{name: "inverted", src: "{{^hidden}}visible{{/hidden}}", want: "visible"},
		{name: "inverted whitespace", src: "{{^ \thidden \t\n}}visible{{/hidden}}", want: "visible"},
		{name: "nested sections", src: "{{#show}}a{{#show}}b{{/show}}{{^hidden}}c{{/hidden}}d{{/show}}", want: "abcd"},
	}

	data := InterfaceMap{"name": "Panda", "person.name": "Gopher", "html": "<b>hello</b>", "person.html": "<i>hi</i>", "show": true, "hidden": false}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := test([]byte(tt.src), data, tt.want); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestParseInvalidSyntax(t *testing.T) {
	var tests = []struct {
		name string
		src  string
	}{
		{name: "container", src: "{{!}} tail"},
		{name: "value character", src: "{{a!}} tail"},
		{name: "value after whitespace", src: "{{a x}} tail"},
		{name: "value closing", src: "{{a}x} tail"},
		{name: "unescaped start", src: "{{{!}}} tail"},
		{name: "unescaped character", src: "{{{a!}}} tail"},
		{name: "unescaped after whitespace", src: "{{{a x}}} tail"},
		{name: "unescaped second brace", src: "{{{a}x}} tail"},
		{name: "unescaped third brace", src: "{{{a}}x} tail"},
		{name: "section start", src: "{{#!}} tail"},
		{name: "section character", src: "{{#a!}}x{{/a}} tail"},
		{name: "section after whitespace", src: "{{#a x}}x{{/a}} tail"},
		{name: "section closing", src: "{{#a}x}x{{/a}} tail"},
		{name: "section missing end", src: "{{#a}}body"},
		{name: "section invalid body", src: "{{#a}}{{!}} body{{/a}} tail"},
		{name: "inverted start", src: "{{^!}} tail"},
		{name: "inverted character", src: "{{^a!}}x{{/a}} tail"},
		{name: "inverted after whitespace", src: "{{^a x}}x{{/a}} tail"},
		{name: "inverted closing", src: "{{^a}x}x{{/a}} tail"},
		{name: "inverted missing end", src: "{{^a}}body"},
		{name: "inverted invalid body", src: "{{^a}}{{!}} body{{/a}} tail"},
		{name: "partial start", src: "{{>!}} tail"},
		{name: "partial character", src: "{{>a!}} tail"},
		{name: "partial after whitespace", src: "{{>a x}} tail"},
		{name: "partial closing", src: "{{>a}x} tail"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpl, err := Parse([]byte(tt.src), "")
			if !errors.Is(err, ErrInvalidSyntax) || tmpl != nil {
				t.Errorf("Parse(%q) = (%v, %v), want (nil, ErrInvalidSyntax)", tt.src, tmpl, err)
			}
		})
	}
}

func TestParsePartial(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0o700); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(dir, "sub", "part.mustache"), []byte("Hi {{name}}"), 0o600); err != nil {
		t.Fatal(err)
	}

	var sources = []string{
		"before {{>sub/part.mustache}} after",
		"before {{> \t\nsub/part.mustache \t\n}} after",
	}

	for _, src := range sources {
		t.Run(src, func(t *testing.T) {
			tmpl, err := Parse([]byte(src), dir)
			if err != nil {
				t.Fatal(err)
			}

			var got string
			if err = tmpl.Render(StringMap{"name": "Panda"}, func(b []byte) { got = string(b) }); err != nil {
				t.Fatal(err)
			}

			if want := "before Hi Panda after"; got != want {
				t.Errorf("rendered %q, want %q", got, want)
			}
		})
	}
}

func Test_findSectionEnd(t *testing.T) {
	var tests = []struct {
		name   string
		src    string
		ending string
	}{
		{name: "empty"},
		{name: "missing", src: "body"},
		{name: "basic", src: "body{{/a}}tail", ending: "{{/a}}"},
		{name: "single brace", src: "{x{{/a}}", ending: "{{/a}}"},
		{name: "ordinary tag", src: "{{name}}{{/a}}", ending: "{{/a}}"},
		{name: "whitespace", src: "{{ \t/ \ta \t}}tail", ending: "{{ \t/ \ta \t}}"},
		{name: "invalid closing start", src: "{{/!}}{{/a}}", ending: "{{/a}}"},
		{name: "invalid closing key", src: "{{/a!}}{{/a}}", ending: "{{/a}}"},
		{name: "invalid closing whitespace", src: "{{/a x}}{{/a}}", ending: "{{/a}}"},
		{name: "nested", src: "{{#a}}x{{/a}}y{{^b}}z{{/b}}{{/outer}}", ending: "{{/outer}}"},
		{name: "period", src: "x{{/.}}", ending: "{{/.}}"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start, end := findSectionEnd([]byte(tt.src))
			var wantStart, wantEnd = -1, -1
			if tt.ending != "" {
				wantStart = strings.LastIndex(tt.src, tt.ending)
				wantEnd = wantStart + len(tt.ending) - 1
			}

			if start != wantStart || end != wantEnd {
				t.Errorf("findSectionEnd(%q) = (%d, %d), want (%d, %d)", tt.src, start, end, wantStart, wantEnd)
			}
		})
	}
}

func TestParsePartialErrors(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "invalid.mustache"), []byte("{{!}} trailing"), 0o600); err != nil {
		t.Fatal(err)
	}

	var sources = []string{
		"{{>missing.mustache}}",
		"{{>missing.mustache}} tail",
		"{{>invalid.mustache}}",
		"{{>invalid.mustache}} tail",
	}

	for _, src := range sources {
		t.Run(src, func(t *testing.T) {
			tmpl, err := Parse([]byte(src), dir)
			if !errors.Is(err, ErrInvalidSyntax) || tmpl != nil {
				t.Errorf("Parse(%q) = (%v, %v), want (nil, ErrInvalidSyntax)", src, tmpl, err)
			}
		})
	}
}

func TestParseInvalidFinalByte(t *testing.T) {
	var sources = []string{
		"{{!",
		"{{a!",
		"{{a x",
		"{{a}x",
		"{{{!",
		"{{{a!",
		"{{{a x",
		"{{{a}x",
		"{{{a}}x",
		"{{#!",
		"{{#a!",
		"{{#a x",
		"{{#a}x",
		"{{#a}}",
		"{{^!",
		"{{^a!",
		"{{^a x",
		"{{^a}x",
		"{{^a}}",
		"{{>!",
		"{{>a!",
		"{{>a x",
		"{{>a}x",
	}

	for _, src := range sources {
		t.Run(src, func(t *testing.T) {
			tmpl, err := Parse([]byte(src), "")
			if !errors.Is(err, ErrInvalidSyntax) || tmpl != nil {
				t.Errorf("Parse(%q) = (%v, %v), want (nil, ErrInvalidSyntax)", src, tmpl, err)
			}
		})
	}
}
