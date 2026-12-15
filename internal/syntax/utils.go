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
	p := newParser(source, baseDir)
	if err = p.parse(); err != nil {
		return out, err
	}

	return makeTemplate(source, p.tokens), nil
}

const (
	scanText uint8 = iota
	scanBrace
	scanTag
	scanCloseStart
	scanKey
	scanKeyEnd
	scanCloseEnd
	scanComment
	scanCommentClose
)

func findSectionEnd(in []byte) (start, end int) {
	start, end = -1, -1
	scanSections(in, []int{-1}, func(open, closeStart, closeEnd int) (more bool) {
		if open != -1 {
			return true
		}

		start, end = closeStart, closeEnd
		return false
	})
	return start, end
}

func findSectionEnds(in []byte) (out map[int]sectionEnd) {
	out = make(map[int]sectionEnd)
	scanSections(in, nil, func(open, start, end int) (more bool) {
		out[open] = sectionEnd{start: start, end: end}
		return true
	})
	return out
}

func scanSections(in []byte, stack []int, emit func(int, int, int) bool) {
	var (
		state = scanText
		start int
	)

	for i := 0; i < len(in); i++ {
		b := in[i]
		switch state {
		case scanText:
			if b != charLCurly {
				next := bytes.IndexByte(in[i+1:], charLCurly)
				if next < 0 {
					return
				}

				i += next + 1
			}

			start = i
			state = scanBrace
		case scanBrace:
			switch b {
			case charLCurly:
				state = scanTag
			default:
				state = scanText
			}
		case scanTag:
			switch {
			case b == charPound || b == charCaret:
				stack = append(stack, start)
				state = scanText
			case b == charFSlash:
				state = scanCloseStart
			case b == charBang:
				state = scanComment
			case !isWhiteSpace(b):
				state = scanText
			}
		case scanCloseStart:
			switch {
			case isChar(b) || b == charPeriod:
				state = scanKey
			case !isWhiteSpace(b):
				state = scanText
			}
		case scanKey:
			switch {
			case isWhiteSpace(b):
				state = scanKeyEnd
			case b == charRCurly:
				state = scanCloseEnd
			case !isChar(b) && b != charPeriod:
				state = scanText
			}
		case scanKeyEnd:
			switch {
			case b == charRCurly:
				state = scanCloseEnd
			case !isWhiteSpace(b):
				state = scanText
			}
		case scanCloseEnd:
			if b != charRCurly {
				switch b {
				case charLCurly:
					start = i
					state = scanBrace
				default:
					state = scanText
				}
				continue
			}

			state = scanText
			if len(stack) == 0 {
				continue
			}

			open := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if !emit(open, start, i) {
				return
			}
		case scanComment:
			if b == charRCurly {
				state = scanCommentClose
			}
		case scanCommentClose:
			switch b {
			case charRCurly:
				state = scanText
			default:
				state = scanComment
			}
		}
	}
}

func sectionClosingKey(tag []byte) (key []byte) {
	// tag has the form "{{ <ws>* / <ws>* <key> <ws>* }}".
	limit := len(tag) - 2
	i := 2
	for i < limit && isWhiteSpace(tag[i]) {
		i++
	}

	if i < limit && tag[i] == charFSlash {
		i++
	}

	for i < limit && isWhiteSpace(tag[i]) {
		i++
	}

	start := i
	for i < limit && !isWhiteSpace(tag[i]) {
		i++
	}

	return tag[start:i]
}

func isChar(b byte) (out bool) {
	return (b >= lowerCaseStart && b <= lowerCaseEnd) ||
		(b >= upperCaseStart && b <= upperCaseEnd) ||
		(b >= '0' && b <= '9') || b == '_'
}

func isWhiteSpace(b byte) (out bool) {
	return b == charSpace || b == charNewline || b == charTab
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
