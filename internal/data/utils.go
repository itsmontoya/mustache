package data

import (
	"reflect"
	"strconv"
	"strings"
)

func makeFields(t reflect.Type) (out map[string]*field) {
	out = make(map[string]*field)
	for _, f := range reflect.VisibleFields(t) {
		if !f.IsExported() || !isVisible(t, f.Index) {
			continue
		}

		name, _, _ := strings.Cut(f.Tag.Get("mustache"), ",")
		switch name {
		case "-":
			continue
		case "":
			name = f.Name
		}

		if _, found := out[name]; found {
			out[name] = nil
			continue
		}

		out[name] = newField(f.Index)
	}

	return out
}

func isVisible(t reflect.Type, index []int) (out bool) {
	for _, i := range index[:len(index)-1] {
		f := t.Field(i)
		if name, _, _ := strings.Cut(f.Tag.Get("mustache"), ","); name != "" {
			return false
		}

		t = f.Type
		if t.Kind() == reflect.Pointer {
			t = t.Elem()
		}
	}

	return true
}

func makeKey(key string, t reflect.Type) (out reflect.Value, ok bool) {
	v := reflect.ValueOf(key)
	if v.Type().AssignableTo(t) {
		return v, true
	}

	if t.Kind() == reflect.String {
		return v.Convert(t), true
	}

	out = reflect.New(t).Elem()
	switch t.Kind() {
	case reflect.Bool:
		b, err := strconv.ParseBool(key)
		if err != nil {
			return reflect.Value{}, false
		}

		out.SetBool(b)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		i, err := strconv.ParseInt(key, 10, t.Bits())
		if err != nil {
			return reflect.Value{}, false
		}

		out.SetInt(i)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		u, err := strconv.ParseUint(key, 10, t.Bits())
		if err != nil {
			return reflect.Value{}, false
		}

		out.SetUint(u)
	case reflect.Float32, reflect.Float64:
		f, err := strconv.ParseFloat(key, t.Bits())
		if err != nil {
			return reflect.Value{}, false
		}

		out.SetFloat(f)
	case reflect.Complex64, reflect.Complex128:
		c, err := strconv.ParseComplex(key, t.Bits())
		if err != nil {
			return reflect.Value{}, false
		}

		out.SetComplex(c)
	default:
		return reflect.Value{}, false
	}

	return out, true
}
