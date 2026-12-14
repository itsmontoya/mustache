package syntax

import (
	"bytes"
	"io"
	"os"
	"path"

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

	lwrCaseStart = 'a'
	lwrCaseEnd   = 'z'
	uprCaseStart = 'A'
	uprCaseEnd   = 'Z'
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
	stateInvertedSectionStart
	stateInvertedSectionOpen
	stateInvertedSectionEnd
	stateInvertedSectionClosing
	stateTmplStart
	stateTmplOpen
	stateTmplEnd
	stateTmplClosing
	stateError
)

func newParser(source []byte, baseDir string) (out *parser) {
	out = new(parser)
	out.kbuf = bp.Get()
	out.tmpl = source
	out.fp = baseDir
	return out
}

type parser struct {
	kbuf *bytes.Buffer

	tmpl  []byte
	state uint8

	idx    int
	start  int
	kstart int

	tkns []Token

	fp string // Filepath
}

func (p *parser) parse() (err error) {
	var v byte
	for ; p.idx < len(p.tmpl); p.idx++ {
		v = p.tmpl[p.idx]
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

		case stateInvertedSectionStart:
			p.invertedSectionStart(v)
		case stateInvertedSectionOpen:
			p.invertedSectionOpen(v)
		case stateInvertedSectionEnd:
			p.invertedSectionEnd(v)
		case stateInvertedSectionClosing:
			p.invertedSectionClosing(v)

		case stateTmplStart:
			p.tmplStart(v)
		case stateTmplOpen:
			p.tmplOpen(v)
		case stateTmplEnd:
			p.tmplEnd(v)
		case stateTmplClosing:
			p.tmplClosing(v)

		case stateError:
			err = ErrInvalidSyntax
			goto END
		}
	}

	if p.state == stateError {
		err = ErrInvalidSyntax
		goto END
	}

	if p.start > -1 {
		p.tkns = append(p.tkns, Text{
			Start: p.start,
			End:   len(p.tmpl),
		})
	}

END:
	bp.Put(p.kbuf)
	p.kbuf = nil
	p.tmpl = nil
	return err
}

