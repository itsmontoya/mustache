package mustache

import "fmt"

const (
	// ErrInvalidSyntax identifies invalid templates, including partial-file failures.
	ErrInvalidSyntax = errorString("invalid syntax")

	// ErrForEachSet reports a repeated Renderer.ForEach call.
	ErrForEachSet = errorString("ForEach has already been called for this parser")

	// ErrUnsupportedType reports data that cannot be rendered.
	ErrUnsupportedType = errorString("unsupported type provided")
)

// errorString preserves constant sentinel errors without an external error type.
type errorString string

// Error returns the error text.
func (err errorString) Error() (out string) {
	return string(err)
}

// Fmt preserves the sentinels' existing formatting method.
func (err errorString) Fmt(args ...interface{}) (out error) {
	return errorString(fmt.Sprintf(string(err), args...))
}
