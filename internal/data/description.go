package data

import "reflect"

func newDescription(t, provider reflect.Type) (out *description) {
	out = new(description)
	out.kind = t.Kind()
	out.provider = t.Implements(provider)
	if out.kind == reflect.Struct {
		out.fields = makeFields(t)
	}

	return out
}

type description struct {
	kind     reflect.Kind
	provider bool
	fields   map[string][]int
}

func (d *description) lookup(v reflect.Value, key string) (out reflect.Value) {
	switch d.kind {
	case reflect.Struct:
		for _, i := range d.fields[key] {
			if v.Kind() == reflect.Pointer {
				if v.IsNil() {
					return out
				}

				v = v.Elem()
			}

			v = v.Field(i)
		}

		if len(d.fields[key]) > 0 && v.CanInterface() {
			return v
		}
	case reflect.Map:
		if k, ok := makeKey(key, v.Type().Key()); ok {
			return v.MapIndex(k)
		}
	}

	return out
}
