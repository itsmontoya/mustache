package mustache

import (
	"bytes"
	"errors"
	"fmt"
	"strconv"

	"github.com/itsmontoya/mustache/internal/buffer"
	"github.com/itsmontoya/mustache/internal/data"
	"github.com/itsmontoya/mustache/internal/syntax"
)

const maxPartialDepth = 1024

var (
	// ErrInvalidSyntax identifies invalid templates, including partial-file failures.
	ErrInvalidSyntax = errors.New("invalid syntax")

	// ErrForEachSet reports a repeated Renderer.ForEach call.
	ErrForEachSet = errors.New("ForEach has already been called for this renderer")

	// ErrUnsupportedType reports data that cannot be rendered.
	ErrUnsupportedType = errors.New("unsupported type provided")

	emptyPartials = map[string][]byte{}
)

// Parse parses source with baseDir as the directory for partial files.
func Parse(source []byte, baseDir string) (out *Template, err error) {
	var tree syntax.Template
	if tree, err = syntax.Parse(source, baseDir); err != nil {
		return nil, wrapSyntaxError(err)
	}

	out = newTemplate(tree)
	out.baseDir = baseDir
	return out, nil
}

// ParseWithPartials parses source using an in-memory map of partial templates.
func ParseWithPartials(source []byte, partials map[string][]byte) (out *Template, err error) {
	var tree syntax.Template
	if tree, err = syntax.ParseWithPartials(source, partials); err != nil {
		return nil, wrapSyntaxError(err)
	}

	out = newTemplate(tree)
	out.partials = partials
	out.inMemory = true
	return out, nil
}

func wrapSyntaxError(err error) (out error) {
	if err == syntax.ErrInvalidSyntax {
		return ErrInvalidSyntax
	}

	return fmt.Errorf("%w: %w", ErrInvalidSyntax, err)
}

func render(t *syntax.Template, a Marshaler, buf *bytes.Buffer, cache *data.Cache, parents []contextFrame, state renderState) (err error) {
	if a == nil {
		return ErrUnsupportedType
	}

	r := rp.Get()
	defer rp.Put(r)
	r.t = t
	r.buf = buf
	r.a = a
	r.cache = cache
	r.state = state
	if len(parents) > 0 {
		r.parents = append(r.parents[:0], parents...)
	}

	return a.MarshalMustache(r)
}

// renderReflected receives a context already resolved and checked by its caller.
func renderReflected(t *syntax.Template, v data.Value, buf *bytes.Buffer, cache *data.Cache, parents []contextFrame, state renderState) (err error) {
	if v.Provider() {
		return renderProvider(t, v, buf, cache, parents, state)
	}

	r := Renderer{
		t:     t,
		buf:   buf,
		cache: cache,
		value: v,
		state: state,
	}
	return r.renderWithParents(nil, parents)
}

func renderProvider(t *syntax.Template, v data.Value, buf *bytes.Buffer, cache *data.Cache, parents []contextFrame, state renderState) (err error) {
	a, valid := v.Interface().(Marshaler)
	if !valid {
		return ErrUnsupportedType
	}

	return render(t, a, buf, cache, parents, state)
}

func probeMarshaler(a Marshaler, key string) (val interface{}, found bool) {
	state := probeState{key: key}
	probe := Renderer{scalarMap: &state}
	if err := a.MarshalMustache(&probe); err != nil {
		return nil, false
	}

	return state.value, state.found
}

func writeEscaped[T ~string | ~[]byte](buf *bytes.Buffer, in T) {
	start, size := escapedSize(in)
	if start == -1 {
		switch value := interface{}(in).(type) {
		case []byte:
			buf.Write(value)
		default:
			buf.WriteString(string(in))
		}

		return
	}

	buf.Grow(size)
	out := buf.AvailableBuffer()[:size]
	switch value := interface{}(in).(type) {
	case []byte:
		copy(out, value)
	default:
		copy(out, string(in))
	}

	// Expand backward so input borrowed from the buffer can overlap the output.
	end := size
	for i := len(in) - 1; i >= start; i-- {
		replacement := escapedByte(out[i])
		switch replacement {
		case "":
			end--
			out[end] = out[i]
		default:
			end -= len(replacement)
			copy(out[end:], replacement)
		}
	}

	buf.Write(out)
}

// escapeTable is read-only after initialization.
var escapeTable = [256]string{
	'"': "&quot;", '&': "&amp;", '<': "&lt;", '>': "&gt;",
}

func escapedSize[T ~string | ~[]byte](in T) (start, size int) {
	start, size = -1, len(in)
	for i := 0; i < len(in); i++ {
		if rep := escapeTable[in[i]]; rep != "" {
			if start == -1 {
				start = i
			}
			size += len(rep) - 1
		}
	}

	return start, size
}

func escapedByte(b byte) (out string) {
	return escapeTable[b]
}

