package syntax

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

var parsedTemplate Template

func TestParse(t *testing.T) {
	var tests = []struct {
		name   string
		source string
		tokens []Token
	}{
		{name: "empty"},
		{name: "literal", source: "hello", tokens: []Token{{Kind: KindText, Start: 0, End: 5}}},
		{name: "dotted", source: "{{person.name}}", tokens: []Token{{Kind: KindValue, Key: "person.name", Escape: true, Path: true}}},
		{name: "current", source: "{{.}}", tokens: []Token{{Kind: KindValue, Key: ".", Escape: true, Path: true}}},
		{name: "unescaped current", source: "{{{.}}}", tokens: []Token{{Kind: KindValue, Key: ".", Escape: false, Path: true}}},
		{name: "escaped", source: "{{name}}", tokens: []Token{{Kind: KindValue, Key: "name", Escape: true}}},
		{name: "unescaped", source: "{{{html}}}", tokens: []Token{{Kind: KindValue, Key: "html"}}},
		{name: "ampersand", source: "{{&html}}", tokens: []Token{{Kind: KindValue, Key: "html"}}},
		{name: "ampersand whitespace", source: "{{& \t\nhtml \t\n}}", tokens: []Token{{Kind: KindValue, Key: "html"}}},
		{name: "ampersand current", source: "{{&.}}", tokens: []Token{{Kind: KindValue, Key: ".", Path: true}}},
		{name: "ampersand dotted", source: "{{&a.b}}", tokens: []Token{{Kind: KindValue, Key: "a.b", Path: true}}},
		{name: "comment empty", source: "{{!}}"},
		{name: "comment inline", source: "a{{! ignore } me }}b", tokens: []Token{{Kind: KindText, Start: 0, End: 1}, {Kind: KindText, Start: 19, End: 20}}},
		{name: "comment multiline", source: "a{{!\nline 1\nline 2\n}}b", tokens: []Token{{Kind: KindText, Start: 0, End: 1}, {Kind: KindText, Start: 21, End: 22}}},
		{
			name:   "comment inside section",
			source: "{{#a}}{{! {{/a} {{#b}}ok{{/a}}",
			tokens: []Token{{Kind: KindSection, Key: "a", Template: &Template{Source: []byte("{{! {{/a} {{#b}}ok"), Tokens: []Token{{Kind: KindText, Start: 16, End: 18}}}}},
		},
		{name: "adjacent", source: "{{a}}{{b}}", tokens: []Token{{Kind: KindValue, Key: "a", Escape: true}, {Kind: KindValue, Key: "b", Escape: true}}},
		{name: "single braces", source: "a{b}c{", tokens: []Token{{Kind: KindText, Start: 0, End: 6}}},
		{
			name:   "section",
			source: "{{#show}}ok{{/show}}",
			tokens: []Token{{Kind: KindSection, Key: "show", Template: &Template{Source: []byte("ok"), Tokens: []Token{{Kind: KindText, Start: 0, End: 2}}}}},
		},
		{
			name:   "inverted section",
			source: "{{^show}}no{{/show}}",
			tokens: []Token{{Kind: KindInvertedSection, Key: "show", Template: &Template{Source: []byte("no"), Tokens: []Token{{Kind: KindText, Start: 0, End: 2}}}}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpl, err := Parse([]byte(tt.source), "")
			if err != nil {
				t.Fatal(err)
			}

			if string(tmpl.Source) != tt.source || !reflect.DeepEqual(tmpl.Tokens, tt.tokens) {
				t.Errorf("Parse(%q) = %#v, want tokens %#v", tt.source, tmpl, tt.tokens)
			}
		})
	}
}

func TestParseKeys(t *testing.T) {
	long := strings.Repeat("key", 128)
	source := "{{ first \t}}{{{" + long + "\n}}}{{ third.name }}"
	tmpl, err := Parse([]byte(source), "")
	if err != nil {
		t.Fatal(err)
	}

	var keys []string
	for i := range tmpl.Tokens {
		if tmpl.Tokens[i].Kind == KindValue {
			keys = append(keys, tmpl.Tokens[i].Key)
		}
	}

	if want := []string{"first", long, "third.name"}; !reflect.DeepEqual(keys, want) {
		t.Errorf("keys = %q, want %q", keys, want)
	}
}

