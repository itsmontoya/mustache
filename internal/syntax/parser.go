package syntax

import (
	"bytes"
	"fmt"
	"strings"
)

const maxSectionDepth = 1024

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
	charAmpersand   = '&'
	charBang        = '!'

	lowerCaseStart = 'a'
	lowerCaseEnd   = 'z'
	upperCaseStart = 'A'
	upperCaseEnd   = 'Z'
)

const (
	stateRootStart uint8 = iota
	stateContainerStart
	stateContainerOpen
	stateValueStart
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
	stateCommentOpen
	stateCommentClosing
	stateError
)

func newParser(source []byte, baseDir string) (out *parser) {
	out = new(parser)
	out.source = source
	out.baseDir = baseDir
	return out
}

type parser struct {
	key      string
	source   []byte
	state    uint8
	index    int
	start    int
	keyStart int
	tagStart int
	offset   int
	depth    int
	tokens   []Token
	ends     map[int]sectionEnd
	partials *partialCache
	baseDir  string
	escape   bool
	inverted bool
	err      error
}

// parse keeps state dispatch in the scan loop to avoid a call per source byte.
func (p *parser) parse() (err error) {
	for ; p.index < len(p.source); p.index++ {
		v := p.source[p.index]
		switch p.state {
		case stateRootStart:
			p.consumeRootStart(v)

		case stateContainerStart:
			p.consumeContainerStart(v)
		case stateContainerOpen:
			p.consumeContainerOpen(v)

		case stateValueStart:
			p.consumeValueStart(v)
		case stateValueOpen:
			p.consumeValueOpen(v)
		case stateValueEnd:
			p.consumeValueEnd(v)
		case stateValueClosing:
			p.consumeValueClosing(v, p.escape)

		case stateUnescapedValueStart:
			p.consumeUnescapedValueStart(v)
		case stateUnescapedValueOpen:
			p.consumeUnescapedValueOpen(v)
		case stateUnescapedValueEnd:
			p.consumeUnescapedValueEnd(v)
		case stateUnescapedValueClosingA:
			p.consumeUnescapedValueClosing(v)
		case stateUnescapedValueClosingB:
			p.consumeValueClosing(v, false)

		case stateSectionStart:
			p.consumeSectionStart(v)
		case stateSectionOpen:
			p.consumeSectionOpen(v)
		case stateSectionEnd:
			p.consumeSectionEnd(v)
		case stateSectionClosing:
			p.consumeSectionClosing(v)

		case statePartialStart:
			p.consumePartialStart(v)
		case statePartialOpen:
			p.consumePartialOpen(v)
		case statePartialEnd:
			p.consumePartialEnd(v)
		case statePartialClosing:
			p.consumePartialClosing(v)

		case stateCommentOpen:
			p.consumeCommentOpen(v)
		case stateCommentClosing:
			p.consumeCommentClosing(v)

		case stateError:
			return p.getError()
		}
	}

	switch p.state {
	case stateRootStart, stateContainerStart:
	default:
		return p.getError()
	}

	if p.start > -1 && p.start < len(p.source) {
		p.tokens = append(p.tokens, Token{Kind: KindText, Start: p.start, End: len(p.source)})
	}

	return nil
}

func (p *parser) getError() (err error) {
	if p.err != nil {
		return p.err
	}

	return ErrInvalidSyntax
}

func (p *parser) consumeRootStart(b byte) {
	if p.start == -1 {
		p.start = p.index
	}

	if b != charLCurly {
		next := bytes.IndexByte(p.source[p.index+1:], charLCurly)
		if next < 0 {
			p.index = len(p.source)
			return
		}

		p.index += next + 1
	}

	p.state = stateContainerStart
}

func (p *parser) consumeContainerStart(b byte) {
	if b != charLCurly {
		p.state = stateRootStart
		return
	}

	p.tagStart = p.index - 1
	if p.start < p.index-1 {
		p.tokens = append(p.tokens, Token{
			Kind:  KindText,
			Start: p.start,
			End:   p.index - 1,
		})
	}

	p.state = stateContainerOpen
}

