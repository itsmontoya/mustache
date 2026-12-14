package mustache

// Float64Slice adapts []float64 as template values.
type Float64Slice []float64

// Values wraps the slice elements as scalar template data.
func (s Float64Slice) Values() (out []Aficionado) {
	out = make([]Aficionado, len(s))
	for i, v := range s {
		out[i] = Value{v}
	}

	return out
}
