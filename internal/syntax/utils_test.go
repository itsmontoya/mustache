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
		{name: "invalid closing brace", src: "{{/a}x}}{{/a}}", ending: "{{/a}}"},
		{name: "comment with closer", src: "{{! {{/a} }}body{{/a}}", ending: "{{/a}}"},
		{name: "nested", src: "{{#a}}x{{/a}}y{{^b}}z{{/b}}{{/outer}}", ending: "{{/outer}}"},
		{name: "period", src: "x{{/.}}", ending: "{{/.}}"},
		{name: "Go name", src: "x{{/item_2}}", ending: "{{/item_2}}"},
		{name: "dotted name", src: "x{{/a.b}}", ending: "{{/a.b}}"},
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

func Test_characterClassification(t *testing.T) {
	for i := 0; i < 256; i++ {
		b := byte(i)
		if got, want := isChar(b), strings.ContainsRune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_", rune(b)); got != want {
			t.Errorf("isChar(%q) = %t, want %t", b, got, want)
		}

		if got, want := isWhiteSpace(b), strings.ContainsRune(" \n\t", rune(b)); got != want {
			t.Errorf("isWhiteSpace(%q) = %t, want %t", b, got, want)
		}
	}
}
