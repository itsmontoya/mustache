package mustache

import "fmt"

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
