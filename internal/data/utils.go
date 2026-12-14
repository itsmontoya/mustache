package data

import (
	"reflect"
	"strconv"
	"strings"
)

func makeFields(t reflect.Type) (out map[string][]int) {
	out = make(map[string][]int)
	for _, f := range reflect.VisibleFields(t) {
		if !f.IsExported() {
			continue
		}

		name, _, _ := strings.Cut(f.Tag.Get("mustache"), ",")
		switch name {
		case "-":
			continue
		case "":
			name = f.Name
		}

		if previous, found := out[name]; found && len(previous) <= len(f.Index) {
			if len(previous) == len(f.Index) {
				out[name] = nil
			}

			continue
		}

		out[name] = f.Index
	}

	return out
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
