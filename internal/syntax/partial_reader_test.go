package syntax

import "io"

type partialReader struct {
	source   io.Reader
	readErr  error
	closeErr error
	closed   bool
}

// Read supplies source bytes or the configured failure.
func (r *partialReader) Read(p []byte) (n int, err error) {
	if r.readErr != nil {
		return 0, r.readErr
	}

	return r.source.Read(p)
}

// Close records cleanup and returns the configured failure.
func (r *partialReader) Close() (err error) {
	r.closed = true
	return r.closeErr
}
