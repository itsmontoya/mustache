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

func render(t *syntax.Template, a Marshaler, buf *bytes.Buffer, cache *data.Cache) (err error) {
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

// renderReflected receives a context already resolved and checked by its caller.
func renderReflected(t *syntax.Template, v data.Value, buf *bytes.Buffer, cache *data.Cache) (err error) {
	if v.Provider() {
		return renderProvider(t, v, buf, cache)
	}

	r := rp.Get()
	defer rp.Put(r)
	r.t = t
	r.buf = buf
	r.cache = cache
	r.value = v
	return r.render(nil)
}

func renderProvider(t *syntax.Template, v data.Value, buf *bytes.Buffer, cache *data.Cache) (err error) {
	a, valid := v.Interface().(Marshaler)
	if !valid {
		return ErrUnsupportedType
	}

	return render(t, a, buf, cache)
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

func escapedSize[T ~string | ~[]byte](in T) (start, size int) {
	start, size = -1, len(in)
	for i := 0; i < len(in); i++ {
		switch in[i] {
		case '\'', '"', '&', '<', '>':
			if start == -1 {
				start = i
			}

			size += 4
		}
	}

	return start, size
}

func escapedByte(b byte) (out string) {
	switch b {
	case '\'':
		return "&#39;"
	case '"':
		return "&#34;"
	case '&':
		return "&#38;"
	case '<':
		return "&#60;"
	case '>':
		return "&#62;"
	default:
		return ""
	}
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
