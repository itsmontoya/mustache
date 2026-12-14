package mustache

type outputWriter struct {
	limit int
	err   error
	data  []byte
	calls int
}

// Write records output and simulates short writes or failures.
func (w *outputWriter) Write(b []byte) (n int, err error) {
	w.calls++
	n = len(b)
	if w.limit >= 0 && n > w.limit {
		n = w.limit
	}

	w.data = append(w.data, b[:n]...)
	return n, w.err
}