func getValueBytes(value interface{}, dst []byte) (b []byte, ok, invalid bool) {
	switch v := value.(type) {
	case []byte:
		return v, true, false
	case string:
		return append(dst, v...), true, false
	case int64:
		return strconv.AppendInt(dst, v, 10), true, false
	case int32:
		return strconv.AppendInt(dst, int64(v), 10), true, false
	case int16:
		return strconv.AppendInt(dst, int64(v), 10), true, false
	case int8:
		return strconv.AppendInt(dst, int64(v), 10), true, false
	case int:
		return strconv.AppendInt(dst, int64(v), 10), true, false
	case uint64:
		return strconv.AppendUint(dst, v, 10), true, false
	case uint32:
		return strconv.AppendUint(dst, uint64(v), 10), true, false
	case uint16:
		return strconv.AppendUint(dst, uint64(v), 10), true, false
	case uint8:
		return strconv.AppendUint(dst, uint64(v), 10), true, false
	case uint:
		return strconv.AppendUint(dst, uint64(v), 10), true, false
	case float64:
		return strconv.AppendFloat(dst, v, 'f', -1, 64), true, false
	case float32:
		return strconv.AppendFloat(dst, float64(v), 'f', -1, 32), true, false
	case bool:
		return strconv.AppendBool(dst, v), true, false
	case nil:
		return nil, false, false
	default:
		return nil, false, true
	}
}

func wrapValues[T any](values []T) (out []Marshaler) {
	out = make([]Marshaler, len(values))
	for i, v := range values {
		out[i] = Value{v}
	}

	return out
}

func templatePartialSettings(t *Template) (partials map[string][]byte, baseDir string, pool *buffer.Pool) {
	if t == nil {
		return nil, "", bp
	}

	pool = t.bp
	if pool == nil {
		pool = bp
	}

	if t.inMemory && t.partials == nil {
		return emptyPartials, t.baseDir, pool
	}

	return t.partials, t.baseDir, pool
}

func classifyLambda(val interface{}) (isNil, supported bool) {
	switch fn := val.(type) {
	case func() string:
		return fn == nil, true
	case func() (string, error):
		return fn == nil, true
	case func() interface{}:
		return fn == nil, true
	case func() (interface{}, error):
		return fn == nil, true
	case func(string) string:
		return fn == nil, true
	case func(string) (string, error):
		return fn == nil, true
	case func(string, func(string) (string, error)) (string, error):
		return fn == nil, true
	case func(string, func(string) string) string:
		return fn == nil, true
	default:
		return false, false
	}
}

func copyParents(parents []contextFrame) (out []contextFrame) {
	if len(parents) == 0 {
		return nil
	}

	out = make([]contextFrame, len(parents))
	copy(out, parents)
	return out
}

func renderSectionCallback(src, openDelim, closeDelim string, a Marshaler, value data.Value, cache *data.Cache, parents []contextFrame, state renderState) (out string, err error) {
	if len(src) == 0 {
		return "", nil
	}

	partials, baseDir, pool := templatePartialSettings(state.tmpl)
	var tmpl syntax.Template
	if tmpl, err = syntax.ParseWithDelimiters([]byte(src), openDelim, closeDelim, partials, baseDir); err != nil {
		return "", wrapSyntaxError(err)
	}

	lbuf := pool.Get()
	defer pool.Put(lbuf)

	state.indent = ""
	state.lineStart = nil
	state.partialDepth++

	switch {
	case a != nil:
		err = render(&tmpl, a, lbuf, cache, parents, state)
	default:
		err = renderReflected(&tmpl, value, lbuf, cache, parents, state)
	}

	if err != nil {
		return "", err
	}

	return lbuf.String(), nil
}

func callSectionRenderErr(
	fn func(string, func(string) (string, error)) (string, error),
	raw, openDelim, closeDelim string,
	a Marshaler,
	value data.Value,
	cache *data.Cache,
	parents []contextFrame,
	state renderState,
) (out string, err error) {
	savedParents := copyParents(parents)
	renderFn := func(src string) (string, error) {
		return renderSectionCallback(src, openDelim, closeDelim, a, value, cache, savedParents, state)
	}

	return fn(raw, renderFn)
}

func callSectionRender(
	fn func(string, func(string) string) string,
	raw, openDelim, closeDelim string,
	a Marshaler,
	value data.Value,
	cache *data.Cache,
	parents []contextFrame,
	state renderState,
) (out string, err error) {
	var renderErr error
	savedParents := copyParents(parents)
	renderFn := func(src string) string {
		if renderErr != nil {
			return ""
		}

		s, err := renderSectionCallback(src, openDelim, closeDelim, a, value, cache, savedParents, state)
		if err != nil {
			renderErr = err
			return ""
		}

		return s
	}

	out = fn(raw, renderFn)
	if renderErr != nil {
		return "", renderErr
	}

	return out, nil
}
