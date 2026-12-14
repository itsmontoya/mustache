package syntax

import (
	"bytes"
	"path/filepath"

	"github.com/itsmontoya/mustache/internal/buffer"
)

var bp = buffer.NewPool(32)

const (
	charLCurly      = '{'
	charRCurly      = '}'
	charPound       = '#'
	charFSlash      = '/'
	charSpace       = ' '
	charNewline     = '\n'
	charTab         = '\t'
	charPeriod      = '.'
	charCaret       = '^'
	charGreaterThan = '>'

	lowerCaseStart = 'a'
	lowerCaseEnd   = 'z'
	upperCaseStart = 'A'
	upperCaseEnd   = 'Z'
)

const (
	stateRootStart uint8 = iota
	stateContainerStart
	stateContainerOpen
	stateValueOpen
	stateValueEnd
	stateValueClosing
	stateUnescapedValueStart
	stateUnescapedValueOpen
	stateUnescapedValueEnd
	stateUnescapedValueClosingA
	stateUnescapedValueClosingB
	stateSectionStart
	stateSectionOpen
	stateSectionEnd
	stateSectionClosing
	statePartialStart
	statePartialOpen
	statePartialEnd
	statePartialClosing
	stateError
)

func newParser(source []byte, baseDir string) (out *parser) {
	out = new(parser)
	out.key = bp.Get()
	out.source = source
	out.baseDir = baseDir
	return out
}

type parser struct {
	key      *bytes.Buffer
	source   []byte
	state    uint8
	index    int
	start    int
	keyStart int
	tokens   []Token
	baseDir  string
	inverted bool
	err      error
}

func (p *parser) parse() (err error) {
	defer bp.Put(p.key)
	for ; p.index < len(p.source); p.index++ {
		p.consume(p.source[p.index])
		if p.state == stateError {
			if p.err != nil {
				return p.err
			}

			return ErrInvalidSyntax
		}
	}

	if p.start > -1 {
		p.tokens = append(p.tokens, Text{Start: p.start, End: len(p.source)})
	}

	return nil
}

func (p *parser) consume(v byte) {
	switch p.state {
	case stateRootStart:
		p.rootStart(v)

	case stateContainerStart:
		p.containerStart(v)
	case stateContainerOpen:
		p.containerOpen(v)

	case stateValueOpen:
		p.valueOpen(v)
	case stateValueEnd:
		p.valueEnd(v)
	case stateValueClosing:
		p.valueClosing(v, true)

	case stateUnescapedValueStart:
		p.unescapedValueStart(v)
	case stateUnescapedValueOpen:
		p.unescapedValueOpen(v)
	case stateUnescapedValueEnd:
		p.unescapedValueEnd(v)
	case stateUnescapedValueClosingA:
		p.unescapedValueClosing(v)
	case stateUnescapedValueClosingB:
		p.valueClosing(v, false)

	case stateSectionStart:
		p.sectionStart(v)
	case stateSectionOpen:
		p.sectionOpen(v)
	case stateSectionEnd:
		p.sectionEnd(v)
	case stateSectionClosing:
		p.sectionClosing(v)

	case statePartialStart:
		p.partialStart(v)
	case statePartialOpen:
		p.partialOpen(v)
	case statePartialEnd:
		p.partialEnd(v)
	case statePartialClosing:
		p.partialClosing(v)

	}
}

func (p *parser) rootStart(b byte) {
	if p.start == -1 {
		p.start = p.index
	}

	if b != charLCurly {
		return
	}

	p.state = stateContainerStart
}

func (p *parser) containerStart(b byte) {
	if b != charLCurly {
		p.state = stateRootStart
		return
	}

	p.tokens = append(p.tokens, Text{
		Start: p.start,
		End:   p.index - 1,
	})

	p.state = stateContainerOpen
}

func (p *parser) containerOpen(b byte) {
	switch {
	case isWhiteSpace(b):
	case isChar(b), b == charPeriod:
		p.keyStart = p.index
		p.state = stateValueOpen
	case b == charLCurly:
		p.state = stateUnescapedValueStart
	case b == charPound:
		p.inverted = false
		p.state = stateSectionStart
	case b == charCaret:
		p.inverted = true
		p.state = stateSectionStart
	case b == charGreaterThan:
		p.state = statePartialStart

	default:
		p.state = stateError
	}
}

func (p *parser) valueOpen(b byte) {
	switch {
	case isChar(b):
	case b == charPeriod:
	case isWhiteSpace(b):
		p.key.Write(p.source[p.keyStart:p.index])
		p.state = stateValueEnd
	case b == charRCurly:
		p.key.Write(p.source[p.keyStart:p.index])
		p.state = stateValueClosing
	default:
		p.state = stateError
	}
}