func (p *parser) consumeContainerOpen(b byte) {
	switch {
	case isWhiteSpace(b):
	case isChar(b), b == charPeriod:
		p.escape = true
		p.keyStart = p.index
		p.state = stateValueOpen
	case b == charAmpersand:
		p.escape = false
		p.state = stateValueStart
	case b == charLCurly:
		p.escape = false
		p.state = stateUnescapedValueStart
	case b == charPound:
		p.inverted = false
		p.state = stateSectionStart
	case b == charCaret:
		p.inverted = true
		p.state = stateSectionStart
	case b == charGreaterThan:
		p.state = statePartialStart
	case b == charBang:
		p.state = stateCommentOpen

	default:
		p.state = stateError
	}
}

func (p *parser) consumeValueStart(b byte) {
	switch {
	case isWhiteSpace(b):
	case isChar(b), b == charPeriod:
		p.keyStart = p.index
		p.state = stateValueOpen
	default:
		p.state = stateError
	}
}

func (p *parser) consumeValueOpen(b byte) {
	switch {
	case isChar(b):
	case b == charPeriod:
	case isWhiteSpace(b):
		p.key = string(p.source[p.keyStart:p.index])
		p.state = stateValueEnd
	case b == charRCurly:
		p.key = string(p.source[p.keyStart:p.index])
		p.state = stateValueClosing
	default:
		p.state = stateError
	}
}

func (p *parser) consumeValueEnd(b byte) {
	switch {
	case b == charRCurly:
		p.state = stateValueClosing
	case isWhiteSpace(b):
	default:
		p.state = stateError
	}
}

func (p *parser) consumeValueClosing(b byte, escape bool) {
	if b != charRCurly {
		p.state = stateError
		return
	}

	p.tokens = append(p.tokens, Token{
		Kind:   KindValue,
		Key:    p.key,
		Escape: escape,
		Path:   strings.Contains(p.key, "."),
	})

	p.closeContainer()
}

func (p *parser) consumeUnescapedValueStart(b byte) {
	switch {
	case isWhiteSpace(b):
	case isChar(b), b == charPeriod:
		p.keyStart = p.index
		p.state = stateUnescapedValueOpen
	default:
		p.state = stateError
	}
}

func (p *parser) consumeUnescapedValueOpen(b byte) {
	switch {
	case isChar(b):
	case b == charPeriod:
	case isWhiteSpace(b):
		p.key = string(p.source[p.keyStart:p.index])
		p.state = stateUnescapedValueEnd
	case b == charRCurly:
		p.key = string(p.source[p.keyStart:p.index])
		p.state = stateUnescapedValueClosingA
	default:
		p.state = stateError
	}
}

func (p *parser) consumeUnescapedValueEnd(b byte) {
	switch {
	case b == charRCurly:
		p.state = stateUnescapedValueClosingA
	case isWhiteSpace(b):
	default:
		p.state = stateError
	}
}

func (p *parser) consumeUnescapedValueClosing(b byte) {
	if b != charRCurly {
		p.state = stateError
		return
	}

	p.state = stateUnescapedValueClosingB
}

func (p *parser) consumeSectionStart(b byte) {
	switch {
	case isChar(b), b == charPeriod:
		p.state = stateSectionOpen
		p.keyStart = p.index
	case isWhiteSpace(b):
	default:
		p.state = stateError
	}
}

func (p *parser) consumeSectionOpen(b byte) {
	switch {
	case isChar(b):
	case b == charPeriod:
	case isWhiteSpace(b):
		p.key = string(p.source[p.keyStart:p.index])
		p.state = stateSectionEnd
	case b == charRCurly:
		p.key = string(p.source[p.keyStart:p.index])
		p.state = stateSectionClosing
	default:
		p.state = stateError
	}
}

