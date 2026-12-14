package mustache

// Int32Slice adapts []int32 as template values.
type Int32Slice []int32

// Values wraps the slice elements as scalar template data.
func (s Int32Slice) Values() (out []Aficionado) {
	return sliceValues(s)
}
