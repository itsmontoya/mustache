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
			tokens: []Token{{Kind: KindSection, Key: "a", Start: 6, End: 24, Template: &Template{Source: []byte("{{#a}}{{! {{/a} {{#b}}ok{{/a}}"), Tokens: []Token{{Kind: KindText, Start: 22, End: 24}}}}},
		},
		{name: "adjacent", source: "{{a}}{{b}}", tokens: []Token{{Kind: KindValue, Key: "a", Escape: true}, {Kind: KindValue, Key: "b", Escape: true}}},
		{name: "single braces", source: "a{b}c{", tokens: []Token{{Kind: KindText, Start: 0, End: 6}}},
		{
			name:   "section",
			source: "{{#show}}ok{{/show}}",
			tokens: []Token{{Kind: KindSection, Key: "show", Start: 9, End: 11, Template: &Template{Source: []byte("{{#show}}ok{{/show}}"), Tokens: []Token{{Kind: KindText, Start: 9, End: 11}}}}},
		},
		{
			name:   "inverted section",
			source: "{{^show}}no{{/show}}",
			tokens: []Token{{Kind: KindInvertedSection, Key: "show", Template: &Template{Source: []byte("{{^show}}no{{/show}}"), Tokens: []Token{{Kind: KindText, Start: 9, End: 11}}}}},
		},
		{
			name:   "dynamic partial",
			source: "{{>*dynamic}}",
			tokens: []Token{{Kind: KindPartial, Dynamic: true, Standalone: true, Key: "dynamic"}},
		},
		{
			name:   "dynamic partial whitespace",
			source: "{{> \t* \tdynamic \n}}",
			tokens: []Token{{Kind: KindPartial, Dynamic: true, Standalone: true, Key: "dynamic"}},
		},
		{
			name:   "dynamic partial dotted",
			source: "{{>*foo.bar.baz}}",
			tokens: []Token{{Kind: KindPartial, Path: true, Dynamic: true, Standalone: true, Key: "foo.bar.baz"}},
		},
		{
			name:   "dynamic partial dot",
			source: "{{>*.}}",
			tokens: []Token{{Kind: KindPartial, Path: true, Dynamic: true, Standalone: true, Key: "."}},
		},
		{
			name:   "dynamic partial double star",
			source: "{{>**dynamic}}",
			tokens: []Token{{Kind: KindPartial, Dynamic: true, Standalone: true, Key: "*dynamic"}},
		},
		{
			name:   "dynamic partial dotted star",
			source: "{{>*foo.*bar}}",
			tokens: []Token{{Kind: KindPartial, Path: true, Dynamic: true, Standalone: true, Key: "foo.*bar"}},
		},
		{
			name:   "inline block",
			source: "{{$title}}default{{/title}}",
			tokens: []Token{{Kind: KindBlock, Key: "title", Template: &Template{Source: []byte("{{$title}}default{{/title}}"), Tokens: []Token{{Kind: KindText, Start: 10, End: 17}}}}},
		},
		{
			name:   "dynamic parent",
			source: "{{<*parent}}{{$a}}hi{{/a}}{{/*parent}}",
			tokens: []Token{{
				Kind:    KindParent,
				Dynamic: true,
				Key:     "parent",
				Blocks: map[string]*Template{
					"a": {Source: []byte("{{<*parent}}{{$a}}hi{{/a}}{{/*parent}}"), Tokens: []Token{{Kind: KindText, Start: 18, End: 20}}},
				},
			}},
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

			if len(tmpl.Tokens) != 1 || tmpl.Tokens[0].Kind != KindText || string(tmpl.Source[tmpl.Tokens[0].Start:tmpl.Tokens[0].End]) != "body" {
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
		{name: "block over limit", open: "{{$x}}", depth: maxSectionDepth + 1},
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

func TestParseCustomDelimiters(t *testing.T) {
	var tests = []struct {
		name   string
		source string
		tokens []Token
	}{
		{
			name:   "pair and restore",
			source: "{{=<% %>=}}<%name%><%={{ }}=%>{{other}}",
			tokens: []Token{
				{Kind: KindValue, Key: "name", Escape: true},
				{Kind: KindValue, Key: "other", Escape: true},
			},
		},
		{
			name:   "single byte delimiters",
			source: "{{=[ ]=}}[a][&b][#c]x[/c]",
			tokens: []Token{
				{Kind: KindValue, Key: "a", Escape: true},
				{Kind: KindValue, Key: "b", Escape: false},
				{Kind: KindSection, Key: "c", Start: 20, End: 21, OpenDelim: "[", CloseDelim: "]", Template: &Template{
					Source: []byte("{{=[ ]=}}[a][&b][#c]x[/c]"),
					Tokens: []Token{{Kind: KindText, Start: 20, End: 21}},
				}},
			},
		},
		{
			name:   "triple mustache disabled under custom delimiters",
			source: "{{=<% %>=}}{{{x}}}<%name%>",
			tokens: []Token{
				{Kind: KindText, Start: 11, End: 18},
				{Kind: KindValue, Key: "name", Escape: true},
			},
		},
		{
			name:   "triple brace custom delimiters",
			source: "{{=<% %>=}}<%= {{{ }}} =%>{{{name}}}",
			tokens: []Token{
				{Kind: KindValue, Key: "name", Escape: true},
			},
		},
		{
			name:   "hyphen and question mark keys",
			source: "{{foo-bar}}{{ok?}}",
			tokens: []Token{
				{Kind: KindValue, Key: "foo-bar", Escape: true},
				{Kind: KindValue, Key: "ok?", Escape: true},
			},
		},
		{
			name:   "custom delimiters dynamic partial",
			source: "{{=<% %>=}}<%>*dynamic%>",
			tokens: []Token{
				{Kind: KindPartial, Dynamic: true, Key: "dynamic"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpl, err := Parse([]byte(tt.source), "")
			if err != nil {
				t.Fatal(err)
			}

			if !reflect.DeepEqual(tmpl.Tokens, tt.tokens) {
				t.Errorf("Parse(%q).Tokens = %#v, want %#v", tt.source, tmpl.Tokens, tt.tokens)
			}
		})
	}
}

func TestParseStandalonePartialIndent(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "item"), []byte("line\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	tmpl, err := Parse([]byte("a\n  \t{{>item}}\nb\n{{>item}}c"), dir)
	if err != nil {
		t.Fatal(err)
	}

	if len(tmpl.Tokens) != 5 {
		t.Fatalf("token count = %d, want 5: %#v", len(tmpl.Tokens), tmpl.Tokens)
	}

	if got := string(tmpl.Source[tmpl.Tokens[0].Start:tmpl.Tokens[0].End]); got != "a\n" {
		t.Errorf("first text = %q, want %q", got, "a\n")
	}

	if tmpl.Tokens[1].Kind != KindPartial || tmpl.Tokens[1].Indent != "  \t" {
		t.Errorf("standalone partial = %#v, want indent %q", tmpl.Tokens[1], "  \t")
	}

	if got := string(tmpl.Source[tmpl.Tokens[2].Start:tmpl.Tokens[2].End]); got != "b\n" {
		t.Errorf("second text = %q, want %q", got, "b\n")
	}

	if tmpl.Tokens[3].Kind != KindPartial || tmpl.Tokens[3].Indent != "" {
		t.Errorf("inline partial = %#v, want empty indent", tmpl.Tokens[3])
	}

	dyn, err := Parse([]byte("a\n  \t{{>*item}}\nb\n{{>*item}}c"), "")
	if err != nil {
		t.Fatal(err)
	}

	if len(dyn.Tokens) != 5 {
		t.Fatalf("dynamic token count = %d, want 5: %#v", len(dyn.Tokens), dyn.Tokens)
	}

	if got := string(dyn.Source[dyn.Tokens[0].Start:dyn.Tokens[0].End]); got != "a\n" {
		t.Errorf("dynamic first text = %q, want %q", got, "a\n")
	}

	if !dyn.Tokens[1].Dynamic || !dyn.Tokens[1].Standalone || dyn.Tokens[1].Indent != "  \t" || dyn.Tokens[1].Key != "item" || dyn.Tokens[1].Template != nil {
		t.Errorf("standalone dynamic partial = %#v", dyn.Tokens[1])
	}

	if dyn.Tokens[3].Dynamic != true || dyn.Tokens[3].Standalone || dyn.Tokens[3].Indent != "" || dyn.Tokens[3].Key != "item" {
		t.Errorf("inline dynamic partial = %#v", dyn.Tokens[3])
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
		{name: "empty closing section", src: "{{/}} tail"},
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
		{name: "partial empty", src: "{{>}} tail"},
		{name: "dynamic partial empty", src: "{{>*}} tail"},
		{name: "dynamic partial blank", src: "{{> * }} tail"},
		{name: "dynamic partial character", src: "{{>*a!}} tail"},
		{name: "dynamic partial after whitespace", src: "{{>*a x}} tail"},
		{name: "dynamic partial slash", src: "{{>*a/b}} tail"},
		{name: "dynamic partial closing", src: "{{>*a}x} tail"},
		{name: "delimiter empty", src: "{{=}} tail"},
		{name: "delimiter blank", src: "{{==}} tail"},
		{name: "delimiter equals only", src: "{{===}} tail"},
		{name: "delimiter single", src: "{{=a=}} tail"},
		{name: "delimiter three", src: "{{=a b c=}} tail"},
		{name: "delimiter contains equals open", src: "{{=a=b c=}} tail"},
		{name: "delimiter contains equals close", src: "{{=a b=c=}} tail"},
		{name: "delimiter trailing space", src: "{{=a b = }} tail"},
		{name: "delimiter leading space", src: "{{ =a b=}} tail"},
		{name: "delimiter unclosed", src: "{{=a b tail"},
		{name: "block empty", src: "{{$}} tail"},
		{name: "block character", src: "{{$a!}}x{{/a}} tail"},
		{name: "block missing end", src: "{{$a}}body"},
		{name: "block mismatched end", src: "{{$a}}body{{/b}}"},
		{name: "parent empty", src: "{{<}} tail"},
		{name: "parent character", src: "{{<a!}}x{{/a}} tail"},
		{name: "parent missing end", src: "{{<a}}body"},
		{name: "parent mismatched end", src: "{{<a}}body{{/b}}"},
		{name: "dynamic parent empty", src: "{{<*}}{{/*}}"},
		{name: "dynamic parent blank", src: "{{< * }}{{/*}}"},
		{name: "dynamic parent slash", src: "{{<*a/b}}{{/*a/b}}"},
		{name: "dynamic parent missing star close", src: "{{<*a}}body{{/a}}"},
		{name: "static parent unexpected star close", src: "{{<a>}}body{{/*a}}"},
		{name: "static parent unexpected star close two", src: "{{<a}}body{{/*a}}"},
		{name: "parent max depth", src: strings.Repeat("{{<p}}", maxSectionDepth+1)},
		{name: "standalone block followed by unclosed tag", src: "{{$a}}{{!unclosed"},
		{name: "standalone block followed by newline before sigil", src: "{{$a}}{{\n!c}}"},
		{name: "standalone block invalid body after multiline comment", src: "{{$a}}{{!multi\nline}}{{@}}{{/a}}"},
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
		"{{   ",
		"{{/",
		"{{/a",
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
		"{{>*",
		"{{>*dynamic",
		"{{>*a!",
		"{{>*a x",
		"{{<parent",
		"{{$a}}{{",
		"{{$a}}{{   ",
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

			tmpl, err := Parse([]byte("{{>first}}"), dir)
			if err != nil {
				t.Fatalf("Parse recursive partial failed: %v", err)
			}

			if len(tmpl.Tokens) != 1 || tmpl.Tokens[0].Kind != KindPartial || tmpl.Tokens[0].Template == nil {
				t.Fatalf("tokens = %#v, want single partial token", tmpl.Tokens)
			}

			first := tmpl.Tokens[0].Template
			switch tt.name {
			case "direct":
				if len(first.Tokens) != 1 || first.Tokens[0].Template != first {
					t.Fatalf("direct recursion did not reuse live template pointer: %#v", first.Tokens)
				}
			case "indirect":
				if len(first.Tokens) != 1 || first.Tokens[0].Template == nil || len(first.Tokens[0].Template.Tokens) != 1 {
					t.Fatalf("unexpected section tokens: %#v", first.Tokens)
				}

				other := first.Tokens[0].Template.Tokens[0].Template
				if other == nil || len(other.Tokens) != 1 || other.Tokens[0].Template != first {
					t.Fatalf("indirect recursion did not reuse live template pointer: %#v", other)
				}
			}
		})
	}
}

func TestParseWithPartials(t *testing.T) {
	t.Run("missing partial", func(t *testing.T) {
		tmpl, err := ParseWithPartials([]byte("{{>missing}}|{{>missing}}"), nil)
		if err != nil {
			t.Fatal(err)
		}

		if len(tmpl.Tokens) != 3 || tmpl.Tokens[0].Template == nil || tmpl.Tokens[2].Template != tmpl.Tokens[0].Template {
			t.Fatalf("tokens = %#v, want cached empty partial template", tmpl.Tokens)
		}

		if tmpl.Tokens[0].Template.Source != nil || tmpl.Tokens[0].Template.Tokens != nil {
			t.Fatalf("missing partial template = %#v, want empty Template", tmpl.Tokens[0].Template)
		}
	})

	t.Run("invalid syntax in recursive partial", func(t *testing.T) {
		partials := map[string][]byte{
			"first": []byte("{{>other}}"),
			"other": []byte("{{>first}}{{@}}"),
		}
		if _, err := ParseWithPartials([]byte("{{>first}}"), partials); !errors.Is(err, ErrInvalidSyntax) {
			t.Fatalf("ParseWithPartials error = %v, want ErrInvalidSyntax", err)
		}
	})

	t.Run("standalone section flags", func(t *testing.T) {
		tmpl, err := ParseWithPartials([]byte("{{#a}}\nok\n{{/a}}\n{{#b}}ok{{/b}}"), nil)
		if err != nil {
			t.Fatal(err)
		}

		if len(tmpl.Tokens) != 2 {
			t.Fatalf("token count = %d, want 2", len(tmpl.Tokens))
		}

		if !tmpl.Tokens[0].Standalone || !tmpl.Tokens[0].CloseStandalone {
			t.Errorf("first section standalone flags = (%t, %t), want (true, true)", tmpl.Tokens[0].Standalone, tmpl.Tokens[0].CloseStandalone)
		}

		if tmpl.Tokens[1].Standalone || tmpl.Tokens[1].CloseStandalone {
			t.Errorf("second section standalone flags = (%t, %t), want (false, false)", tmpl.Tokens[1].Standalone, tmpl.Tokens[1].CloseStandalone)
		}
	})

	t.Run("raw section span before standalone stripping", func(t *testing.T) {
		src := "  {{#lambda}}\n  {{x}}\n  {{/lambda}}\n"
		tmpl, err := Parse([]byte(src), "")
		if err != nil {
			t.Fatal(err)
		}

		if len(tmpl.Tokens) != 1 {
			t.Fatalf("token count = %d, want 1", len(tmpl.Tokens))
		}

		sec := tmpl.Tokens[0]
		if got := string(tmpl.Source[sec.Start:sec.End]); got != "\n  {{x}}\n  " {
			t.Errorf("raw section span = %q, want %q", got, "\n  {{x}}\n  ")
		}
	})
}

func TestParseWithDelimiters(t *testing.T) {
	t.Run("custom delimiters with partials", func(t *testing.T) {
		partials := map[string][]byte{"p": []byte("{{name}}")}
		tmpl, err := ParseWithDelimiters([]byte("|name||>p|"), "|", "|", partials, "")
		if err != nil {
			t.Fatal(err)
		}

		if len(tmpl.Tokens) != 2 || tmpl.Tokens[0].Kind != KindValue || tmpl.Tokens[1].Kind != KindPartial {
			t.Fatalf("tokens = %#v, want value and partial", tmpl.Tokens)
		}
	})

	t.Run("custom delimiters with baseDir", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "item"), []byte("{{name}}"), 0o600); err != nil {
			t.Fatal(err)
		}

		tmpl, err := ParseWithDelimiters([]byte("<%name%><%>item%>"), "<%", "%>", nil, dir)
		if err != nil {
			t.Fatal(err)
		}

		if len(tmpl.Tokens) != 2 || tmpl.Tokens[0].Kind != KindValue || tmpl.Tokens[1].Kind != KindPartial {
			t.Fatalf("tokens = %#v, want value and partial", tmpl.Tokens)
		}
	})

	t.Run("default delimiters", func(t *testing.T) {
		tmpl, err := ParseWithDelimiters([]byte("{{name}}"), "", "", nil, "")
		if err != nil {
			t.Fatal(err)
		}

		if len(tmpl.Tokens) != 1 || tmpl.Tokens[0].Key != "name" {
			t.Fatalf("tokens = %#v, want value name", tmpl.Tokens)
		}
	})

	t.Run("invalid delimiters", func(t *testing.T) {
		var tests = []struct {
			open  string
			close string
		}{
			{open: "|", close: ""},
			{open: "", close: "|"},
			{open: "=a", close: "|"},
			{open: "|", close: "a b"},
		}

		for _, tt := range tests {
			if _, err := ParseWithDelimiters([]byte("x"), tt.open, tt.close, nil, ""); !errors.Is(err, ErrInvalidSyntax) {
				t.Errorf("ParseWithDelimiters(%q, %q) = %v, want ErrInvalidSyntax", tt.open, tt.close, err)
			}
		}
	})
}

