package data

import (
	"fmt"
	"reflect"
	"testing"
	"time"
)

func Test_Value_Lookup(t *testing.T) {
	type key string
	type Embedded struct{ Name string }
	c := NewCache(reflect.TypeFor[fmt.Stringer]())
	var tests = []struct {
		name string
		data interface{}
		key  string
		want interface{}
	}{
		{name: "field", data: struct{ Name string }{"Go"}, key: "Name", want: "Go"},
		{name: "tag", data: struct {
			Name string `mustache:"name"`
		}{"Go"}, key: "name", want: "Go"},
		{name: "private", data: struct{ name string }{"hidden"}, key: "name"},
		{name: "ignored", data: struct {
			Name string `mustache:"-"`
		}{"hidden"}, key: "Name"},
		{name: "embedded", data: struct{ Embedded }{Embedded{"Go"}}, key: "Name", want: "Go"},
		{name: "nil embedded", data: struct{ *Embedded }{}, key: "Name"},
		{name: "embedded pointer", data: struct{ *Embedded }{&Embedded{"Go"}}, key: "Name", want: "Go"},
		{name: "named embedded", data: struct {
			Embedded `mustache:"person"`
		}{Embedded{"Go"}}, key: "person.Name", want: "Go"},
		{name: "hidden promotion", data: struct {
			Embedded `mustache:"person"`
		}{Embedded{"Go"}}, key: "Name"},
		{name: "ignored embedded", data: struct {
			Embedded `mustache:"-"`
		}{Embedded{"Go"}}, key: "Name"},
		{name: "duplicate tags", data: struct {
			One string `mustache:"name"`
			Two string `mustache:"name"`
		}{"one", "two"}, key: "name"},
		{name: "map", data: map[string]string{"name": "Go"}, key: "name", want: "Go"},
		{name: "byte map", data: map[string][]byte{"name": []byte("Go")}, key: "name", want: []byte("Go")},
		{name: "nil interface map", data: map[string]interface{}(nil), key: "name"},
		{name: "nil byte map", data: map[string][]byte(nil), key: "name"},
		{name: "missing byte key", data: map[string][]byte{}, key: "name"},
		{name: "named key", data: map[key]string{"name": "Go"}, key: "name", want: "Go"},
		{name: "interface key", data: map[interface{}]string{"name": "Go"}, key: "name", want: "Go"},
		{name: "numeric key", data: map[int]string{42: "Go"}, key: "42", want: "Go"},
		{name: "invalid numeric key", data: map[int]string{42: "Go"}, key: "name"},
		{name: "unsupported key", data: map[*int]string{}, key: "name"},
		{name: "missing", data: map[string]string{}, key: "name"},
		{name: "nil map", data: map[string]string(nil), key: "name"},
		{name: "nested", data: map[string]interface{}{"person": struct{ Name string }{"Go"}}, key: "person.Name", want: "Go"},
		{name: "dotted never single", data: map[string]interface{}{"person.Name": "exact"}, key: "person.Name"},
		{name: "dotted no masking", data: map[string]interface{}{"person.Name": "exact", "person": struct{ Name string }{"nested"}}, key: "person.Name", want: "nested"},
		{name: "dotted nil no masking", data: map[string]interface{}{"person.Name": nil, "person": struct{ Name string }{"nested"}}, key: "person.Name", want: "nested"},
		{name: "nil pointer", data: (*Embedded)(nil), key: "Name"},
		{name: "scalar", data: 42, key: "name"},
		{name: "nil", key: "name"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := c.MakeValue(tt.data).Lookup(tt.key)
			if !reflect.DeepEqual(v.Interface(), tt.want) {
				t.Errorf("lookup = %#v, want %#v", v.Interface(), tt.want)
			}
		})
	}
}

func Test_Value_LookupMapChanges(t *testing.T) {
	c := NewCache(reflect.TypeFor[fmt.Stringer]())
	m := map[string]interface{}{"name": "first"}
	v := c.MakeValue(m)
	if got := v.Lookup("name").Interface(); got != "first" {
		t.Fatalf("lookup = %v, want first", got)
	}

	m["name"] = "second"
	if got := v.Lookup("name").Interface(); got != "second" {
		t.Fatalf("lookup after update = %v, want second", got)
	}

	delete(m, "name")
	if got := v.Lookup("name").Interface(); got != nil {
		t.Errorf("lookup after delete = %v, want nil", got)
	}
}

