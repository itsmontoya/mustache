package mustache

import "testing"

func Test_StringMap_Get(t *testing.T) {
	m := StringMap{"name": "Go"}
	b, ok := m.Get("name").([]byte)
	if !ok || string(b) != "Go" {
		t.Fatalf("Get = %v, want bytes containing Go", b)
	}

	b[0] = 'N'
	if m["name"] != "Go" {
		t.Fatal("modifying lookup bytes changed the map")
	}
}
