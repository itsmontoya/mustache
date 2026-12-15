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
		return p.parseSectionOpen(tagStart, sigilIdx+1, KindSection)
	case '^':
		return p.parseSectionOpen(tagStart, sigilIdx+1, KindInvertedSection)
	case '$':
		return p.parseSectionOpen(tagStart, sigilIdx+1, KindBlock)
	case '<':
		return p.parseParentOpen(tagStart, sigilIdx+1)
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
	return isTripleMustacheAt(p.source, p.openDelim, p.closeDelim, tagStart)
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
	p.handleStandalone(tagStart, tagEnd, false, false)
	return nil
}

func (p *parser) parseComment(tagStart, bodyStart int) (err error) {
	rel := indexDelim(p.source[bodyStart:], p.closeDelim)
	if rel < 0 {
		return ErrInvalidSyntax
	}

	tagEnd := bodyStart + rel + len(p.closeDelim)
	p.handleStandalone(tagStart, tagEnd, false, false)
	return nil
}

func (p *parser) parseSectionOpen(tagStart, bodyStart int, kind TokenKind) (err error) {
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

	if kind != KindInvertedSection && (!bytes.Equal(p.openDelim, defaultOpenDelim) || !bytes.Equal(p.closeDelim, defaultCloseDelim)) {
		openDelim = string(p.openDelim)
		closeDelim = string(p.closeDelim)
	}

	indent, _, standalone := p.handleStandalone(tagStart, tagEnd, kind == KindBlock, kind == KindBlock)
	sectionStart := tagEnd
	if kind == KindBlock {
		sectionStart = p.pos
	}

	p.stack = append(p.stack, sectionFrame{
		kind:       kind,
		key:        key,
		standalone: standalone,
		indent:     indent,
		bodyStart:  sectionStart,
		openDelim:  openDelim,
		closeDelim: closeDelim,
	})
	return nil
}

func (p *parser) parseParentOpen(tagStart, bodyStart int) (err error) {
	rel := indexDelim(p.source[bodyStart:], p.closeDelim)
	if rel < 0 {
		return ErrInvalidSyntax
	}

	tagEnd := bodyStart + rel + len(p.closeDelim)
	raw := trimTagWhitespace(p.source[bodyStart : bodyStart+rel])
	if len(raw) == 0 {
		return ErrInvalidSyntax
	}

	var (
		key     string
		dynamic bool
		ok      bool
	)

	switch raw[0] {
	case '*':
		dynamic = true
		key, ok = parseTagKey(raw[1:], false, true)
	default:
		key, ok = parseTagKey(raw, true, false)
	}

	if !ok {
		return ErrInvalidSyntax
	}

	if len(p.stack) >= maxSectionDepth {
		return fmt.Errorf("parse parent %q: max nesting depth (%d) exceeded: %w", key, maxSectionDepth, ErrInvalidSyntax)
	}

	indent, _, standalone := p.handleStandalone(tagStart, tagEnd, true, true)
	p.stack = append(p.stack, sectionFrame{
		kind:       KindParent,
		key:        key,
		dynamic:    dynamic,
		standalone: standalone,
		indent:     indent,
	})
	return nil
}

func (p *parser) parseSectionClose(tagStart, bodyStart int) (err error) {
	rel := indexDelim(p.source[bodyStart:], p.closeDelim)
	if rel < 0 {
		return ErrInvalidSyntax
	}

	n := len(p.stack)
	if n == 0 {
		return ErrInvalidSyntax
	}

	tagEnd := bodyStart + rel + len(p.closeDelim)
	raw := trimTagWhitespace(p.source[bodyStart : bodyStart+rel])
	frame := &p.stack[n-1]
	if !matchCloseKey(frame, raw) {
		return ErrInvalidSyntax
	}

	allowMultiTag := frame.kind == KindBlock || frame.kind == KindParent
	bodyEnd := tagStart
	if frame.kind == KindBlock && frame.standalone && p.lineClean && p.isLineStandaloneFrom(tagEnd, allowMultiTag) {
		bodyEnd = p.lineStart
	}

	_, closeNewline, closeStandalone := p.handleStandalone(tagStart, tagEnd, false, allowMultiTag)
	closed := *frame
	p.stack[n-1] = sectionFrame{}
	p.stack = p.stack[:n-1]

	tkn, err := p.buildClosedToken(&closed, tagStart, bodyEnd, closeNewline, closeStandalone)
	if err != nil {
		return err
	}

	p.appendToken(tkn)
	return nil
}

func (p *parser) buildClosedToken(frame *sectionFrame, tagStart, bodyEnd int, closeNewline string, closeStandalone bool) (tkn Token, err error) {
	tmpl := makeTemplate(p.source, frame.tokens)
	switch frame.kind {
	case KindInvertedSection:
		return Token{
			Kind:            KindInvertedSection,
			Key:             frame.key,
			Standalone:      frame.standalone,
			CloseStandalone: closeStandalone,
			Template:        &tmpl,
		}, nil
	case KindSection:
		return Token{
			Kind:            KindSection,
			Key:             frame.key,
			Start:           frame.bodyStart,
			End:             tagStart,
			Standalone:      frame.standalone,
			CloseStandalone: closeStandalone,
			OpenDelim:       frame.openDelim,
			CloseDelim:      frame.closeDelim,
			Template:        &tmpl,
		}, nil
	case KindBlock:
		return p.buildBlockToken(frame, tmpl, bodyEnd, closeNewline, closeStandalone)
	case KindParent:
		return p.buildParentToken(frame, closeStandalone)
	default:
		return tkn, ErrInvalidSyntax
	}
}

