package mustache

// failingMarshaler exercises errors returned by custom data providers.
type failingMarshaler struct {
	err error
}

// MarshalMustache returns the provider's error without writing output.
func (a failingMarshaler) MarshalMustache(r *Renderer) (err error) {
	return a.err
}
