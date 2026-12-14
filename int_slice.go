package mustache

// IntSlice adapts []int as template values.
type IntSlice []int

// Values wraps the slice elements as scalar template data.
func (s IntSlice) Values() (out []Aficionado) {
	out = make([]Aficionado, len(s))
	for i, v := range s {
		out[i] = Value{v}
	}

	return out
}
