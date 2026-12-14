package mustache

// ByteSlice adapts []byte as template values.
type ByteSlice []byte

// Values wraps the slice elements as scalar template data.
func (s ByteSlice) Values() (out []Aficionado) {
	return sliceValues(s)
}
