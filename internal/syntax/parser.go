package syntax

import (
	"bytes"
	"fmt"
	"strings"
)

const maxSectionDepth = 1024

var (
	defaultOpenDelim  = []byte("{{")
	defaultCloseDelim = []byte("}}")
	tripleCloseDelim  = []byte("}}}")
)

func newParser(source []byte, baseDir string) (out *parser) {
	out = new(parser)
	out.source = source
	out.baseDir = baseDir
	out.openDelim = defaultOpenDelim
	out.closeDelim = defaultCloseDelim
	out.lineClean = true
	return out
}

func newParserWithPartials(source []byte, partials map[string][]byte) (out *parser) {
	out = newParser(source, "")
	out.sourceMap = partials
	out.inMemory = true
	return out
}

func newParserWithDelimiters(source []byte, openDelim, closeDelim string, partials map[string][]byte, baseDir string) (out *parser) {
	switch {
	case partials != nil:
		out = newParserWithPartials(source, partials)
		out.baseDir = baseDir
	default:
		out = newParser(source, baseDir)
	}

	if openDelim != "" {
		out.openDelim = []byte(openDelim)
		out.closeDelim = []byte(closeDelim)
	}

	return out
}

func newParserWithCache(source []byte, partials *partialCache) (out *parser) {
	out = newParser(source, partials.baseDir)
	out.partials = partials
	out.sourceMap = partials.sourceMap
	out.inMemory = partials.inMemory
	return out
}

type parser struct {
	source     []byte
	openDelim  []byte
	closeDelim []byte
	pos        int
	lineStart  int
	lineClean  bool
	tokens     []Token
	stack      []sectionFrame
	partials   *partialCache
	baseDir    string
	sourceMap  map[string][]byte
	inMemory   bool
}

func (p *parser) parse() (err error) {
	for p.pos < len(p.source) {
		rel := indexDelim(p.source[p.pos:], p.openDelim)
		if rel < 0 {
			p.emitText(p.pos, len(p.source))
			p.pos = len(p.source)
			break
		}

		tagStart := p.pos + rel
		p.emitText(p.pos, tagStart)
		if err = p.parseTag(tagStart); err != nil {
			return err
		}
	}

	if len(p.stack) > 0 {
		return ErrInvalidSyntax
	}

	return nil
}

func (p *parser) parseTag(tagStart int) (err error) {
	if p.isTripleMustache(tagStart) {
		return p.parseTripleMustache(tagStart)
	}

	afterOpen := tagStart + len(p.openDelim)
	if afterOpen >= len(p.source) {
		return ErrInvalidSyntax
	}

	if p.source[afterOpen] == '=' {
		return p.parseSetDelimiter(tagStart, afterOpen)
	}

	sigilIdx := skipTagWhitespace(p.source, afterOpen)
	if sigilIdx >= len(p.source) {
		return ErrInvalidSyntax
	}

	switch p.source[sigilIdx] {
	case '!':
		return p.parseComment(tagStart, sigilIdx+1)
	case '#':
		return p.parseSectionOpen(tagStart, sigilIdx+1, false)
	case '^':
		return p.parseSectionOpen(tagStart, sigilIdx+1, true)
	case '/':
		return p.parseSectionClose(tagStart, sigilIdx+1)
	case '>':
		return p.parsePartial(tagStart, sigilIdx+1)
	case '&':
		return p.parseValue(sigilIdx+1, false)
	default:
		return p.parseValue(sigilIdx, true)
	}
}

func (p *parser) isTripleMustache(tagStart int) (ok bool) {
	return len(p.openDelim) == 2 && p.openDelim[0] == '{' && p.openDelim[1] == '{' &&
		len(p.closeDelim) == 2 && p.closeDelim[0] == '}' && p.closeDelim[1] == '}' &&
		tagStart+2 < len(p.source) && p.source[tagStart+2] == '{'
}

func (p *parser) parseTripleMustache(tagStart int) (err error) {
	start := tagStart + 3
	rel := indexDelim(p.source[start:], tripleCloseDelim)
	if rel < 0 {
		return ErrInvalidSyntax
	}

	key, ok := parseTagKey(p.source[start:start+rel], false, false)
	if !ok {
		return ErrInvalidSyntax
	}

	p.appendToken(Token{
		Kind:   KindValue,
		Key:    key,
		Escape: false,
		Path:   strings.Contains(key, "."),
	})
	p.lineClean = false
	p.pos = start + rel + len(tripleCloseDelim)
	return nil
}

