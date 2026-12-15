// Package syntax parses Mustache source independently of data rendering.
package syntax

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// ErrInvalidSyntax reports an invalid template.
var ErrInvalidSyntax = errors.New("invalid syntax")

// Parse builds a template while retaining source for literal token ranges.
func Parse(source []byte, baseDir string) (out Template, err error) {
	return parseWith(newParser(source, baseDir), source)
}

// ParseWithPartials builds a template using an in-memory map of partial templates.
func ParseWithPartials(source []byte, partials map[string][]byte) (out Template, err error) {
	return parseWith(newParserWithPartials(source, partials), source)
}

// ParseWithDelimiters builds a template using custom initial delimiters and partial settings.
func ParseWithDelimiters(source []byte, openDelim, closeDelim string, partials map[string][]byte, baseDir string) (out Template, err error) {
	if (openDelim == "") != (closeDelim == "") {
		return out, ErrInvalidSyntax
	}

	if openDelim != "" && (!validDelim(openDelim) || !validDelim(closeDelim)) {
		return out, ErrInvalidSyntax
	}

	return parseWith(newParserWithDelimiters(source, openDelim, closeDelim, partials, baseDir), source)
}

// ParsePartial loads and parses a single partial file confined to baseDir.
func ParsePartial(baseDir, key string) (out Template, err error) {
	var source []byte
	if source, err = loadPartial(baseDir, key); err != nil {
		return out, err
	}

	return Parse(source, baseDir)
}

func parseWith(p *parser, source []byte) (out Template, err error) {
	if err = p.parse(); err != nil {
		return out, err
	}

	return makeTemplate(source, p.tokens), nil
}

func indexDelim(src, delim []byte) (idx int) {
	if len(delim) == 1 {
		return bytes.IndexByte(src, delim[0])
	}

	return bytes.Index(src, delim)
}

func parseDelimiters(raw []byte) (openDelim, closeDelim []byte, ok bool) {
	trimmed := trimTagWhitespace(raw)
	if len(trimmed) == 0 {
		return nil, nil, false
	}

	i := 0
	for i < len(trimmed) && !isTagWhitespace(trimmed[i]) {
		if trimmed[i] == '=' {
			return nil, nil, false
		}

		i++
	}

	if i == len(trimmed) {
		return nil, nil, false
	}

	openDelim = trimmed[:i]
	j := skipTagWhitespace(trimmed, i)
	k := j
	for k < len(trimmed) && !isTagWhitespace(trimmed[k]) {
		if trimmed[k] == '=' {
			return nil, nil, false
		}

		k++
	}

	if k != len(trimmed) || j == k {
		return nil, nil, false
	}

	closeDelim = trimmed[j:k]
	return openDelim, closeDelim, true
}

func parseTagKey(raw []byte, allowSlash, allowStar bool) (key string, ok bool) {
	trimmed := trimTagWhitespace(raw)
	if len(trimmed) == 0 {
		return "", false
	}

	for i := 0; i < len(trimmed); i++ {
		if !isKeyChar(trimmed[i], allowSlash && i > 0, allowStar) {
			return "", false
		}
	}

	return string(trimmed), true
}

func standaloneLineEnd(source []byte, tagEnd int) (nextPos int, newline string, ok bool) {
	afterWS := skipHorizontalWhitespace(source, tagEnd)
	if afterWS == len(source) {
		return afterWS, "", true
	}

	switch source[afterWS] {
	case '\n':
		return afterWS + 1, "\n", true
	case '\r':
		if afterWS+1 < len(source) && source[afterWS+1] == '\n' {
			return afterWS + 2, "\r\n", true
		}
	}

	return 0, "", false
}

func isTripleMustacheAt(source, openDelim, closeDelim []byte, tagStart int) (ok bool) {
	return len(openDelim) == 2 && openDelim[0] == '{' && openDelim[1] == '{' &&
		len(closeDelim) == 2 && closeDelim[0] == '}' && closeDelim[1] == '}' &&
		tagStart+2 < len(source) && source[tagStart+2] == '{'
}

