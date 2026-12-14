package mustache

import (
	"bytes"

	"github.com/itsmontoya/mustache/internal/syntax"
)

func newRenderer(t *Template, a Aficionado) (out *Renderer) {
	out = new(Renderer)
	out.t = &t.tree
	out.a = a
	out.buf = t.bp.Get()
	return out
}

// Renderer resolves template keys through an Aficionado provider.
type Renderer struct {
	t  *syntax.Template
	a  Aficionado
	as []Aficionado

	buf *bytes.Buffer
	get func(string) interface{}
}

func (r *Renderer) render() (err error) {
	for _, tkn := range r.t.Tokens {
		switch tt := tkn.(type) {
		case syntax.Text:
			r.buf.Write(r.t.Source[tt.Start:tt.End])
		case syntax.Value:
			err = r.processValue(tt)
		case syntax.Section:
			err = r.processSection(tt)
		case syntax.InvertedSection:
			err = r.processInvertedSection(tt)
		}

		if err != nil {
			return err
		}
	}

	return nil
}

func (r *Renderer) processValue(tkn syntax.Value) (err error) {
	if r.a == nil {
		return nil
	}

	v := r.get(tkn.Key)
	if s, ok := v.(string); ok {
		switch tkn.Escape {
		case true:
			writeEscaped(r.buf, s)
		default:
			r.buf.WriteString(s)
		}

		return nil
	}

	// Numeric values can be formatted directly into the unused output capacity.
	b, ok, invalid := getValueBytes(v, r.buf.AvailableBuffer())
	if invalid {
		return ErrUnsupportedType
	}

	if !ok {
		return nil
	}

	switch tkn.Escape {
	case true:
		writeEscaped(r.buf, b)
	default:
		r.buf.Write(b)
	}

	return nil
}

func (r *Renderer) processSection(tkn syntax.Section) (err error) {
	s, ok, invalid := r.resolveSection(tkn.Key)
	if invalid {
		return ErrUnsupportedType
	}

	if !ok {
		return nil
	}

	switch v := s.(type) {
	case Aficionado:
		return render(tkn.Template, v, r.buf)
	case []Aficionado:
		for _, a := range v {
			if err = render(tkn.Template, a, r.buf); err != nil {
				return err
			}
		}

		return nil
	case nil:
		return nil
	default:
		return ErrUnsupportedType
	}
}

func (r *Renderer) resolveSection(key string) (out interface{}, ok, invalid bool) {
	if r.as != nil {
		if key != "." {
			return nil, false, true
		}

		return r.as, true, false
	}

	var v interface{}
	switch key {
	case ".":
		v = r.a != nil
	default:
		if r.get == nil {
			return nil, false, true
		}

		v = r.get(key)
	}

	return getSection(r.a, v)
}

func (r *Renderer) processInvertedSection(tkn syntax.InvertedSection) (err error) {
	s, ok, invalid := r.resolveInvertedSection(tkn.Key)
	if invalid {
		return ErrUnsupportedType
	}

	if !ok {
		return nil
	}

	switch v := s.(type) {
	case Aficionado:
		return render(tkn.Template, v, r.buf)
	case []Aficionado, nil:
		return renderList(tkn.Template, nil, r.buf)
	default:
		return ErrUnsupportedType
	}
}

func (r *Renderer) resolveInvertedSection(key string) (out interface{}, ok, invalid bool) {
	var v interface{}
	switch {
	case r.a != nil:
		switch key {
		case ".":
			v = true
		default:
			v = r.get(key)
		}
	case key != ".":
		return nil, false, true
	default:
		v = r.as
	}

	return getInvertedSection(r.a, v)
}

// ForEach renders the template using fn to resolve each requested key.
func (r *Renderer) ForEach(fn func(string) interface{}) (err error) {
	if r.get != nil {
		return ErrForEachSet
	}

	r.get = fn
	return r.render()
}
