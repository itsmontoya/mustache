package mustache

import (
	"errors"
	"fmt"
	"io"

	"github.com/itsmontoya/mustache/internal/buffer"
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
	w  io.Writer
	bp *buffer.Pool
}

// SetBufferRetentionLimit sets the maximum capacity retained per reusable buffer.
// Positive limits use an encoder-specific pool; zero restores the default pool.
// Negative limits return an error without changing the configuration. This limits
// retained capacity, not output size. Configure the encoder between Encode calls.
func (e *Encoder) SetBufferRetentionLimit(limit int) (err error) {
	if limit < 0 {
		return fmt.Errorf("set buffer retention limit: negative capacity %d", limit)
	}

	if limit == 0 {
		e.bp = nil
		return nil
	}

	e.bp = buffer.NewPoolWithLimit(defaultBufferSize, limit)
	return nil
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

	if data == nil && tmpl.literal {
		return e.writeOutput(tmpl.literalBytes)
	}

	pool := tmpl.bp
	if e.bp != nil {
		pool = e.bp
	}

	buf := pool.Get()
	defer pool.Put(buf)
	if err = tmpl.renderData(data, buf); err != nil {
		return err
	}

	return e.writeOutput(buf.Bytes())
}

func (e *Encoder) writeOutput(b []byte) (err error) {
	var n int
	if n, err = e.w.Write(b); err != nil {
		return fmt.Errorf("encode template: write output: %w", err)
	}

	if n != len(b) {
		return fmt.Errorf("encode template: write output: %w", io.ErrShortWrite)
	}

	return nil
}
