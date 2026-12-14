package mustache

// InterfaceMap adapts map[string]interface{} for template lookups.
type InterfaceMap map[string]interface{}

// MarshalMustache exposes map lookups to r.
func (m InterfaceMap) MarshalMustache(r *Renderer) (err error) {
	return r.ForEach(m.Get)
}

// Get returns the value associated with key.
func (m InterfaceMap) Get(key string) (v interface{}) {
	return m[key]
}