func blockIndentation(src []byte) (indent string, hasContent bool) {
	if len(src) == 0 {
		return "", false
	}

	var (
		prefix []byte
		set    bool
	)

	for i := 0; i < len(src); {
		lineEnd := bytes.IndexByte(src[i:], '\n')
		var line []byte
		switch {
		case lineEnd < 0:
			line = src[i:]
			i = len(src)
		default:
			line = src[i : i+lineEnd]
			i += lineEnd + 1
		}

		wsEnd := skipHorizontalWhitespace(line, 0)
		// Ignore empty and whitespace-only lines when finding intrinsic indentation.
		if wsEnd == len(line) || (wsEnd == len(line)-1 && line[wsEnd] == '\r') {
			continue
		}

		hasContent = true
		ws := line[:wsEnd]
		if !set {
			prefix = ws
			set = true
			continue
		}

		prefix = commonWhitespacePrefix(prefix, ws)
		if len(prefix) == 0 {
			return "", true
		}
	}

	if !hasContent || len(prefix) == 0 {
		return "", hasContent
	}

	return string(prefix), true
}

func commonWhitespacePrefix(a, b []byte) (out []byte) {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}

	for i := 0; i < n; i++ {
		if a[i] != b[i] {
			return a[:i]
		}
	}

	return a[:n]
}

func stripBlockIndentation(src []byte, indent string) (out []byte) {
	if len(indent) == 0 {
		return src
	}

	out = make([]byte, 0, len(src))
	for i := 0; i < len(src); {
		rel := bytes.IndexByte(src[i:], '\n')
		var lineEnd int
		switch {
		case rel < 0:
			lineEnd = len(src)
		default:
			lineEnd = i + rel + 1
		}

		line := src[i:lineEnd]
		strip := 0
		for strip < len(indent) && strip < len(line) && line[strip] == indent[strip] {
			strip++
		}

		out = append(out, line[strip:]...)
		i = lineEnd
	}

	return out
}

func extractBlockOverrides(tokens []Token) (out map[string]*Template) {
	for i := range tokens {
		if tokens[i].Kind == KindBlock {
			if out == nil {
				out = make(map[string]*Template)
			}

			out[tokens[i].Key] = tokens[i].Template
		}
	}

	return out
}

func matchCloseKey(frame *sectionFrame, raw []byte) (ok bool) {
	var key string
	switch {
	case frame.kind == KindParent && frame.dynamic:
		if len(raw) == 0 || raw[0] != '*' {
			return false
		}

		key, ok = parseTagKey(raw[1:], false, true)
	case frame.kind == KindParent:
		key, ok = parseTagKey(raw, true, false)
	default:
		key, ok = parseTagKey(raw, false, false)
	}

	return ok && frame.key == key
}

func isChar(b byte) (out bool) {
	return (b >= 'a' && b <= 'z') ||
		(b >= 'A' && b <= 'Z') ||
		(b >= '0' && b <= '9') || b == '_'
}

func isKeyChar(b byte, allowSlash, allowStar bool) (out bool) {
	return isChar(b) || b == '.' || b == '-' || b == '?' || (allowSlash && b == '/') || (allowStar && b == '*')
}

func isTagWhitespace(b byte) (out bool) {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r'
}

func validDelim(d string) (ok bool) {
	for i := 0; i < len(d); i++ {
		if d[i] == '=' || isTagWhitespace(d[i]) {
			return false
		}
	}

	return true
}

func isHorizontalWhitespace(src []byte) (out bool) {
	for i := 0; i < len(src); i++ {
		if src[i] != ' ' && src[i] != '\t' {
			return false
		}
	}

	return true
}

func skipHorizontalWhitespace(src []byte, i int) (out int) {
	for i < len(src) && (src[i] == ' ' || src[i] == '\t') {
		i++
	}

	return i
}

func skipTagWhitespace(src []byte, i int) (out int) {
	for i < len(src) && isTagWhitespace(src[i]) {
		i++
	}

	return i
}

func trimTagWhitespace(src []byte) (out []byte) {
	start := skipTagWhitespace(src, 0)
	end := len(src)
	for end > start && isTagWhitespace(src[end-1]) {
		end--
	}

	return src[start:end]
}

func loadPartial(baseDir, key string) (source []byte, err error) {
	root := baseDir
	if root == "" {
		root = "."
	}

	name := filepath.Join(baseDir, key)
	var f *os.File
	if f, err = os.OpenInRoot(root, key); err != nil {
		return nil, fmt.Errorf("open partial %q: %w", name, err)
	}

	return readPartial(f, name)
}

func readPartial(f io.ReadCloser, name string) (source []byte, err error) {
	if source, err = io.ReadAll(f); err != nil {
		err = fmt.Errorf("read partial %q: %w", name, err)
	}

	if closeErr := f.Close(); closeErr != nil {
		return source, errors.Join(err, fmt.Errorf("close partial %q: %w", name, closeErr))
	}

	return source, err
}
