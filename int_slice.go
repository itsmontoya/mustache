package mustache

// IntSlice adapts []int as template values.
type IntSlice []int

// Values wraps the slice elements as scalar template data.
func (s IntSlice) Values() (out []Marshaler) {
	return wrapValues(s)
}
