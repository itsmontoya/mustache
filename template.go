package mustache

import (
	"bytes"

	"github.com/itsmontoya/mustache/internal/buffer"
	"github.com/itsmontoya/mustache/internal/syntax"
)

const (
	defaultBufferSize   = 32
	bufferGrowthPercent = 130
)

var bp = buffer.NewPool(defaultBufferSize)

func newTemplate(tree syntax.Template) (out *Template) {
	out = new(Template)
	out.tree = tree
	out.bp = bp
	return out
}

// Template holds parsed syntax and reusable rendering buffers.
type Template struct {
	tree syntax.Template
	bp   *buffer.Pool
}

func (t *Template) setBaseLen(baseLen int) {
	if baseLen == -1 {
		baseLen = len(t.tree.Source)
	}

	size := baseLen * bufferGrowthPercent / 100
	switch {
	case size < defaultBufferSize:
		t.bp = bp
	default:
		t.bp = buffer.NewPool(size)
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
		s       interface{}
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
