package data

import (
	"fmt"
	"reflect"
	"testing"
)

func Test_field_lookupPrivate(t *testing.T) {
	c := NewCache(reflect.TypeFor[fmt.Stringer]())
	v := reflect.ValueOf(struct{ secret string }{secret: "hidden"})
	f := newField([]int{0})
	got, found := f.lookup(v, c)
	if found || got.Interface() != nil {
		t.Fatal("lookup exposed an unexported field")
	}
}
