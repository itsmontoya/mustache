package mustache

// StringMap adapts map[string]string for template lookups.
type StringMap map[string]string

// MarshalMustache exposes map lookups to r.
func (m StringMap) MarshalMustache(r *Renderer) (err error) {
	return r.forEach(m.Get, m)
}

// Get returns the string associated with key as bytes.
func (m StringMap) Get(key string) (v interface{}) {
	return []byte(m[key])
}
