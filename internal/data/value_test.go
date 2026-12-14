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
		{name: "exact dotted key", data: map[string]interface{}{"person.Name": "exact", "person": struct{ Name string }{"nested"}}, key: "person.Name", want: "exact"},
		{name: "exact nil key", data: map[string]interface{}{"person.Name": nil, "person": struct{ Name string }{"nested"}}, key: "person.Name"},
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
