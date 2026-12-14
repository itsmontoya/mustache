package mustache

// StringMap adapts map[string]string for template lookups.
type StringMap map[string]string

// MarshalMustache exposes map lookups to r.
func (m StringMap) MarshalMustache(r *Renderer) (err error) {
	return r.ForEach(m.Get)
}

// Get returns the value associated with key.
func (m StringMap) Get(key string) (v interface{}) {
	return []byte(m[key])
}