func (p *parser) valueEnd(b byte) {
	switch {
	case b == charRCurly:
		p.state = stateValueClosing
	case isWhiteSpace(b):
	default:
		p.state = stateError
	}
}

func (p *parser) valueClosing(b byte, escape bool) {
	if b != charRCurly {
		p.state = stateError
		return
	}

	p.tokens = append(p.tokens, Value{
		Key:    p.key.String(),
		Escape: escape,
	})

	p.closeContainer()
}

func (p *parser) unescapedValueStart(b byte) {
	switch {
	case isWhiteSpace(b):
	case isChar(b):
		p.keyStart = p.index
		p.state = stateUnescapedValueOpen
	default:
		p.state = stateError
	}
}

func (p *parser) unescapedValueOpen(b byte) {
	switch {
	case isChar(b):
	case b == charPeriod:
	case isWhiteSpace(b):
		p.key.Write(p.source[p.keyStart:p.index])
		p.state = stateUnescapedValueEnd
	case b == charRCurly:
		p.key.Write(p.source[p.keyStart:p.index])
		p.state = stateUnescapedValueClosingA
	default:
		p.state = stateError
	}
}

func (p *parser) unescapedValueEnd(b byte) {
	switch {
	case b == charRCurly:
		p.state = stateUnescapedValueClosingA
	case isWhiteSpace(b):
	default:
		p.state = stateError
	}
}

func (p *parser) unescapedValueClosing(b byte) {
	if b != charRCurly {
		p.state = stateError
		return
	}

	p.state = stateUnescapedValueClosingB
}

func (p *parser) sectionStart(b byte) {
	switch {
	case isChar(b), b == charPeriod:
		p.state = stateSectionOpen
		p.keyStart = p.index
	case isWhiteSpace(b):
	default:
		p.state = stateError
	}
}

func (p *parser) sectionOpen(b byte) {
	switch {
	case isChar(b):
	case b == charPeriod:
	case isWhiteSpace(b):
		p.key.Write(p.source[p.keyStart:p.index])
		p.state = stateSectionEnd
	case b == charRCurly:
		p.key.Write(p.source[p.keyStart:p.index])
		p.state = stateSectionClosing
	default:
		p.state = stateError
	}
}

func (p *parser) sectionEnd(b byte) {
	switch {
	case b == charRCurly:
		p.state = stateSectionClosing
	case isWhiteSpace(b):
	default:
		p.state = stateError
	}
}

func (p *parser) sectionClosing(b byte) {
	if b != charRCurly {
		p.state = stateError
		return
	}

	p.index++
	start, end := findSectionEnd(p.source[p.index:])
	if end == -1 {
		p.state = stateError
		return
	}

	var child Template
	if child, p.err = Parse(p.source[p.index:p.index+start], p.baseDir); p.err != nil {
		p.state = stateError
		return
	}

	switch p.inverted {
	case true:
		p.tokens = append(p.tokens, InvertedSection{Key: p.key.String(), Template: &child})
	default:
		p.tokens = append(p.tokens, Section{Key: p.key.String(), Template: &child})
	}

	p.index += end
	p.closeContainer()
}

func (p *parser) partialStart(b byte) {
	switch {
	case isChar(b), b == charPeriod:
		p.state = statePartialOpen
		p.keyStart = p.index
	case isWhiteSpace(b):
	default:
		p.state = stateError
	}
}

func (p *parser) partialOpen(b byte) {
	switch {
	case isChar(b), b == charPeriod, b == charFSlash:
	case isWhiteSpace(b):
		p.key.Write(p.source[p.keyStart:p.index])
		p.state = statePartialEnd
	case b == charRCurly:
		p.key.Write(p.source[p.keyStart:p.index])
		p.state = statePartialClosing
	default:
		p.state = stateError
	}
}

func (p *parser) partialEnd(b byte) {
	switch {
	case b == charRCurly:
		p.state = statePartialClosing
	case isWhiteSpace(b):
	default:
		p.state = stateError
	}
}

func (p *parser) partialClosing(b byte) {
	if b != charRCurly {
		p.state = stateError
		return
	}

	var source []byte
	name := filepath.Join(p.baseDir, p.key.String())
	if source, p.err = loadPartial(name); p.err != nil {
		p.state = stateError
		return
	}

	var child Template
	if child, p.err = Parse(source, p.baseDir); p.err != nil {
		p.state = stateError
		return
	}

	p.tokens = append(p.tokens, Section{Key: ".", Template: &child})
	p.closeContainer()
}

func (p *parser) closeContainer() {
	p.key.Reset()
	p.start = -1
	p.keyStart = -1
	p.state = stateRootStart
}