func (p *parser) parseSetDelimiter(tagStart, afterOpen int) (err error) {
	start := afterOpen + 1
	rel := indexDelim(p.source[start:], p.closeDelim)
	if rel < 0 {
		return ErrInvalidSyntax
	}

	closeIdx := start + rel
	if closeIdx <= start || p.source[closeIdx-1] != '=' {
		return ErrInvalidSyntax
	}

	openDelim, closeDelim, ok := parseDelimiters(p.source[start : closeIdx-1])
	if !ok {
		return ErrInvalidSyntax
	}

	tagEnd := closeIdx + len(p.closeDelim)
	p.openDelim = openDelim
	p.closeDelim = closeDelim
	p.handleStandalone(tagStart, tagEnd, false)
	return nil
}

func (p *parser) parseComment(tagStart, bodyStart int) (err error) {
	rel := indexDelim(p.source[bodyStart:], p.closeDelim)
	if rel < 0 {
		return ErrInvalidSyntax
	}

	tagEnd := bodyStart + rel + len(p.closeDelim)
	p.handleStandalone(tagStart, tagEnd, false)
	return nil
}

func (p *parser) parseSectionOpen(tagStart, bodyStart int, inverted bool) (err error) {
	key, tagEnd, ok := p.readTagKey(bodyStart, false)
	if !ok {
		return ErrInvalidSyntax
	}

	if len(p.stack) >= maxSectionDepth {
		return fmt.Errorf("parse section %q: max nesting depth (%d) exceeded: %w", key, maxSectionDepth, ErrInvalidSyntax)
	}

	var (
		openDelim  string
		closeDelim string
	)

	if !inverted && (!bytes.Equal(p.openDelim, defaultOpenDelim) || !bytes.Equal(p.closeDelim, defaultCloseDelim)) {
		openDelim = string(p.openDelim)
		closeDelim = string(p.closeDelim)
	}

	_, standalone := p.handleStandalone(tagStart, tagEnd, false)
	p.stack = append(p.stack, sectionFrame{
		key:        key,
		inverted:   inverted,
		standalone: standalone,
		bodyStart:  tagEnd,
		openDelim:  openDelim,
		closeDelim: closeDelim,
	})
	return nil
}

func (p *parser) parseSectionClose(tagStart, bodyStart int) (err error) {
	key, tagEnd, ok := p.readTagKey(bodyStart, false)
	if !ok {
		return ErrInvalidSyntax
	}

	n := len(p.stack)
	if n == 0 {
		return ErrInvalidSyntax
	}

	frame := &p.stack[n-1]
	if frame.key != key {
		return ErrInvalidSyntax
	}

	_, closeStandalone := p.handleStandalone(tagStart, tagEnd, false)
	inverted := frame.inverted
	standalone := frame.standalone
	sectionStart := frame.bodyStart
	openDelim := frame.openDelim
	closeDelim := frame.closeDelim
	tmpl := makeTemplate(p.source, frame.tokens)
	p.stack[n-1] = sectionFrame{}
	p.stack = p.stack[:n-1]

	tkn := Token{
		Kind:            KindInvertedSection,
		Key:             key,
		Standalone:      standalone,
		CloseStandalone: closeStandalone,
		Template:        &tmpl,
	}

	if !inverted {
		tkn.Kind = KindSection
		tkn.Start = sectionStart
		tkn.End = tagStart
		tkn.OpenDelim = openDelim
		tkn.CloseDelim = closeDelim
	}

	p.appendToken(tkn)
	return nil
}

