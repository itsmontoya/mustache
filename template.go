package mustache

import "bytes"

func newTemplate(tmpl []byte, tkns tokens) (out *Template) {
	out = new(Template)
	out.tmpl = tmpl
	out.tkns = tkns
	out.bp = bp
	return out
}

// Template is a parsed template
type Template struct {
	tmpl []byte
	tkns tokens

	bp *bufferPool
}

func (t *Template) setBaseLen(baseLen int) {
	if baseLen == -1 {
		baseLen = len(t.tmpl)
	}

	if v := baseLen * 130 / 100; v < 32 {
		t.bp = bp
	} else {
		t.bp = newBufferPool(v)
	}
}

// Render delivers output through a callback whose bytes are borrowed until it returns.
// The callback may receive partial output when rendering returns an error.
//
// Deprecated: Use NewEncoder(w).Encode(t, data).
func (t *Template) Render(data interface{}, fn func([]byte)) (err error) {
	buf := t.bp.Get()
	defer t.bp.Put(buf)
	ok, err := t.renderData(data, buf)
	if ok {
		fn(buf.Bytes())
	}

	return err
}

func (t *Template) renderData(data interface{}, buf *bytes.Buffer) (ok bool, err error) {
	var (
		s       section
		invalid bool
	)

	if s, ok, invalid = getSection(nil, data); invalid {
		return false, ErrUnsupportedType
	}

	if !ok && data != nil {
		return false, nil
	}

	switch st := s.(type) {
	case Aficionado:
		return true, t.render(st, buf)
	case nil:
		return true, t.renderList(nil, buf)
	case []Aficionado:
		return true, t.renderList(st, buf)
	default:
		return false, ErrUnsupportedType
	}
}

func (t *Template) render(a Aficionado, buf *bytes.Buffer) (err error) {
	r := rp.Get()
	defer rp.Put(r)
	r.t = t
	r.buf = buf
	r.a = a
	return a.MarshalMustache(r)
}

func (t *Template) renderList(as []Aficionado, buf *bytes.Buffer) (err error) {
	r := rp.Get()
	defer rp.Put(r)
	r.t = t
	r.buf = buf
	r.as = as
	return r.render()
}