func (p *parser) buildBlockToken(frame *sectionFrame, tmpl Template, bodyEnd int, closeNewline string, closeStandalone bool) (tkn Token, err error) {
	indent := frame.indent
	if frame.standalone && bodyEnd >= frame.bodyStart {
		rawBody := p.source[frame.bodyStart:bodyEnd]
		intrinsicIndent, hasContent := blockIndentation(rawBody)
		if hasContent {
			indent = intrinsicIndent
			if intrinsicIndent != "" {
				stripped := stripBlockIndentation(rawBody, intrinsicIndent)
				if tmpl, err = p.reparseBlock(stripped, frame.openDelim, frame.closeDelim); err != nil {
					return tkn, err
				}
			}
		}
	}

	return Token{
		Kind:            KindBlock,
		Key:             frame.key,
		Indent:          indent,
		Standalone:      frame.standalone,
		CloseStandalone: closeStandalone,
		CloseNewline:    closeNewline,
		Template:        &tmpl,
	}, nil
}

func (p *parser) buildParentToken(frame *sectionFrame, closeStandalone bool) (tkn Token, err error) {
	var parentTmpl *Template
	if !frame.dynamic {
		if p.partials == nil {
			p.partials = newPartialCache(p.baseDir, p.sourceMap, p.inMemory)
		}

		if parentTmpl, err = p.partials.load(frame.key); err != nil {
			return tkn, err
		}
	}

	return Token{
		Kind:            KindParent,
		Key:             frame.key,
		Path:            frame.dynamic && strings.Contains(frame.key, "."),
		Dynamic:         frame.dynamic,
		Indent:          frame.indent,
		Standalone:      frame.standalone,
		CloseStandalone: closeStandalone,
		Template:        parentTmpl,
		Blocks:          extractBlockOverrides(frame.tokens),
	}, nil
}

func (p *parser) reparseBlock(source []byte, openDelim, closeDelim string) (out Template, err error) {
	child := newParser(source, p.baseDir)
	child.partials = p.partials
	child.sourceMap = p.sourceMap
	child.inMemory = p.inMemory
	if openDelim != "" {
		child.openDelim = []byte(openDelim)
		child.closeDelim = []byte(closeDelim)
	}

	if err = child.parse(); err != nil {
		return out, err
	}

	return makeTemplate(source, child.tokens), nil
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

	indent, _, standalone := p.handleStandalone(tagStart, tagEnd, true, false)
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

	indent, _, standalone := p.handleStandalone(tagStart, tagEnd, true, false)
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

func (p *parser) handleStandalone(tagStart, tagEnd int, recordIndent, allowMultiTag bool) (indent, newline string, standalone bool) {
	if !p.lineClean {
		p.lineClean = false
		p.pos = tagEnd
		return "", "", false
	}

	nextPos, nl, ok := standaloneLineEnd(p.source, tagEnd)
	switch {
	case ok:
		if recordIndent && p.lineStart < tagStart {
			indent = string(p.source[p.lineStart:tagStart])
		}

		p.trimLineIndent(tagStart)
		p.pos = nextPos
		p.lineStart = nextPos
		p.lineClean = true
		return indent, nl, true
	case allowMultiTag && p.isRestOfLineStandalone(tagEnd):
		if recordIndent && p.lineStart < tagStart {
			indent = string(p.source[p.lineStart:tagStart])
		}

		p.trimLineIndent(tagStart)
		p.pos = tagEnd
		p.lineStart = tagEnd
		p.lineClean = true
		return indent, "", true
	default:
		p.lineClean = false
		p.pos = tagEnd
		return "", "", false
	}
}

func (p *parser) isLineStandaloneFrom(tagEnd int, allowMultiTag bool) (ok bool) {
	if _, _, endOK := standaloneLineEnd(p.source, tagEnd); endOK {
		return true
	}

	return allowMultiTag && p.isRestOfLineStandalone(tagEnd)
}

func (p *parser) isRestOfLineStandalone(pos int) (ok bool) {
	for pos < len(p.source) {
		pos = skipHorizontalWhitespace(p.source, pos)
		if pos == len(p.source) || p.source[pos] == '\n' {
			return true
		}

		if p.source[pos] == '\r' && pos+1 < len(p.source) && p.source[pos+1] == '\n' {
			return true
		}

		if !bytes.HasPrefix(p.source[pos:], p.openDelim) || isTripleMustacheAt(p.source, p.openDelim, p.closeDelim, pos) {
			return false
		}

		afterOpen := pos + len(p.openDelim)
		if afterOpen >= len(p.source) {
			return false
		}

		sigilIdx := skipTagWhitespace(p.source, afterOpen)
		if sigilIdx >= len(p.source) || bytes.IndexByte(p.source[afterOpen:sigilIdx], '\n') >= 0 {
			return false
		}

		switch p.source[sigilIdx] {
		case '!', '/', '<', '$':
		default:
			return false
		}

		rel := indexDelim(p.source[sigilIdx+1:], p.closeDelim)
		if rel < 0 {
			return false
		}

		if bytes.IndexByte(p.source[sigilIdx+1:sigilIdx+1+rel], '\n') >= 0 {
			return false
		}

		pos = sigilIdx + 1 + rel + len(p.closeDelim)
	}

	return true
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
