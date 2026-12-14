package mustache

// Aficionado supplies template data through MarshalMustache.
type Aficionado interface {
	// MarshalMustache renders values through the provided renderer.
	MarshalMustache(r *Renderer) (err error)
}