func Test_Value_LookupInterfaceChanges(t *testing.T) {
	c := NewCache(reflect.TypeFor[fmt.Stringer]())
	root := struct{ Item interface{} }{}
	v := c.MakeValue(&root)
	var tests = []struct {
		item interface{}
		want interface{}
	}{
		{item: struct{ Name string }{"first"}, want: "first"},
		{item: &struct{ Name string }{"second"}, want: "second"},
		{item: map[string]interface{}{"Name": 42}, want: 42},
		{item: (*struct{ Name string })(nil)},
		{},
	}

	for _, tt := range tests {
		root.Item = tt.item
		if got := v.Lookup("Item.Name").Interface(); got != tt.want {
			t.Errorf("lookup through %T = %v, want %v", tt.item, got, tt.want)
		}
	}
}

func Test_Value_Empty(t *testing.T) {
	c := NewCache(reflect.TypeFor[fmt.Stringer]())
	var tests = []struct {
		value interface{}
		empty bool
	}{
		{empty: true},
		{value: false, empty: true},
		{value: "", empty: true},
		{value: map[string]string{}, empty: true},
		{value: []int{}, empty: true},
		{value: [0]int{}, empty: true},
		{value: 0},
		{value: complex(0, 0)},
		{value: struct{}{}},
		{value: true},
		{value: [1]int{}},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("%T", tt.value), func(t *testing.T) {
			if empty, ok := c.MakeValue(tt.value).Empty(); !ok || empty != tt.empty {
				t.Errorf("Empty = %t, %t; want %t, true", empty, ok, tt.empty)
			}
		})
	}
}

func Test_Value_Indirect(t *testing.T) {
	c := NewCache(reflect.TypeFor[fmt.Stringer]())
	n := 42
	p := &n
	var boxed interface{} = &p
	v, ok := c.MakeValue(&boxed).Indirect()
	if !ok || v.Interface() != 42 {
		t.Fatalf("indirect = %v, %t; want 42", v.Interface(), ok)
	}

	var cycle interface{}
	cycle = &cycle
	if _, ok = c.MakeValue(cycle).Indirect(); ok {
		t.Fatal("pointer/interface cycle accepted")
	}

	v, ok = c.MakeValue(time.Second).Indirect()
	if !ok || !v.Provider() || v.Interface() != time.Second {
		t.Fatal("provider was not preserved")
	}
}

func Test_Value_Append(t *testing.T) {
	type integer int
	type text string
	type bytes []byte
	c := NewCache(reflect.TypeFor[fmt.Stringer]())
	var tests = []struct {
		value interface{}
		want  string
		ok    bool
	}{
		{value: integer(-42), want: "-42", ok: true},
		{value: text("Go"), want: "Go", ok: true},
		{value: bytes("Go"), want: "Go", ok: true},
		{value: true, want: "true", ok: true},
		{value: uintptr(42), want: "42", ok: true},
		{value: float32(1.25), want: "1.25", ok: true},
		{value: 1.25, want: "1.25", ok: true},
		{value: complex64(1 + 2i), want: "(1+2i)", ok: true},
		{value: complex128(1 - 2i), want: "(1-2i)", ok: true},
		{ok: true},
		{value: struct{}{}},
		{value: []string{"Go"}},
		{value: make(chan int)},
		{value: func() {}},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("%T", tt.value), func(t *testing.T) {
			out, ok := c.MakeValue(tt.value).Append(make([]byte, 0, 32))
			if string(out) != tt.want || ok != tt.ok {
				t.Errorf("append = %q, %t; want %q, %t", out, ok, tt.want, tt.ok)
			}
		})
	}
}

