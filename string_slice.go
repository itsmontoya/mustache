package mustache

// StringSlice adapts []string as template values.
type StringSlice []string

// Values wraps the slice elements as scalar template data.
func (s StringSlice) Values() (out []Aficionado) {
	out = make([]Aficionado, len(s))
	for i, v := range s {
		out[i] = Value{v}
	}

	return out
}