func (p *parser) parsePartial(tagStart, bodyStart int) (err error) {
	rel := indexDelim(p.source[bodyStart:], p.closeDelim)
	if rel < 0 {
		return ErrInvalidSyntax
	}

	tagEnd := bodyStart + rel + len(p.closeDelim)
	raw := trimTagWhitespace(p.source[bodyStart : bodyStart+rel])
	if len(raw) == 0 {
		return ErrInvalidSyntax
	}

	if raw[0] == '*' {
		return p.parseDynamicPartial(tagStart, tagEnd, raw[1:])
	}

	key, ok := parseTagKey(raw, true, false)
	if !ok {
		return ErrInvalidSyntax
	}

	if p.partials == nil {
		p.partials = newPartialCache(p.baseDir, p.sourceMap, p.inMemory)
	}

	var child *Template
	if child, err = p.partials.load(key); err != nil {
		return err
	}

	indent, standalone := p.handleStandalone(tagStart, tagEnd, true)
	p.appendToken(Token{
		Kind:       KindPartial,
		Indent:     indent,
		Standalone: standalone,
		Template:   child,
	})
	return nil
}

func (p *parser) parseDynamicPartial(tagStart, tagEnd int, raw []byte) (err error) {
	key, ok := parseTagKey(raw, false, true)
	if !ok {
		return ErrInvalidSyntax
	}

	indent, standalone := p.handleStandalone(tagStart, tagEnd, true)
	p.appendToken(Token{
		Kind:       KindPartial,
		Path:       strings.Contains(key, "."),
		Dynamic:    true,
		Standalone: standalone,
		Key:        key,
		Indent:     indent,
	})
	return nil
}

func (p *parser) parseValue(bodyStart int, escape bool) (err error) {
	key, tagEnd, ok := p.readTagKey(bodyStart, false)
	if !ok {
		return ErrInvalidSyntax
	}

	p.appendToken(Token{
		Kind:   KindValue,
		Key:    key,
		Escape: escape,
		Path:   strings.Contains(key, "."),
	})
	p.lineClean = false
	p.pos = tagEnd
	return nil
}

func (p *parser) readTagKey(bodyStart int, allowSlash bool) (key string, tagEnd int, ok bool) {
	rel := indexDelim(p.source[bodyStart:], p.closeDelim)
	if rel < 0 {
		return "", 0, false
	}

	if key, ok = parseTagKey(p.source[bodyStart:bodyStart+rel], allowSlash, false); !ok {
		return "", 0, false
	}

	return key, bodyStart + rel + len(p.closeDelim), true
}

func (p *parser) emitText(start, end int) {
	if start >= end {
		return
	}

	p.appendToken(Token{Kind: KindText, Start: start, End: end})
	p.updateLineState(start, end)
}

func (p *parser) updateLineState(start, end int) {
	span := p.source[start:end]
	if nl := bytes.LastIndexByte(span, '\n'); nl >= 0 {
		p.lineStart = start + nl + 1
		p.lineClean = isHorizontalWhitespace(span[nl+1:])
		return
	}

	if p.lineClean && !isHorizontalWhitespace(span) {
		p.lineClean = false
	}
}

func (p *parser) handleStandalone(tagStart, tagEnd int, recordIndent bool) (indent string, standalone bool) {
	if !p.lineClean {
		p.lineClean = false
		p.pos = tagEnd
		return "", false
	}

	nextPos, ok := standaloneLineEnd(p.source, tagEnd)
	if !ok {
		p.lineClean = false
		p.pos = tagEnd
		return "", false
	}

	if recordIndent && p.lineStart < tagStart {
		indent = string(p.source[p.lineStart:tagStart])
	}

	p.trimLineIndent(tagStart)
	p.pos = nextPos
	p.lineStart = nextPos
	p.lineClean = true
	return indent, true
}

func (p *parser) trimLineIndent(tagStart int) {
	if p.lineStart >= tagStart {
		return
	}

	tokens := p.currentTokens()
	if n := len(*tokens); n > 0 {
		last := &(*tokens)[n-1]
		if last.Kind == KindText && last.End == tagStart {
			last.End = p.lineStart
			if last.Start == last.End {
				*tokens = (*tokens)[:n-1]
			}
		}
	}
}

func (p *parser) currentTokens() (out *[]Token) {
	if len(p.stack) > 0 {
		return &p.stack[len(p.stack)-1].tokens
	}

	return &p.tokens
}

func (p *parser) appendToken(tkn Token) {
	dst := p.currentTokens()
	*dst = append(*dst, tkn)
}
