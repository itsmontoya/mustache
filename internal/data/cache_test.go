package data

import (
	"fmt"
	"reflect"
	"testing"
)

func Test_Cache_MakeValue(t *testing.T) {
	type key string
	c := NewCache(reflect.TypeFor[fmt.Stringer]())
	for i := 0; i < 16; i++ {
		t.Run("concurrent metadata", func(t *testing.T) {
			t.Parallel()
			for j := 0; j < 100; j++ {
				value := struct{ Name string }{Name: t.Name()}
				v := c.MakeValue(&value)
				if got, ok := v.Lookup("Name").String(); !ok || got != value.Name {
					t.Fatalf("lookup = %q, %t; want %q", got, ok, value.Name)
				}

				items := c.MakeValue([]*struct{ Name string }{&value})
				if got, ok := items.Index(0).Lookup("Name").String(); !ok || got != value.Name {
					t.Fatalf("list lookup = %q, %t; want %q", got, ok, value.Name)
				}

				m := map[key]string{"Name": value.Name}
				if got, ok := c.MakeValue(m).Lookup("Name").String(); !ok || got != value.Name {
					t.Fatalf("map lookup = %q, %t; want %q", got, ok, value.Name)
				}

				desc := c.describe(reflect.TypeOf(value))
				if c.describe(reflect.TypeOf(value)) != desc {
					t.Fatal("type description was not cached")
				}
			}
		})
	}
}