func TestParserInternalEdges(t *testing.T) {
	t.Run("standalone block followed by multiline comment", func(t *testing.T) {
		tmpl, err := Parse([]byte("{{$a}}{{!multi\nline}}{{/a}}"), "")
		if err != nil {
			t.Fatal(err)
		}

		if len(tmpl.Tokens) != 1 || tmpl.Tokens[0].Kind != KindBlock || tmpl.Tokens[0].Standalone {
			t.Fatalf("tokens = %#v, want non-standalone block", tmpl.Tokens)
		}
	})

	t.Run("buildClosedToken unsupported kind", func(t *testing.T) {
		p := newParser(nil, "")
		if _, err := p.buildClosedToken(&sectionFrame{kind: KindValue}, 0, 0, "", false); !errors.Is(err, ErrInvalidSyntax) {
			t.Fatalf("buildClosedToken = %v, want ErrInvalidSyntax", err)
		}
	})

	t.Run("buildBlockToken reparse error", func(t *testing.T) {
		p := newParser([]byte("  {{"), "")
		frame := sectionFrame{
			kind:       KindBlock,
			key:        "b",
			standalone: true,
			bodyStart:  0,
		}
		if _, err := p.buildBlockToken(&frame, Template{}, 4, "", false); !errors.Is(err, ErrInvalidSyntax) {
			t.Fatalf("buildBlockToken = %v, want ErrInvalidSyntax", err)
		}
	})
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
