package mustache

import "bytes"

func newRenderer(t *Template, a Aficionado) (out *Renderer) {
	out = new(Renderer)
	out.t = t
	out.a = a
	out.buf = t.bp.Get()
	return out
}

// Renderer resolves template keys through an Aficionado provider.
type Renderer struct {
	t  *Template
	a  Aficionado
	as []Aficionado

	buf *bytes.Buffer
	get func(string) interface{}
}

func (r *Renderer) render() (err error) {
	for _, tkn := range r.t.tkns {
		switch tt := tkn.(type) {
		case tmplToken:
			r.buf.Write(r.t.tmpl[tt.start:tt.end])
		case valToken:
			err = r.processValue(tt)
		case sectionToken:
			err = r.processSection(tt)
		case invertedSectionToken:
			err = r.processInvertedSection(tt)
		}

		if err != nil {
			break
		}
	}

	return err
}

func (r *Renderer) processValue(tkn valToken) (err error) {
	if r.a == nil {
		return nil
	}

	b, ok, invalid := getValueBytes(r.get(tkn.key))
	if invalid {
		return ErrUnsupportedType
	}

	if !ok {
		return nil
	}

	switch tkn.escape {
	case true:
		writeEscaped(r.buf, b)
	default:
		r.buf.Write(b)
	}

	return nil
}

func (r *Renderer) processSection(tkn sectionToken) (err error) {
	var (
		s       section
		ok      bool
		invalid bool
	)

	if r.as != nil {
		if tkn.key == "." {
			s = r.as
		} else {
			err = ErrUnsupportedType
			return err
		}
	} else {
		var v interface{}
		if tkn.key == "." {
			v = r.a != nil
		} else {
			if r.get == nil {
				return ErrUnsupportedType
			}

			v = r.get(tkn.key)
		}

		if s, ok, invalid = getSection(r.a, v); invalid {
			return ErrUnsupportedType
		} else if !ok {
			return err
		}
	}

	switch st := s.(type) {
	case Aficionado:
		err = tkn.t.render(st, r.buf)
	case []Aficionado:
		for _, a := range st {
			if err = tkn.t.render(a, r.buf); err != nil {
				return err
			}
		}

	case nil:

	default:
		err = ErrUnsupportedType
	}

	return err
}

func (r *Renderer) processInvertedSection(tkn invertedSectionToken) (err error) {
	var (
		v       interface{}
		s       section
		ok      bool
		invalid bool
	)

	if r.a != nil {
		if tkn.key == "." {
			v = r.a != nil
		} else {
			v = r.get(tkn.key)
		}
	} else {
		if tkn.key != "." {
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
		err = tkn.t.render(st, r.buf)
	case []Aficionado, nil:
		err = tkn.t.renderList(nil, r.buf)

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
