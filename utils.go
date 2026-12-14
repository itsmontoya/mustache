package mustache

import (
	"bytes"
	"fmt"
	"strconv"

	"github.com/itsmontoya/mustache/internal/syntax"
)

func writeEscaped(buf *bytes.Buffer, in []byte) {
	var start int
	for i, b := range in {
		var replacement string
		switch b {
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

		buf.Write(in[start:i])
		buf.WriteString(replacement)
		start = i + 1
	}

	buf.Write(in[start:])
}

func getValueBytes(v interface{}) (b []byte, ok, invalid bool) {
	ok = true
	switch nv := v.(type) {
	case []byte:
		b = nv
	case string:
		b = []byte(nv)

	case int64:
		b = strconv.AppendInt(b, nv, 10)
	case int32:
		b = strconv.AppendInt(b, int64(nv), 10)
	case int16:
		b = strconv.AppendInt(b, int64(nv), 10)
	case int8:
		b = strconv.AppendInt(b, int64(nv), 10)
	case int:
		b = strconv.AppendInt(b, int64(nv), 10)

	case uint64:
		b = strconv.AppendUint(b, nv, 10)
	case uint32:
		b = strconv.AppendUint(b, uint64(nv), 10)
	case uint16:
		b = strconv.AppendUint(b, uint64(nv), 10)
	case uint8:
		b = strconv.AppendUint(b, uint64(nv), 10)
	case uint:
		b = strconv.AppendUint(b, uint64(nv), 10)

	case float64:
		b = strconv.AppendFloat(b, nv, 'f', -1, 64)
	case float32:
		b = strconv.AppendFloat(b, float64(nv), 'f', -1, 32)

	case bool:
		b = strconv.AppendBool(b, nv)
	case nil:
		ok = false

	default:
		ok = false
		invalid = true
	}

	return b, ok, invalid
}

func getAficionado(pa Aficionado, v interface{}) (a Aficionado, ok, invalid bool) {
	ok = true
	switch nv := v.(type) {
	case Aficionado:
		a = nv
	case bool:
		if nv {
			a = pa
		}
	case map[string]string:
		a = StringMap(nv)
	case map[string]interface{}:
		a = InterfaceMap(nv)
	case map[string][]byte:
		a = BytesMap(nv)

	case nil:
		ok = false

	default:
		ok = false
		invalid = true
	}

	return a, ok, invalid
}

func getSection(pa Aficionado, v interface{}) (s section, ok, invalid bool) {
	if v == nil {
		return s, ok, invalid
	}

	var a Aficionado
	if a, ok, _ = getAficionado(pa, v); ok {
		s = a
		return s, ok, invalid
	}

	ok = true
	switch nv := v.(type) {
	case []Aficionado:
		s = nv
	case []interface{}:
		as := make([]Aficionado, len(nv))
		for k, v := range nv {
			if a, ok, invalid = getAficionado(pa, v); !ok || invalid {
				return s, ok, invalid
			}

			as[k] = a
		}

		s = as
	case []byte:
		s = ByteSlice(nv).Values()
	case []string:
		s = StringSlice(nv).Values()
	case []int64:
		s = Int64Slice(nv).Values()
	case []int32:
		s = Int32Slice(nv).Values()
	case []int:
		s = IntSlice(nv).Values()
	case []float64:
		s = Float64Slice(nv).Values()
	case []float32:
		s = Float32Slice(nv).Values()

	case nil:
		ok = false

	default:
		ok = false
		invalid = true
	}

	return s, ok, invalid
}

func getInvertedSection(pa Aficionado, v interface{}) (s section, ok, invalid bool) {
	switch nv := v.(type) {
	case bool:
		if !nv {
			ok = true
			s = pa
		}
	case string:
		if len(nv) == 0 {
			ok = true
			s = pa
		}

	case map[string]string:
		if len(nv) == 0 {
			ok = true
			s = pa
		}
	case map[string]interface{}:
		if len(nv) == 0 {
			ok = true
			s = pa
		}
	case map[string][]byte:
		if len(nv) == 0 {
			ok = true
			s = pa
		}

	case []string:
		if len(nv) == 0 {
			s = pa
			ok = true
		}
	case []int64:
		if len(nv) == 0 {
			s = pa
			ok = true
		}
	case []int32:
		if len(nv) == 0 {
			s = pa
			ok = true
		}
	case []int:
		if len(nv) == 0 {
			s = pa
			ok = true
		}
	case []float64:
		if len(nv) == 0 {
			s = pa
			ok = true
		}
	case []float32:
		if len(nv) == 0 {
			s = pa
			ok = true
		}
	case []byte:
		if len(nv) == 0 {
			s = pa
			ok = true
		}
	case []interface{}:
		if len(nv) == 0 {
			s = pa
			ok = true
		}
	case []Aficionado:
		if len(nv) == 0 {
			s = pa
			ok = true
		}

	case Aficionado:
	case nil:
		ok = true

	default:
		invalid = true
	}

	return s, ok, invalid
}

// Render is an unimplemented legacy helper.
//
// Deprecated: Use Parse and NewEncoder(w).Encode(tmpl, data).
func Render(_, _, _ interface{}) (err error) {
	return nil
}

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

func render(t *syntax.Template, a Aficionado, buf *bytes.Buffer) (err error) {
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
	return r.render()
}
