package mustache

// failingAficionado exercises errors returned by custom data providers.
type failingAficionado struct {
	err error
}

// MarshalMustache returns the provider's error without writing output.
func (a failingAficionado) MarshalMustache(r *Renderer) (err error) {
	return a.err
}
