package mustache

// Aficionado supplies template data through MarshalMustache.
type Aficionado interface {
	// MarshalMustache renders values through the provided renderer.
	MarshalMustache(*Renderer) error
}
