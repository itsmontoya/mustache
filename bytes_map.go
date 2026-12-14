package mustache

// BytesMap adapts map[string][]byte for template lookups.
type BytesMap map[string][]byte

// MarshalMustache exposes map lookups to r.
func (m BytesMap) MarshalMustache(r *Renderer) (err error) {
	return r.forEach(m.Get, m)
}

// Get returns the value associated with key.
func (m BytesMap) Get(key string) (v interface{}) {
	return m[key]
}
