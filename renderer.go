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
			break
		}
	}

	return err
}

func (r *Renderer) processValue(tkn syntax.Value) (err error) {
	if r.a == nil {
		return nil
	}

	b, ok, invalid := getValueBytes(r.get(tkn.Key))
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
	var (
		s       section
		ok      bool
		invalid bool
	)

	if r.as != nil {
		if tkn.Key == "." {
			s = r.as
		} else {
			err = ErrUnsupportedType
			return err
		}
	} else {
		var v interface{}
		if tkn.Key == "." {
			v = r.a != nil
		} else {
			if r.get == nil {
				return ErrUnsupportedType
			}

			v = r.get(tkn.Key)
		}

		if s, ok, invalid = getSection(r.a, v); invalid {
			return ErrUnsupportedType
		} else if !ok {
			return err
		}
	}

	switch st := s.(type) {
	case Aficionado:
		err = render(tkn.Template, st, r.buf)
	case []Aficionado:
		for _, a := range st {
			if err = render(tkn.Template, a, r.buf); err != nil {
				return err
			}
		}

	case nil:

	default:
		err = ErrUnsupportedType
	}

	return err
}

func (r *Renderer) processInvertedSection(tkn syntax.InvertedSection) (err error) {
	var (
		v       interface{}
		s       section
		ok      bool
		invalid bool
	)

	if r.a != nil {
		if tkn.Key == "." {
			v = r.a != nil
		} else {
			v = r.get(tkn.Key)
		}
	} else {
		if tkn.Key != "." {
			err = ErrUnsupportedType
			return err
		}

		v = r.as
	}

	if s, ok, invalid = getInvertedSection(r.a, v); invalid {
		return ErrUnsupportedType
	} else if !ok {
		return err
	}

	switch st := s.(type) {
	case Aficionado:
		err = render(tkn.Template, st, r.buf)
	case []Aficionado, nil:
		err = renderList(tkn.Template, nil, r.buf)

	default:
		err = ErrUnsupportedType
	}

	return err
}

// ForEach renders the template using fn to resolve each requested key.
func (r *Renderer) ForEach(fn func(string) interface{}) (err error) {
	if r.get != nil {
		return ErrForEachSet
	}

	r.get = fn
	return r.render()
}

type section interface{}
