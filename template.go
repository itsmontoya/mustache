package mustache

import (
	"bytes"
	"reflect"
	"sync"

	"github.com/itsmontoya/mustache/internal/buffer"
	"github.com/itsmontoya/mustache/internal/data"
	"github.com/itsmontoya/mustache/internal/syntax"
)

const defaultBufferSize = 32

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
	tree            syntax.Template
	bp              *buffer.Pool
	cache           *data.Cache
	literalBytes    []byte
	literal         bool
	baseDir         string
	partials        map[string][]byte
	inMemory        bool
	dynamicPartials sync.Map
}

func (t *Template) renderData(value interface{}, buf *bytes.Buffer) (err error) {
	if a, matches := value.(Marshaler); matches {
		return render(&t.tree, a, buf, t.cache, nil, renderState{tmpl: t})
	}

	v, valid := t.cache.MakeValue(value).Indirect()
	if !valid {
		return ErrUnsupportedType
	}

	if _, valid = v.Empty(); !valid {
		return ErrUnsupportedType
	}

	return renderReflected(&t.tree, v, buf, t.cache, nil, renderState{tmpl: t})
}

func (t *Template) loadDynamicPartial(name string) (out *syntax.Template, ok bool, err error) {
	if t == nil {
		return nil, false, nil
	}

	if cached, found := t.dynamicPartials.Load(name); found {
		return cached.(*syntax.Template), true, nil
	}

	var tree syntax.Template
	switch t.inMemory {
	case true:
		src, found := t.partials[name]
		if !found {
			return nil, false, nil
		}

		if tree, err = syntax.ParseWithPartials(src, t.partials); err != nil {
			return nil, false, wrapSyntaxError(err)
		}
	default:
		if tree, err = syntax.ParsePartial(t.baseDir, name); err != nil {
			return nil, false, wrapSyntaxError(err)
		}
	}

	out = &tree
	actual, _ := t.dynamicPartials.LoadOrStore(name, out)
	return actual.(*syntax.Template), true, nil
}
