package mustache

import (
	"bytes"
	"fmt"
	"strconv"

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

func render(t *syntax.Template, a Aficionado, buf *bytes.Buffer) (err error) {
	if a == nil {
		return ErrUnsupportedType
	}

	r := rp.Get()
	defer rp.Put(r)
	r.t = t
	r.buf = buf
	r.a = a
	return a.MarshalMustache(r)
}

func renderList(t *syntax.Template, as []Aficionado, buf *bytes.Buffer) (err error) {
	r := rp.Get()
	defer rp.Put(r)
	r.t = t
	r.buf = buf
	r.as = as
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

func getAficionado(parent Aficionado, value interface{}) (a Aficionado, ok, invalid bool) {
	switch v := value.(type) {
	case Aficionado:
		return v, true, false
	case bool:
		switch v {
		case true:
			return parent, true, false
		default:
			return nil, true, false
		}
	case map[string]string:
		return StringMap(v), true, false
	case map[string]interface{}:
		return InterfaceMap(v), true, false
	case map[string][]byte:
		return BytesMap(v), true, false
	case nil:
		return nil, false, false
	default:
		return nil, false, true
	}
}

func getSection(parent Aficionado, value interface{}) (s interface{}, ok, invalid bool) {
	if value == nil {
		return nil, false, false
	}

	if a, valid, _ := getAficionado(parent, value); valid {
		return a, true, false
	}

	switch v := value.(type) {
	case []Aficionado:
		return v, true, false
	case []interface{}:
		var values []Aficionado
		if values, ok, invalid = getAficionados(parent, v); !ok || invalid {
			return nil, ok, invalid
		}

		return values, true, false
	case []byte:
		return ByteSlice(v).Values(), true, false
	case []string:
		return StringSlice(v).Values(), true, false
	case []int64:
		return Int64Slice(v).Values(), true, false
	case []int32:
		return Int32Slice(v).Values(), true, false
	case []int:
		return IntSlice(v).Values(), true, false
	case []float64:
		return Float64Slice(v).Values(), true, false
	case []float32:
		return Float32Slice(v).Values(), true, false
	default:
		return nil, false, true
	}
}

func getAficionados(parent Aficionado, values []interface{}) (out []Aficionado, ok, invalid bool) {
	var a Aficionado
	out = make([]Aficionado, len(values))
	for i, v := range values {
		if a, ok, invalid = getAficionado(parent, v); !ok || invalid {
			return nil, ok, invalid
		}

		out[i] = a
	}

	return out, true, false
}

func wrapValues[T any](values []T) (out []Aficionado) {
	out = make([]Aficionado, len(values))
	for i, v := range values {
		out[i] = Value{v}
	}

	return out
}

func getInvertedSection(parent Aficionado, value interface{}) (s interface{}, ok, invalid bool) {
	var empty bool
	switch v := value.(type) {
	case bool:
		empty = !v
	case string:
		empty = len(v) == 0
	case map[string]string:
		empty = len(v) == 0
	case map[string]interface{}:
		empty = len(v) == 0
	case map[string][]byte:
		empty = len(v) == 0
	case []string:
		empty = len(v) == 0
	case []int64:
		empty = len(v) == 0
	case []int32:
		empty = len(v) == 0
	case []int:
		empty = len(v) == 0
	case []float64:
		empty = len(v) == 0
	case []float32:
		empty = len(v) == 0
	case []byte:
		empty = len(v) == 0
	case []interface{}:
		empty = len(v) == 0
	case []Aficionado:
		empty = len(v) == 0
	case Aficionado:
		return nil, false, false
	case nil:
		return nil, true, false
	default:
		return nil, false, true
	}

	switch empty {
	case true:
		return parent, true, false
	default:
		return nil, false, false
	}
}
