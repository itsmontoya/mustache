package mustache

// nilMarshaler renders without a lookup callback.
type nilMarshaler struct{}

// MarshalMustache exercises provider rendering with an empty reflected context.
func (nilMarshaler) MarshalMustache(r *Renderer) (err error) {
	return r.ForEach(nil)
}
