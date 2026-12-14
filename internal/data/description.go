package data

import (
	"reflect"
	"sync"
	"sync/atomic"
)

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
	fields   map[string]*field
	keys     sync.Map
	elem     atomic.Pointer[description]
}

func (d *description) lookup(v reflect.Value, key string, cache *Cache) (out Value, found bool) {
	switch d.kind {
	case reflect.Struct:
		if f := d.fields[key]; f != nil {
			return f.lookup(v, cache)
		}
	case reflect.Map:
		if value, ok := d.lookupMap(v, key); ok {
			return cache.makeValue(value), true
		}
	}

	return out, false
}

func (d *description) element(t reflect.Type, cache *Cache) (out *description) {
	if out = d.elem.Load(); out == nil {
		out = cache.describe(t.Elem())
		d.elem.CompareAndSwap(nil, out)
	}

	return out
}

func (d *description) lookupMap(v reflect.Value, key string) (out reflect.Value, found bool) {
	switch m := v.Interface().(type) {
	case map[string]interface{}:
		value, ok := m[key]
		return reflect.ValueOf(value), ok
	case map[string]string:
		if value, ok := m[key]; ok {
			return reflect.ValueOf(value), true
		}
		return out, false
	case map[string][]byte:
		if value, ok := m[key]; ok {
			return reflect.ValueOf(value), true
		}
		return out, false
	}

	if k := d.mapKey(key, v.Type().Key()); k.IsValid() {
		out = v.MapIndex(k)
		return out, out.IsValid()
	}

	return out, false
}

func (d *description) mapKey(key string, t reflect.Type) (out reflect.Value) {
	if cached, ok := d.keys.Load(key); ok {
		return cached.(reflect.Value)
	}

	out, _ = makeKey(key, t)
	cached, _ := d.keys.LoadOrStore(key, out)
	return cached.(reflect.Value)
}
