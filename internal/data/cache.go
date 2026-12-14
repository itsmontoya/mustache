// Package data caches reflection metadata without retaining rendered values.
package data

import (
	"reflect"
	"sync"
)

// NewCache creates a cache that recognizes the provider interface.
func NewCache(provider reflect.Type) (out *Cache) {
	out = new(Cache)
	out.provider = provider
	return out
}

// Cache shares type descriptions and converted lookup keys across concurrent renders.
type Cache struct {
	provider reflect.Type
	types    sync.Map
}

// MakeValue describes in without copying its contents.
func (c *Cache) MakeValue(in interface{}) (out Value) {
	return c.makeValue(reflect.ValueOf(in))
}

func (c *Cache) makeValue(v reflect.Value) (out Value) {
	if !v.IsValid() {
		return out
	}

	out.cache = c
	out.v = v
	out.desc = c.describe(v.Type())
	return out
}

func (c *Cache) describe(t reflect.Type) (out *description) {
	if cached, ok := c.types.Load(t); ok {
		return cached.(*description)
	}

	out = newDescription(t, c.provider)
	cached, _ := c.types.LoadOrStore(t, out)
	return cached.(*description)
}
