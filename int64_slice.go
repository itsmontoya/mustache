package mustache

// Int64Slice adapts []int64 as template values.
type Int64Slice []int64

// Values wraps the slice elements as scalar template data.
func (s Int64Slice) Values() (out []Aficionado) {
	out = make([]Aficionado, len(s))
	for i, v := range s {
		out[i] = Value{v}
	}

	return out
}