func TestParseNestedSections(t *testing.T) {
	for _, depth := range []int{1, 16, 128, 512, maxSectionDepth} {
		t.Run(strconv.Itoa(depth), func(t *testing.T) {
			source := strings.Repeat("{{#x}}", depth) + "body" + strings.Repeat("{{/x}}", depth)
			tmpl, err := Parse([]byte(source), "")
			if err != nil {
				t.Fatal(err)
			}

			for i := 0; i < depth; i++ {
				if len(tmpl.Tokens) != 1 {
					t.Fatalf("level %d has %d tokens, want one", i, len(tmpl.Tokens))
				}

				section := tmpl.Tokens[0]
				if section.Kind != KindSection || section.Key != "x" {
					t.Fatalf("level %d token = %#v, want section x", i, tmpl.Tokens[0])
				}

				tmpl = *section.Template
			}

			if string(tmpl.Source) != "body" || !reflect.DeepEqual(tmpl.Tokens, []Token{{Kind: KindText, Start: 0, End: 4}}) {
				t.Errorf("innermost template = %#v, want literal body", tmpl)
			}
		})
	}
}

func TestParseMaxSectionDepth(t *testing.T) {
	var tests = []struct {
		name  string
		open  string
		depth int
		valid bool
	}{
		{name: "section at limit", open: "{{#x}}", depth: maxSectionDepth, valid: true},
		{name: "section over limit", open: "{{#x}}", depth: maxSectionDepth + 1},
		{name: "inverted over limit", open: "{{^x}}", depth: maxSectionDepth + 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := strings.Repeat(tt.open, tt.depth) + "body" + strings.Repeat("{{/x}}", tt.depth)
			tmpl, err := Parse([]byte(source), "")
			if tt.valid {
				if err != nil {
					t.Fatalf("Parse depth %d unexpected error: %v", tt.depth, err)
				}

				return
			}

			if !errors.Is(err, ErrInvalidSyntax) || (tmpl.Source != nil || tmpl.Tokens != nil) {
				t.Errorf("Parse depth %d = (%v, %v), want empty template and ErrInvalidSyntax", tt.depth, tmpl, err)
			}
		})
	}
}

func Test_parser_sectionEndFallback(t *testing.T) {
	var tests = []struct {
		name  string
		src   string
		index int
		start int
		end   int
	}{
		{name: "body", src: "body{{/outer}}tail", start: 4, end: 13},
		{name: "body after prefix", src: "prefix:body{{/outer}}tail", index: 7, start: 11, end: 20},
		{name: "nested body", src: "prefix:{{#inner}}x{{/inner}}body{{/outer}}tail", index: 7, start: 32, end: 41},
		{name: "missing closing tag", src: "prefix:body", index: 7, start: -1, end: -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Body-only source has no indexed opening tag for its outer section.
			p := newParser([]byte(tt.src), "")
			p.index = tt.index
			start, end := p.sectionEnd()
			if start != tt.start || end != tt.end {
				t.Errorf("section end = (%d, %d), want (%d, %d)", start, end, tt.start, tt.end)
			}
		})
	}
}

func TestParseInvalidSyntax(t *testing.T) {
	var tests = []struct {
		name string
		src  string
	}{
		{name: "container", src: "{{@}} tail"},
		{name: "value character", src: "{{a!}} tail"},
		{name: "value after whitespace", src: "{{a x}} tail"},
		{name: "value closing", src: "{{a}x} tail"},
		{name: "ampersand empty", src: "{{&}} tail"},
		{name: "ampersand character", src: "{{&a!}} tail"},
		{name: "ampersand after whitespace", src: "{{&a x}} tail"},
		{name: "ampersand closing", src: "{{&a}x} tail"},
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
		{name: "section mismatched end", src: "{{#a}}body{{/b}}"},
		{name: "section nested mismatched end", src: "{{#a}}{{#b}}x{{/a}}{{/b}}"},
		{name: "section inner mismatched end", src: "{{#a}}x{{/b}}{{/a}}"},
		{name: "extra closing section", src: "{{#a}}body{{/a}}{{/extra}}"},
		{name: "section invalid body", src: "{{#a}}{{@}} body{{/a}} tail"},
		{name: "inverted start", src: "{{^!}} tail"},
		{name: "inverted character", src: "{{^a!}}x{{/a}} tail"},
		{name: "inverted after whitespace", src: "{{^a x}}x{{/a}} tail"},
		{name: "inverted closing", src: "{{^a}x}x{{/a}} tail"},
		{name: "inverted missing end", src: "{{^a}}body"},
		{name: "inverted mismatched end", src: "{{^a}}body{{/b}}"},
		{name: "inverted invalid body", src: "{{^a}}{{@}} body{{/a}} tail"},
		{name: "partial start", src: "{{>!}} tail"},
		{name: "partial character", src: "{{>a!}} tail"},
		{name: "partial after whitespace", src: "{{>a x}} tail"},
		{name: "partial closing", src: "{{>a}x} tail"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpl, err := Parse([]byte(tt.src), "")
			if !errors.Is(err, ErrInvalidSyntax) || (tmpl.Source != nil || tmpl.Tokens != nil) {
				t.Errorf("Parse(%q) = (%v, %v), want an empty template and ErrInvalidSyntax", tt.src, tmpl, err)
			}
		})
	}
}

