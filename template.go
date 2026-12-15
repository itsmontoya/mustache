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
	out.cache = data.NewCache(reflect.TypeFor[Marshaler]())
	switch len(tree.Tokens) {
	case 0:
		out.literal = true
	case 1:
		if tree.Tokens[0].Kind == syntax.KindText {
			out.literal = true
			out.literalBytes = tree.Source[tree.Tokens[0].Start:tree.Tokens[0].End]
		}
	}

	return out
}

// Template holds parsed syntax and reusable rendering buffers.
type Template struct {
	tree         syntax.Template
	bp           *buffer.Pool
	cache        *data.Cache
	literalBytes []byte
	literal      bool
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

func (t *Template) renderData(value interface{}, buf *bytes.Buffer) (err error) {
	if a, matches := value.(Marshaler); matches {
		return render(&t.tree, a, buf, t.cache)
	}

	v, valid := t.cache.MakeValue(value).Indirect()
	if !valid {
		return ErrUnsupportedType
	}

	if _, valid = v.Empty(); !valid {
		return ErrUnsupportedType
	}

	return renderReflected(&t.tree, v, buf, t.cache)
}