func Test_Value_LookupResolved(t *testing.T) {
	c := NewCache(reflect.TypeFor[fmt.Stringer]())
	text := "Go"
	var boxed interface{} = &text
	var tests = []struct {
		name, key   string
		value, want interface{}
	}{
		{name: "field", key: "Name", value: struct{ Name string }{"Go"}, want: "Go"},
		{name: "current", key: ".", value: &text, want: "Go"},
		{name: "nil current", key: "."},
		{name: "nil key", key: "missing"},
		{name: "provider", key: "Name", value: time.Second},
		{name: "provider current", key: ".", value: time.Second, want: time.Second},
		{name: "nested pointer", key: "Item.Name", value: struct{ Item *struct{ Name string } }{&struct{ Name string }{"Go"}}, want: "Go"},
		{name: "nested interface", key: "Item", value: map[string]interface{}{"Item": boxed}, want: &text},
		{name: "nested map", key: "Item.Name", value: map[string]interface{}{"Item": map[string]string{"Name": "Go"}}, want: "Go"},
		{name: "dotted never single", key: "Item.Name", value: map[string]interface{}{"Item.Name": "exact"}},
		{name: "dotted nil no masking", key: "Item.Name", value: map[string]interface{}{"Item.Name": nil, "Item": map[string]string{"Name": "visible"}}, want: "visible"},
		{name: "scalar", key: "Name", value: 42},
		{name: "missing dotted", key: "Item.Name", value: struct{ Name string }{"Go"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v, ok := c.MakeValue(tt.value).Indirect()
			if !ok {
				t.Fatal("invalid context")
			}
			if got := v.LookupResolved(tt.key).Interface(); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("LookupResolved = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func Test_Value_LookupUnresolvedContext(t *testing.T) {
	c := NewCache(reflect.TypeFor[fmt.Stringer]())
	n := 42
	if got := c.MakeValue(&n).Lookup(".").Interface(); got != &n {
		t.Fatalf("current context = %v, want original pointer", got)
	}
	var cycle interface{}
	cycle = &cycle
	if got := c.MakeValue(cycle).Lookup("Name").Interface(); got != nil {
		t.Fatalf("cycle lookup = %v, want missing", got)
	}
}

func Test_Value_LookupKey(t *testing.T) {
	c := NewCache(reflect.TypeFor[fmt.Stringer]())
	var tests = []struct {
		name      string
		value     interface{}
		key       string
		want      interface{}
		wantFound bool
	}{
		{name: "dot", value: 42, key: ".", want: 42, wantFound: true},
		{name: "missing", value: map[string]interface{}{"a": 1}, key: "b"},
		{name: "present nil", value: map[string]interface{}{"a": nil}, key: "a", wantFound: true},
		{name: "provider", value: time.Second, key: "Nanoseconds"},
		{name: "invalid", key: "a"},
		{name: "literal dot key", value: map[string]interface{}{"a.b": "val"}, key: "a.b", want: "val", wantFound: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v, ok := c.MakeValue(tt.value).Indirect()
			if !ok {
				t.Fatal("invalid context")
			}

			got, found := v.LookupKey(tt.key)
			if found != tt.wantFound || !reflect.DeepEqual(got.Interface(), tt.want) {
				t.Fatalf("LookupKey = (%#v, %t), want (%#v, %t)", got.Interface(), found, tt.want, tt.wantFound)
			}
		})
	}
}

func Test_Value_LookupResolvedFound(t *testing.T) {
	c := NewCache(reflect.TypeFor[fmt.Stringer]())
	var cycle interface{}
	cycle = &cycle
	var tests = []struct {
		name      string
		value     interface{}
		key       string
		want      interface{}
		wantFound bool
	}{
		{name: "present nil", value: map[string]interface{}{"a": nil}, key: "a", wantFound: true},
		{name: "nested present nil", value: map[string]interface{}{"a": map[string]interface{}{"b": nil}}, key: "a.b", wantFound: true},
		{name: "broken chain", value: map[string]interface{}{"a": map[string]interface{}{}}, key: "a.b.c"},
		{name: "dotted never single", value: map[string]interface{}{"a.b": "x"}, key: "a.b"},
		{name: "cycle mid path", value: map[string]interface{}{"a": cycle}, key: "a.b"},
		{name: "trailing dot", value: map[string]interface{}{"a": map[string]interface{}{"": "empty"}}, key: "a.", want: "empty", wantFound: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v, ok := c.MakeValue(tt.value).Indirect()
			if !ok {
				t.Fatal("invalid context")
			}

			got, found := v.LookupResolvedFound(tt.key)
			if found != tt.wantFound || !reflect.DeepEqual(got.Interface(), tt.want) {
				t.Fatalf("LookupResolvedFound = (%#v, %t), want (%#v, %t)", got.Interface(), found, tt.want, tt.wantFound)
			}
		})
	}
}
