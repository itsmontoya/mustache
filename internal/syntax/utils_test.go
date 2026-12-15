package syntax

import (
	"strings"
	"testing"
)

func benchmarkParse(b *testing.B, source []byte, baseDir string) {
	var err error
	if parsedTemplate, err = Parse(source, baseDir); err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	b.SetBytes(int64(len(source)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if parsedTemplate, err = Parse(source, baseDir); err != nil {
			b.Fatal(err)
		}
	}
}

func Test_parseDelimiters(t *testing.T) {
	var tests = []struct {
		name      string
		raw       string
		wantOpen  string
		wantClose string
		wantOK    bool
	}{
		{name: "empty", raw: ""},
		{name: "whitespace only", raw: " \t\r\n "},
		{name: "single token", raw: "<%"},
		{name: "three tokens", raw: "a b c"},
		{name: "equals in open", raw: "a=b c"},
		{name: "equals in close", raw: "a b=c"},
		{name: "pair", raw: "<% %>", wantOpen: "<%", wantClose: "%>", wantOK: true},
		{name: "padded", raw: " \t@   @\r\n ", wantOpen: "@", wantClose: "@", wantOK: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			openDelim, closeDelim, ok := parseDelimiters([]byte(tt.raw))
			if ok != tt.wantOK || string(openDelim) != tt.wantOpen || string(closeDelim) != tt.wantClose {
				t.Errorf("parseDelimiters(%q) = (%q, %q, %t), want (%q, %q, %t)", tt.raw, openDelim, closeDelim, ok, tt.wantOpen, tt.wantClose, tt.wantOK)
			}
		})
	}
}

func Test_characterClassification(t *testing.T) {
	for i := 0; i < 256; i++ {
		b := byte(i)
		if got, want := isChar(b), strings.ContainsRune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_", rune(b)); got != want {
			t.Errorf("isChar(%q) = %t, want %t", b, got, want)
		}

		if got, want := isTagWhitespace(b), strings.ContainsRune(" \t\n\r", rune(b)); got != want {
			t.Errorf("isTagWhitespace(%q) = %t, want %t", b, got, want)
		}
	}
}

func Test_commonWhitespacePrefix(t *testing.T) {
	var tests = []struct {
		name string
		a    string
		b    string
		want string
	}{
		{name: "b shorter than a", a: "    ", b: "  ", want: "  "},
		{name: "mismatch space vs tab", a: " \t", b: "  ", want: " "},
		{name: "equal", a: "\t ", b: "\t ", want: "\t "},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := string(commonWhitespacePrefix([]byte(tt.a), []byte(tt.b))); got != tt.want {
				t.Errorf("commonWhitespacePrefix(%q, %q) = %q, want %q", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

func Test_stripBlockIndentation(t *testing.T) {
	var tests = []struct {
		name   string
		src    string
		indent string
		want   string
	}{
		{name: "empty indent", src: "  hello\n", indent: "", want: "  hello\n"},
		{name: "multiline with trailing newline", src: "  one\n  two\n", indent: "  ", want: "one\ntwo\n"},
		{name: "no trailing newline", src: "  one\n  two", indent: "  ", want: "one\ntwo"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := string(stripBlockIndentation([]byte(tt.src), tt.indent)); got != tt.want {
				t.Errorf("stripBlockIndentation(%q, %q) = %q, want %q", tt.src, tt.indent, got, tt.want)
			}
		})
	}
}
