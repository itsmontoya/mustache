package mustache

import (
	"bytes"
	"reflect"

	"github.com/itsmontoya/mustache/internal/buffer"
	"github.com/itsmontoya/mustache/internal/data"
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
	out.cache = data.NewCache(reflect.TypeFor[Aficionado]())
	return out
}

// Template holds parsed syntax and reusable rendering buffers.
type Template struct {
	tree  syntax.Template
	bp    *buffer.Pool
	cache *data.Cache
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

func (t *Template) renderData(value interface{}, buf *bytes.Buffer) (ok bool, err error) {
	if a, matches := value.(Aficionado); matches {
		return true, render(&t.tree, a, buf, t.cache)
	}

	v, valid := t.cache.MakeValue(value).Indirect()
	if !valid {
		return false, ErrUnsupportedType
	}

	if _, valid = v.Empty(); !valid {
		return false, ErrUnsupportedType
	}

	return true, renderReflected(&t.tree, v, buf, t.cache)
}
