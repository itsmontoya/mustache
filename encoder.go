package mustache

import (
	"errors"
	"fmt"
	"io"
)

// NewEncoder creates an encoder that writes to w.
func NewEncoder(w io.Writer) (out *Encoder) {
	out = new(Encoder)
	out.w = w
	return out
}

// Encoder writes rendered templates to a writer. Each encoder is used serially;
// separate encoders may share an immutable Template.
type Encoder struct {
	w io.Writer
}

// Encode renders tmpl with data and writes the result without adding a newline.
// Rendering errors leave the writer untouched; write errors may leave partial output.
func (e *Encoder) Encode(tmpl *Template, data interface{}) (err error) {
	if e.w == nil {
		return errors.New("encode template: nil writer")
	}

	if tmpl == nil {
		return errors.New("encode template: nil template")
	}

	buf := tmpl.bp.Get()
	defer tmpl.bp.Put(buf)
	ok, err := tmpl.renderData(data, buf)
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
