package mustache

// Float32Slice adapts []float32 as template values.
type Float32Slice []float32

// Values wraps the slice elements as scalar template data.
func (s Float32Slice) Values() (out []Aficionado) {
	out = make([]Aficionado, len(s))
	for i, v := range s {
		out[i] = Value{v}
	}

	return out
}
