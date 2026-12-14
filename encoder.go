package mustache

import (
	"errors"
	"fmt"
	"io"
)

// NewEncoder creates an encoder that writes tmpl's output to w.
func NewEncoder(w io.Writer, tmpl *Template) (out *Encoder) {
	out = new(Encoder)
	out.w = w
	out.t = tmpl
	return out
}

// Encoder writes rendered templates to a writer. Each encoder is used serially;
// separate encoders may share an immutable Template.
type Encoder struct {
	w io.Writer
	t *Template
}

// Encode renders data and writes the result without adding a newline.
// Rendering errors leave the writer untouched; write errors may leave partial output.
func (e *Encoder) Encode(data interface{}) (err error) {
	if e.w == nil {
		return errors.New("encode template: nil writer")
	}

	if e.t == nil {
		return errors.New("encode template: nil template")
	}

	buf := e.t.bp.Get()
	defer e.t.bp.Put(buf)
	ok, err := e.t.renderData(data, buf)
	if err != nil {
		return err
	}

	if !ok {
		return ErrUnsupportedType
	}

	var n int
	if n, err = e.w.Write(buf.Bytes()); err != nil {
		return fmt.Errorf("encode template: write output: %w", err)
	}

	if n != buf.Len() {
		return fmt.Errorf("encode template: write output: %w", io.ErrShortWrite)
	}

	return nil
}