func TestParseInvalidFinalByte(t *testing.T) {
	var sources = []string{
		"{{!",
		"{{! unclosed",
		"{{! unclosed}",
		"{{&",
		"{{&a",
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
			if !errors.Is(err, ErrInvalidSyntax) || (tmpl.Source != nil || tmpl.Tokens != nil) {
				t.Errorf("Parse(%q) = (%v, %v), want an empty template and ErrInvalidSyntax", src, tmpl, err)
			}
		})
	}
}

func TestParsePartialSnapshots(t *testing.T) {
	dir := t.TempDir()
	name := filepath.Join(dir, "card.mustache")
	var (
		parsed  []Template
		sources = []string{"first {{name}}", "second {{name}}"}
	)

	for _, source := range sources {
		if err := os.WriteFile(name, []byte(source), 0o600); err != nil {
			t.Fatal(err)
		}

		tmpl, err := Parse([]byte("{{>card.mustache}}"), dir)
		if err != nil {
			t.Fatal(err)
		}

		parsed = append(parsed, tmpl)
	}

	for i, tmpl := range parsed {
		if len(tmpl.Tokens) != 1 {
			t.Fatalf("partial parsed into %d tokens, want one", len(tmpl.Tokens))
		}

		partial := tmpl.Tokens[0]
		if partial.Kind != KindPartial || partial.Template == nil {
			t.Fatalf("partial token = %#v, want a partial with a child template", tmpl.Tokens[0])
		}

		if got := string(partial.Template.Source); got != sources[i] {
			t.Errorf("partial snapshot = %q, want %q", got, sources[i])
		}
	}
}

func TestParsePartialCycles(t *testing.T) {
	var tests = []struct {
		name  string
		first string
		other string
	}{
		{name: "direct", first: "{{>first}}"},
		{name: "indirect", first: "{{#x}}{{>other}}{{/x}}", other: "{{>first}}"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			for name, source := range map[string]string{"first": tt.first, "other": tt.other} {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(source), 0o600); err != nil {
					t.Fatal(err)
				}
			}

			if _, err := Parse([]byte("{{>first}}"), dir); !errors.Is(err, ErrInvalidSyntax) {
				t.Errorf("Parse = %v, want invalid syntax for recursive inclusion", err)
			}
		})
	}
}

func BenchmarkParseLiteral(b *testing.B) {
	for _, size := range []int{64, 4096, 65536} {
		b.Run(strconv.Itoa(size), func(b *testing.B) {
			benchmarkParse(b, []byte(strings.Repeat("a", size)), "")
		})
	}
}

func BenchmarkParseNested(b *testing.B) {
	for _, depth := range []int{1, 16, 64, 128} {
		b.Run(strconv.Itoa(depth), func(b *testing.B) {
			source := strings.Repeat("{{#x}}", depth) + strings.Repeat("a", 4096) + strings.Repeat("{{/x}}", depth)
			benchmarkParse(b, []byte(source), "")
		})
	}
}

func BenchmarkParsePartials(b *testing.B) {
	dir := b.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "card"), []byte("<p>{{Name}}</p>"), 0o600); err != nil {
		b.Fatal(err)
	}

	for _, count := range []int{1, 16, 64} {
		b.Run(strconv.Itoa(count), func(b *testing.B) {
			benchmarkParse(b, []byte(strings.Repeat("{{>card}}", count)), dir)
		})
	}
}
