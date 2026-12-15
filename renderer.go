package mustache

import (
	"bytes"
	"reflect"

	"github.com/itsmontoya/mustache/internal/data"
	"github.com/itsmontoya/mustache/internal/syntax"
)

func newRenderer(t *Template, a Marshaler) (out *Renderer) {
	out = new(Renderer)
	out.t = &t.tree
	out.a = a
	out.cache = t.cache
	out.buf = t.bp.Get()
	return out
}

// Renderer resolves template keys through a Marshaler provider or cached reflection.
type Renderer struct {
	t     *syntax.Template
	a     Marshaler
	value data.Value
	cache *data.Cache
	// scalarMap keeps typed adapters off the interface-valued scalar lookup path.
	scalarMap interface{}

	buf        *bytes.Buffer
	forEachSet bool
}

func (r *Renderer) render(get func(string) interface{}) (err error) {
	for i := range r.t.Tokens {
		tkn := &r.t.Tokens[i]
		switch tkn.Kind {
		case syntax.KindText:
			r.buf.Write(r.t.Source[tkn.Start:tkn.End])
		case syntax.KindValue:
			err = r.processValue(tkn, get)
		case syntax.KindSection:
			err = r.processSection(tkn, get)
		case syntax.KindInvertedSection:
			err = r.processInvertedSection(tkn, get)
		case syntax.KindPartial:
			err = r.renderContext(tkn.Template)
		}

		if err != nil {
			return err
		}
	}

	return nil
}

func (r *Renderer) renderValue(v data.Value) (err error) {
	var ok bool
	if v, ok = v.Indirect(); !ok {
		return ErrUnsupportedType
	}

	if v.Provider() {
		a, valid := v.Interface().(Marshaler)
		if !valid {
			return ErrUnsupportedType
		}
		r.a = a
		r.forEachSet = false
		r.scalarMap = nil
		r.value = data.Value{}
		return a.MarshalMustache(r)
	}
	// Clear callback state when a list switches back to reflected items.
	if r.a != nil {
		r.a = nil
		r.forEachSet = false
		r.scalarMap = nil
	}

	if _, ok = v.Empty(); !ok {
		return ErrUnsupportedType
	}

	r.value = v
	return r.render(nil)
}

func (r *Renderer) processValue(tkn *syntax.Token, get func(string) interface{}) (err error) {
	if get == nil {
		if !tkn.Path && r.value.Kind() == reflect.Map {
			return r.processMapValue(tkn)
		}
		return r.writeReflected(tkn, r.value.LookupResolved(tkn.Key))
	}

	switch m := r.scalarMap.(type) {
	case StringMap:
		r.writeString(m[tkn.Key], tkn.Escape)
		return nil
	case BytesMap:
		r.writeBytes(m[tkn.Key], tkn.Escape)
		return nil
	}

	return r.writeValue(tkn, get(tkn.Key))
}

func (r *Renderer) processMapValue(tkn *syntax.Token) (err error) {
	switch m := r.value.Interface().(type) {
	case map[string]interface{}:
		return r.writeValue(tkn, m[tkn.Key])
	case map[string]string:
		r.writeString(m[tkn.Key], tkn.Escape)
		return nil
	case map[string][]byte:
		r.writeBytes(m[tkn.Key], tkn.Escape)
		return nil
	}
	return r.writeReflected(tkn, r.value.LookupResolved(tkn.Key))
}

func (r *Renderer) writeValue(tkn *syntax.Token, value interface{}) (err error) {
	if s, ok := value.(string); ok {
		r.writeString(s, tkn.Escape)

		return nil
	}

	// Keep built-in provider scalars on the allocation-free formatting path.
	b, ok, invalid := getValueBytes(value, r.buf.AvailableBuffer())
	if invalid {
		return r.writeReflected(tkn, r.cache.MakeValue(value))
	}

	if !ok {
		return nil
	}

	r.writeBytes(b, tkn.Escape)
	return nil
}

