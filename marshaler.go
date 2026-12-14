package mustache

// Marshaler supplies template data through MarshalMustache.
type Marshaler interface {
	// MarshalMustache renders values through the provided renderer.
	MarshalMustache(r *Renderer) (err error)
}