func (p *parser) rootStart(b byte) {
	if p.start == -1 {
		p.start = p.idx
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

	p.tkns = append(p.tkns, Text{
		Start: p.start,
		End:   p.idx - 1,
	})

	p.state = stateContainerOpen
}

func (p *parser) containerOpen(b byte) {
	switch {
	case isWhiteSpace(b):
	case isChar(b), b == charPeriod:
		p.kstart = p.idx
		p.state = stateValueOpen
	case b == charLCurly:
		p.state = stateUnescapedValueStart
	case b == charPound:
		p.state = stateSectionStart
	case b == charCaret:
		p.state = stateInvertedSectionStart
	case b == charGreaterThan:
		p.state = stateTmplStart

	default:
		p.state = stateError
	}
}

func (p *parser) valueOpen(b byte) {
	switch {
	case isChar(b):
	case b == charPeriod:
	case isWhiteSpace(b):
		p.kbuf.Write(p.tmpl[p.kstart:p.idx])
		p.state = stateValueEnd
	case b == charRCurly:
		p.kbuf.Write(p.tmpl[p.kstart:p.idx])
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

	p.tkns = append(p.tkns, Value{
		Key:    p.kbuf.String(),
		Escape: escape,
	})

	p.kbuf.Reset()
	p.start = -1
	p.kstart = -1
	p.state = stateRootStart
}

func (p *parser) unescapedValueStart(b byte) {
	switch {
	case isWhiteSpace(b):
	case isChar(b):
		p.kstart = p.idx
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
		p.kbuf.Write(p.tmpl[p.kstart:p.idx])
		p.state = stateUnescapedValueEnd
	case b == charRCurly:
		p.kbuf.Write(p.tmpl[p.kstart:p.idx])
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
	if b == charRCurly {
		p.state = stateUnescapedValueClosingB
	} else {
		p.state = stateError
	}
}

func (p *parser) sectionStart(b byte) {
	switch {
	case isChar(b), b == charPeriod:
		p.state = stateSectionOpen
		p.kstart = p.idx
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
		p.kbuf.Write(p.tmpl[p.kstart:p.idx])
		p.state = stateSectionEnd
	case b == charRCurly:
		p.kbuf.Write(p.tmpl[p.kstart:p.idx])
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

	p.idx++
	var ss, se int
	if ss, se = findSectionEnd(p.tmpl[p.idx:]); se == -1 {
		p.state = stateError
		return
	}

	var (
		st  Template
		err error
	)

	if st, err = Parse(p.tmpl[p.idx:p.idx+ss], p.fp); err != nil {
		p.state = stateError
		return
	}

	p.tkns = append(p.tkns, Section{
		Key:      p.kbuf.String(),
		Template: &st,
	})
	p.idx += se

	p.kbuf.Reset()
	p.start = -1
	p.kstart = -1
	p.state = stateRootStart
}

func (p *parser) invertedSectionStart(b byte) {
	switch {
	case isChar(b), b == charPeriod:
		p.state = stateInvertedSectionOpen
		p.kstart = p.idx
	case isWhiteSpace(b):
	default:
		p.state = stateError
	}
}

func (p *parser) invertedSectionOpen(b byte) {
	switch {
	case isChar(b):
	case b == charPeriod:
	case isWhiteSpace(b):
		p.kbuf.Write(p.tmpl[p.kstart:p.idx])
		p.state = stateInvertedSectionEnd
	case b == charRCurly:
		p.kbuf.Write(p.tmpl[p.kstart:p.idx])
		p.state = stateInvertedSectionClosing
	default:
		p.state = stateError
	}
}

func (p *parser) invertedSectionEnd(b byte) {
	switch {
	case b == charRCurly:
		p.state = stateInvertedSectionClosing
	case isWhiteSpace(b):
	default:
		p.state = stateError
	}
}

func (p *parser) invertedSectionClosing(b byte) {
	if b != charRCurly {
		p.state = stateError
		return
	}

	p.idx++
	var ss, se int
	if ss, se = findSectionEnd(p.tmpl[p.idx:]); se == -1 {
		p.state = stateError
		return
	}

	var (
		st  Template
		err error
	)

	if st, err = Parse(p.tmpl[p.idx:p.idx+ss], p.fp); err != nil {
		p.state = stateError
		return
	}

	p.tkns = append(p.tkns, InvertedSection{
		Key:      p.kbuf.String(),
		Template: &st,
	})
	p.idx += se

	p.kbuf.Reset()
	p.start = -1
	p.kstart = -1
	p.state = stateRootStart
}

func (p *parser) tmplStart(b byte) {
	switch {
	case isChar(b), b == charPeriod:
		p.state = stateTmplOpen
		p.kstart = p.idx
	case isWhiteSpace(b):
	default:
		p.state = stateError
	}
}

func (p *parser) tmplOpen(b byte) {
	switch {
	case isChar(b), b == charPeriod, b == charFSlash:
	case isWhiteSpace(b):
		p.kbuf.Write(p.tmpl[p.kstart:p.idx])
		p.state = stateTmplEnd
	case b == charRCurly:
		p.kbuf.Write(p.tmpl[p.kstart:p.idx])
		p.state = stateTmplClosing
	default:
		p.state = stateError
	}
}

func (p *parser) tmplEnd(b byte) {
	switch {
	case b == charRCurly:
		p.state = stateTmplClosing
	case isWhiteSpace(b):
	default:
		p.state = stateError
	}
}

func (p *parser) tmplClosing(b byte) {
	if b != charRCurly {
		p.state = stateError
		return
	}

	var (
		f     *os.File
		st    Section
		child Template
		err   error

		buf = bp.Get() // We are not going to return this to the pool until we copy the bytes properly
	)

	if f, err = os.Open(path.Join(p.fp, p.kbuf.String())); err != nil {
		p.state = stateError
		goto END
	}

	io.Copy(buf, f)

	st.Key = "."
	if child, err = Parse(buf.Bytes(), p.fp); err != nil {
		p.state = stateError
		goto END
	}

	st.Template = &child
	p.tkns = append(p.tkns, st)
	p.state = stateRootStart

END:
	if f != nil {
		f.Close()
	}

	p.kbuf.Reset()
	p.start = -1
	p.kstart = -1
}