func (r *Renderer) writeReflected(tkn *syntax.Token, v data.Value) (err error) {
	var ok bool
	if v, ok = v.Indirect(); !ok || v.Provider() {
		return ErrUnsupportedType
	}

	if s, found := v.String(); found {
		r.writeString(s, tkn.Escape)

		return nil
	}

	var b []byte
	if b, ok = v.Append(r.buf.AvailableBuffer()); !ok {
		return ErrUnsupportedType
	}

	r.writeBytes(b, tkn.Escape)
	return nil
}

func (r *Renderer) writeString(s string, escape bool) {
	switch escape {
	case true:
		writeEscaped(r.buf, s)
	default:
		r.buf.WriteString(s)
	}
}

func (r *Renderer) writeBytes(b []byte, escape bool) {
	switch escape {
	case true:
		writeEscaped(r.buf, b)
	default:
		r.buf.Write(b)
	}
}

func (r *Renderer) lookup(key string, get func(string) interface{}) (out data.Value, err error) {
	if get != nil {
		switch key {
		case ".":
			return r.cache.MakeValue(r.a), nil
		default:
			return r.cache.MakeValue(get(key)), nil
		}
	}

	if key != "." && r.value.Kind() != reflect.Struct && r.value.Kind() != reflect.Map {
		return out, ErrUnsupportedType
	}

	return r.value.LookupResolved(key), nil
}

func (r *Renderer) processSection(tkn *syntax.Token, get func(string) interface{}) (err error) {
	var v data.Value
	if v, err = r.lookup(tkn.Key, get); err != nil {
		return err
	}

	var ok bool
	if v, ok = v.Indirect(); !ok {
		return ErrUnsupportedType
	}

	if v.Provider() {
		return renderReflected(tkn.Template, v, r.buf, r.cache)
	}

	empty, supported := v.Empty()
	if !supported {
		return ErrUnsupportedType
	}

	if empty {
		return nil
	}

	switch v.Kind() {
	case reflect.Bool:
		return r.renderContext(tkn.Template)
	case reflect.Array, reflect.Slice:
		return r.renderList(tkn.Template, v)
	default:
		return renderReflected(tkn.Template, v, r.buf, r.cache)
	}
}

func (r *Renderer) renderList(t *syntax.Template, v data.Value) (err error) {
	child := rp.Get()
	defer rp.Put(child)
	child.t = t
	child.buf = r.buf
	child.cache = r.cache
	for i := 0; i < v.Len(); i++ {
		if err = child.renderValue(v.Index(i)); err != nil {
			return err
		}
	}

	return nil
}

func (r *Renderer) processInvertedSection(tkn *syntax.Token, get func(string) interface{}) (err error) {
	var v data.Value
	if v, err = r.lookup(tkn.Key, get); err != nil {
		return err
	}

	var ok bool
	if v, ok = v.Indirect(); !ok {
		return ErrUnsupportedType
	}

	if v.Provider() {
		return nil
	}

	empty, supported := v.Empty()
	if !supported {
		return ErrUnsupportedType
	}

	if !empty {
		return nil
	}

	return r.renderContext(tkn.Template)
}

func (r *Renderer) renderContext(t *syntax.Template) (err error) {
	if r.a != nil {
		return render(t, r.a, r.buf, r.cache)
	}

	return renderReflected(t, r.value, r.buf, r.cache)
}

// ForEach renders the template using fn to resolve each requested key.
func (r *Renderer) ForEach(fn func(string) interface{}) (err error) {
	return r.forEach(fn, nil)
}

func (r *Renderer) forEach(fn func(string) interface{}, scalarMap interface{}) (err error) {
	if r.forEachSet {
		return ErrForEachSet
	}

	r.forEachSet = fn != nil
	r.scalarMap = scalarMap
	// Keep provider callbacks on the stack instead of retaining them in the pool.
	return r.render(fn)
}
