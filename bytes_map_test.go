package mustache

import "testing"

func Test_BytesMap_Get(t *testing.T) {
	m := BytesMap{"name": []byte("Go")}
	b, ok := m.Get("name").([]byte)
	if !ok || string(b) != "Go" {
		t.Fatalf("Get = %v, want bytes containing Go", b)
	}

	b[0] = 'N'
	if string(m["name"]) != "No" {
		t.Fatal("lookup bytes no longer refer to the map value")
	}
}
