package syntax

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func Test_readPartial(t *testing.T) {
	readErr := errors.New("read failed")
	closeErr := errors.New("close failed")
	var tests = []struct {
		name     string
		readErr  error
		closeErr error
	}{
		{name: "success"},
		{name: "read failure", readErr: readErr},
		{name: "close failure", closeErr: closeErr},
		{name: "both failures", readErr: readErr, closeErr: closeErr},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := partialReader{source: strings.NewReader("hello"), readErr: tt.readErr, closeErr: tt.closeErr}
			source, err := readPartial(&r, "card.mustache")
			if !r.closed {
				t.Fatal("partial reader was not closed")
			}

			if tt.readErr == nil && string(source) != "hello" {
				t.Errorf("read %q, want hello", source)
			}

			if tt.readErr != nil && !errors.Is(err, tt.readErr) {
				t.Errorf("read error was lost: %v", err)
			}

			if tt.closeErr != nil && !errors.Is(err, tt.closeErr) {
				t.Errorf("close error was lost: %v", err)
			}

			if tt.readErr == nil && tt.closeErr == nil && err != nil {
				t.Fatal(err)
			}

			if err != nil && !strings.Contains(err.Error(), "card.mustache") {
				t.Errorf("error lacks partial path: %v", err)
			}
		})
	}
}

func TestParsePartialConfinement(t *testing.T) {
	outer := t.TempDir()
	baseDir := filepath.Join(outer, "base")
	subDir := filepath.Join(baseDir, "sub")
	if err := os.MkdirAll(subDir, 0o700); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(outer, "outside.mustache"), []byte("secret"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(baseDir, "local.mustache"), []byte("local"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(subDir, "card.mustache"), []byte("card {{name}}"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := os.Symlink("../outside.mustache", filepath.Join(baseDir, "escape_rel.mustache")); err != nil {
		t.Fatal(err)
	}

	if err := os.Symlink(filepath.Join(outer, "outside.mustache"), filepath.Join(baseDir, "escape_abs.mustache")); err != nil {
		t.Fatal(err)
	}

	if err := os.Symlink(outer, filepath.Join(baseDir, "sublink")); err != nil {
		t.Fatal(err)
	}

	var tests = []struct {
		name       string
		source     string
		baseDir    string
		chdir      bool
		wantSource string
		wantErr    bool
	}{
		{name: "direct parent traversal", source: "{{>../outside.mustache}}", baseDir: baseDir, wantErr: true},
		{name: "nested parent traversal", source: "{{>sub/../../outside.mustache}}", baseDir: baseDir, wantErr: true},
		{name: "relative symlink escape", source: "{{>escape_rel.mustache}}", baseDir: baseDir, wantErr: true},
		{name: "absolute symlink escape", source: "{{>escape_abs.mustache}}", baseDir: baseDir, wantErr: true},
		{name: "symlink directory escape", source: "{{>sublink/outside.mustache}}", baseDir: baseDir, wantErr: true},
		{name: "nested symlink escape", source: "{{>sub/../escape_rel.mustache}}", baseDir: baseDir, wantErr: true},
		{name: "subdirectory partial", source: "{{>sub/card.mustache}}", baseDir: baseDir, wantSource: "card {{name}}"},
		{name: "dotted relative partial", source: "{{>./local.mustache}}", baseDir: baseDir, wantSource: "local"},
		{name: "normalized relative partial", source: "{{>sub/../local.mustache}}", baseDir: baseDir, wantSource: "local"},
		{name: "empty baseDir local partial", source: "{{>local.mustache}}", chdir: true, wantSource: "local"},
		{name: "empty baseDir subdirectory partial", source: "{{>sub/card.mustache}}", chdir: true, wantSource: "card {{name}}"},
		{name: "empty baseDir parent traversal", source: "{{>../outside.mustache}}", chdir: true, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.chdir {
				t.Chdir(baseDir)
			}

			tmpl, err := Parse([]byte(tt.source), tt.baseDir)
			if tt.wantErr {
				var pathErr *os.PathError
				if err == nil || !errors.As(err, &pathErr) || tmpl.Source != nil || tmpl.Tokens != nil {
					t.Fatalf("Parse(%q) = (%v, %v), want empty template and *os.PathError", tt.source, tmpl, err)
				}

				if !strings.Contains(err.Error(), "path escapes from parent") {
					t.Errorf("Parse(%q) error = %v, want path escapes from parent", tt.source, err)
				}

				return
			}

			if err != nil {
				t.Fatal(err)
			}

			if len(tmpl.Tokens) != 1 || tmpl.Tokens[0].Kind != KindPartial || tmpl.Tokens[0].Template == nil {
				t.Fatalf("tokens = %#v, want single partial token", tmpl.Tokens)
			}

			if got := string(tmpl.Tokens[0].Template.Source); got != tt.wantSource {
				t.Errorf("partial source = %q, want %q", got, tt.wantSource)
			}
		})
	}

	t.Run("normalized cache key reuse", func(t *testing.T) {
		tmpl, err := Parse([]byte("{{>local.mustache}}|{{>./local.mustache}}|{{>sub/../local.mustache}}"), baseDir)
		if err != nil {
			t.Fatal(err)
		}

		if len(tmpl.Tokens) != 5 {
			t.Fatalf("token count = %d, want 5", len(tmpl.Tokens))
		}

		first := tmpl.Tokens[0].Template
		if first == nil || tmpl.Tokens[2].Template != first || tmpl.Tokens[4].Template != first {
			t.Fatalf("normalized partial paths did not share cached snapshot: %#v", tmpl.Tokens)
		}
	})

	t.Run("ParsePartial confinement", func(t *testing.T) {
		tmpl, err := ParsePartial(baseDir, "sub/card.mustache")
		if err != nil {
			t.Fatal(err)
		}

		if got := string(tmpl.Source); got != "card {{name}}" {
			t.Errorf("ParsePartial source = %q, want %q", got, "card {{name}}")
		}

		var pathErr *os.PathError
		if _, err = ParsePartial(baseDir, "../outside.mustache"); err == nil || !errors.As(err, &pathErr) {
			t.Fatalf("ParsePartial traversal = %v, want *os.PathError", err)
		}

		if _, err = ParsePartial(baseDir, "escape_rel.mustache"); err == nil || !errors.As(err, &pathErr) {
			t.Fatalf("ParsePartial symlink = %v, want *os.PathError", err)
		}
	})
}
