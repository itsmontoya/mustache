package mustache

// Value adapts a scalar for lookup through {{.}}.
type Value struct {
	v interface{}
}

// MarshalMustache renders the scalar as the current value.
func (v Value) MarshalMustache(r *Renderer) (err error) {
	return r.ForEach(v.get)
}

func (v Value) get(key string) (out interface{}) {
	switch key {
	case ".":
		return v.v
	default:
		return nil
	}
}
