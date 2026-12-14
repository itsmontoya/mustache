package mustache

import (
	"bytes"

	"github.com/itsmontoya/mustache/internal/buffer"
	"github.com/itsmontoya/mustache/internal/syntax"
)

var bp = buffer.NewPool(32)

func newTemplate(tree syntax.Template) (out *Template) {
	out = new(Template)
	out.tree = tree
	out.bp = bp
	return out
}

// Template is a parsed template
type Template struct {
	tree syntax.Template
	bp   *buffer.Pool
}

func (t *Template) setBaseLen(baseLen int) {
	if baseLen == -1 {
		baseLen = len(t.tree.Source)
	}

	if v := baseLen * 130 / 100; v < 32 {
		t.bp = bp
	} else {
		t.bp = buffer.NewPool(v)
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
		return true, render(&t.tree, st, buf)
	case nil:
		return true, renderList(&t.tree, nil, buf)
	case []Aficionado:
		return true, renderList(&t.tree, st, buf)
	default:
		return false, ErrUnsupportedType
	}
}
