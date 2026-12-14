package data

import (
	"reflect"
	"sync/atomic"
)

func newField(index []int) (out *field) {
	out = new(field)
	out.index = index
	return out
}

type field struct {
	index []int
	desc  atomic.Pointer[description]
}

func (f *field) lookup(v reflect.Value, cache *Cache) (out Value, found bool) {
	for _, i := range f.index {
		if v.Kind() == reflect.Pointer {
			if v.IsNil() {
				return out, false
			}

			v = v.Elem()
		}

		v = v.Field(i)
	}

	if !v.CanInterface() {
		return out, false
	}

	out.cache = cache
	out.v = v
	if out.desc = f.desc.Load(); out.desc == nil {
		out.desc = cache.describe(v.Type())
		f.desc.CompareAndSwap(nil, out.desc)
	}

	return out, true
}