func (p *parser) consumeSectionEnd(b byte) {
	switch {
	case b == charRCurly:
		p.state = stateSectionClosing
	case isWhiteSpace(b):
	default:
		p.state = stateError
	}
}

func (p *parser) consumeSectionClosing(b byte) {
	if b != charRCurly {
		p.state = stateError
		return
	}

	p.index++
	start, end := p.sectionEnd()
	if end == -1 || string(sectionClosingKey(p.source[start:end+1])) != p.key {
		p.state = stateError
		return
	}

	var child Template
	if child, p.err = p.parseChild(p.index, start); p.err != nil {
		p.state = stateError
		return
	}

	switch p.inverted {
	case true:
		p.tokens = append(p.tokens, Token{Kind: KindInvertedSection, Key: p.key, Template: &child})
	default:
		p.tokens = append(p.tokens, Token{Kind: KindSection, Key: p.key, Template: &child})
	}

	p.index = end
	p.closeContainer()
}

func (p *parser) sectionEnd() (start, end int) {
	if p.ends == nil {
		p.ends = findSectionEnds(p.source)
	}

	if ending, found := p.ends[p.offset+p.tagStart]; found {
		return ending.start - p.offset, ending.end - p.offset
	}

	// Keep the legacy scanner's treatment of unusual brace sequences.
	start, end = findSectionEnd(p.source[p.index:])
	if end == -1 {
		return -1, -1
	}

	return p.index + start, p.index + end
}

func (p *parser) parseChild(start, end int) (out Template, err error) {
	if p.depth >= maxSectionDepth {
		return out, fmt.Errorf("parse section %q: max nesting depth (%d) exceeded: %w", p.key, maxSectionDepth, ErrInvalidSyntax)
	}

	child := newParser(p.source[start:end], p.baseDir)
	child.depth = p.depth + 1
	child.ends = p.ends
	child.offset = p.offset + start
	child.partials = p.partials
	if err = child.parse(); err != nil {
		return out, err
	}

	p.partials = child.partials
	return makeTemplate(child.source, child.tokens), nil
}

func (p *parser) consumePartialStart(b byte) {
	switch {
	case isChar(b), b == charPeriod:
		p.state = statePartialOpen
		p.keyStart = p.index
	case isWhiteSpace(b):
	default:
		p.state = stateError
	}
}

func (p *parser) consumePartialOpen(b byte) {
	switch {
	case isChar(b), b == charPeriod, b == charFSlash:
	case isWhiteSpace(b):
		p.key = string(p.source[p.keyStart:p.index])
		p.state = statePartialEnd
	case b == charRCurly:
		p.key = string(p.source[p.keyStart:p.index])
		p.state = statePartialClosing
	default:
		p.state = stateError
	}
}

func (p *parser) consumePartialEnd(b byte) {
	switch {
	case b == charRCurly:
		p.state = statePartialClosing
	case isWhiteSpace(b):
	default:
		p.state = stateError
	}
}

func (p *parser) consumePartialClosing(b byte) {
	if b != charRCurly {
		p.state = stateError
		return
	}

	if p.partials == nil {
		p.partials = newPartialCache()
	}

	var child *Template
	if child, p.err = p.partials.load(p.baseDir, p.key); p.err != nil {
		p.state = stateError
		return
	}

	p.tokens = append(p.tokens, Token{Kind: KindPartial, Template: child})
	p.closeContainer()
}

func (p *parser) consumeCommentOpen(b byte) {
	if b == charRCurly {
		p.state = stateCommentClosing
	}
}

func (p *parser) consumeCommentClosing(b byte) {
	switch b {
	case charRCurly:
		p.closeContainer()
	default:
		p.state = stateCommentOpen
	}
}

func (p *parser) closeContainer() {
	p.key = ""
	p.start = -1
	p.keyStart = -1
	p.escape = false
	p.state = stateRootStart
}
