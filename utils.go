package mustache

import (
	"bytes"
	"fmt"
	"strconv"

	"github.com/itsmontoya/mustache/internal/data"
	"github.com/itsmontoya/mustache/internal/syntax"
)

// Parse parses source with baseDir as the directory for partial files.
func Parse(source []byte, baseDir string) (out *Template, err error) {
	var tree syntax.Template
	if tree, err = syntax.Parse(source, baseDir); err != nil {
		if err == syntax.ErrInvalidSyntax {
			return nil, ErrInvalidSyntax
		}

		return nil, fmt.Errorf("%w: %w", ErrInvalidSyntax, err)
	}

	return newTemplate(tree), nil
}

// Render is an unimplemented legacy helper.
//
// Deprecated: Use Parse and NewEncoder(w).Encode(tmpl, data).
func Render(_, _, _ interface{}) (err error) {
	return nil
}

func render(t *syntax.Template, a Aficionado, buf *bytes.Buffer, cache *data.Cache) (err error) {
	if a == nil {
		return ErrUnsupportedType
	}

	r := rp.Get()
	defer rp.Put(r)
	r.t = t
	r.buf = buf
	r.a = a
	r.cache = cache
	return a.MarshalMustache(r)
}

func renderReflected(t *syntax.Template, v data.Value, buf *bytes.Buffer, cache *data.Cache) (err error) {
	var ok bool
	if v, ok = v.Indirect(); !ok {
		return ErrUnsupportedType
	}

	if v.Provider() {
		a, valid := v.Interface().(Aficionado)
		if !valid {
			return ErrUnsupportedType
		}

		return render(t, a, buf, cache)
	}

	if _, ok = v.Empty(); !ok {
		return ErrUnsupportedType
	}

	r := rp.Get()
	defer rp.Put(r)
	r.t = t
	r.buf = buf
	r.cache = cache
	r.value = v
	return r.render(nil)
}

func writeEscaped[T ~string | ~[]byte](buf *bytes.Buffer, in T) {
	var start int
	for i := 0; i < len(in); i++ {
		var replacement string
		switch in[i] {
		case '\'':
			replacement = "&#39;"
		case '"':
			replacement = "&#34;"
		case '&':
			replacement = "&#38;"
		case '<':
			replacement = "&#60;"
		case '>':
			replacement = "&#62;"
		default:
			continue
		}

		buf.WriteString(string(in[start:i]))
		buf.WriteString(replacement)
		start = i + 1
	}

	buf.WriteString(string(in[start:]))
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

func wrapValues[T any](values []T) (out []Aficionado) {
	out = make([]Aficionado, len(values))
	for i, v := range values {
		out[i] = Value{v}
	}

	return out
}
