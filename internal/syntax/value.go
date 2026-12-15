package syntax

// Value identifies a lookup and whether its output is escaped.
type Value struct {
	Key    string
	Escape bool
	// Path distinguishes dotted keys, including the current-context key.
	Path bool
}
