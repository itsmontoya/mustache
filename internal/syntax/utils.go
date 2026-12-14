// Package syntax parses Mustache source independently of data rendering.
package syntax

import "errors"

// ErrInvalidSyntax reports an invalid template.
var ErrInvalidSyntax = errors.New("invalid syntax")

// Parse builds a template while retaining source for literal token ranges.
func Parse(source []byte, baseDir string) (out Template, err error) {
	p := newParser(source, baseDir)
	if err = p.parse(); err != nil {
		return out, err
	}

	return makeTemplate(source, p.tkns), nil
}

func findSectionEnd(in []byte) (start, i int) {
	var (
		b     byte
		state uint8
		level uint8 = 1
	)

	for i, b = range in {
		switch state {
		case 0:
			if b == charLCurly {
				start = i
				state = 1
			}
		case 1:
			if b == charLCurly {
				state = 2
			} else {
				state = 0
			}
		case 2:
			if b == charPound || b == charCaret {
				level++
				state = 0
			} else if b == charFSlash {
				state = 3
			} else if !isWhiteSpace(b) {
				state = 0
			}

		case 3:
			if isChar(b) || b == charPeriod {
				state = 4
			} else if !isWhiteSpace(b) {
				state = 0
			}

		case 4:
			if isWhiteSpace(b) {
				state = 5
			} else if b == charRCurly {
				state = 6
			} else if !isChar(b) {
				state = 0
			}
		case 5:
			if b == charRCurly {
				state = 6
			} else if !isWhiteSpace(b) {
				state = 0
			}
		case 6:
			level--
			state = 0

			if level == 0 {
				return start, i
			}
		}
	}

	return -1, -1
}

func isChar(b byte) bool {
	return (b >= lwrCaseStart && b <= lwrCaseEnd) || (b >= uprCaseStart && b <= uprCaseEnd)
}

func isWhiteSpace(b byte) bool {
	return b == charSpace || b == charNewline || b == charTab
}
