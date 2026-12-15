package data

import (
	"reflect"
	"strconv"
	"strings"
)

// Value carries a reflected value and its cached type description.
type Value struct {
	cache *Cache
	v     reflect.Value
	desc  *description
}

// Kind returns the reflected kind, or Invalid for a missing value.
func (v Value) Kind() (out reflect.Kind) {
	if v.desc == nil {
		return reflect.Invalid
	}

	return v.desc.kind
}

// Provider reports whether the value implements the configured provider interface.
func (v Value) Provider() (out bool) {
	return v.desc != nil && v.desc.provider
}

// Interface exposes a provider without boxing ordinary reflected fields.
func (v Value) Interface() (out interface{}) {
	if !v.v.IsValid() {
		return nil
	}

	return v.v.Interface()
}

// Indirect follows pointers and interfaces, stopping at providers and detecting cycles.
func (v Value) Indirect() (out Value, ok bool) {
	slow := v.v
	var advance bool
	for v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface {
		if v.Provider() {
			return v, true
		}

		if v.v.IsNil() {
			return Value{}, true
		}

		switch v.Kind() {
		case reflect.Pointer:
			v.desc = v.desc.element(v.v.Type(), v.cache)
			v.v = v.v.Elem()
		default:
			v = v.cache.makeValue(v.v.Elem())
		}
		if advance {
			slow = slow.Elem()
		}

		advance = !advance
		if v.v == slow {
			return Value{}, false
		}
	}

	return v, true
}

// Lookup resolves exact names first, then dotted paths, without splitting strings.
func (v Value) Lookup(key string) (out Value) {
	if key == "." {
		return v
	}

	var ok bool
	if v, ok = v.Indirect(); !ok {
		return out
	}
	return v.LookupResolved(key)
}

// LookupResolved resolves a key in a context already returned by Indirect.
// Descendant lookups still resolve their own pointer and interface values.
func (v Value) LookupResolved(key string) (out Value) {
	if key == "." {
		return v
	}
	if v.desc == nil || v.Provider() {
		return out
	}

	if found, matched := v.desc.lookup(v.v, key, v.cache); matched {
		return found
	}

	if first, rest, found := strings.Cut(key, "."); found {
		return v.LookupResolved(first).Lookup(rest)
	}

	return out
}

// Len returns a collection's length.
func (v Value) Len() (out int) {
	return v.v.Len()
}

// Index describes one array or slice element without building an adapter slice.
func (v Value) Index(i int) (out Value) {
	out.cache = v.cache
	out.v = v.v.Index(i)
	out.desc = v.desc.element(v.v.Type(), v.cache)
	return out
}

// Empty reports section truthiness and whether the kind is supported.
func (v Value) Empty() (empty, ok bool) {
	switch v.Kind() {
	case reflect.Invalid:
		return true, true
	case reflect.Bool:
		return !v.v.Bool(), true
	case reflect.String, reflect.Map, reflect.Array, reflect.Slice:
		return v.v.Len() == 0, true
	case reflect.Chan, reflect.Func, reflect.UnsafePointer:
		return false, false
	default:
		return false, true
	}
}

// String returns a string without allocating a byte slice.
func (v Value) String() (out string, ok bool) {
	if v.Kind() == reflect.String {
		return v.v.String(), true
	}

	return "", false
}

// Append formats a scalar, reusing dst where possible. Byte slices remain text.
func (v Value) Append(dst []byte) (out []byte, ok bool) {
	switch v.Kind() {
	case reflect.Invalid:
		return dst, true
	case reflect.String:
		return append(dst, v.v.String()...), true
	case reflect.Slice:
		if v.v.Type().Elem().Kind() == reflect.Uint8 {
			return v.v.Bytes(), true
		}
	case reflect.Bool:
		return strconv.AppendBool(dst, v.v.Bool()), true
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.AppendInt(dst, v.v.Int(), 10), true
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return strconv.AppendUint(dst, v.v.Uint(), 10), true
	case reflect.Float32, reflect.Float64:
		return strconv.AppendFloat(dst, v.v.Float(), 'f', -1, v.v.Type().Bits()), true
	case reflect.Complex64, reflect.Complex128:
		return append(dst, strconv.FormatComplex(v.v.Complex(), 'f', -1, v.v.Type().Bits())...), true
	}

	return nil, false
}
