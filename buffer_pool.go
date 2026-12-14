package mustache

import (
	"bytes"
	"sync"
)

func newBufferPool(size int) (out *bufferPool) {
	out = new(bufferPool)
	out.pool.New = func() interface{} {
		buf := new(bytes.Buffer)
		buf.Grow(size)
		return buf
	}
	return out
}

type bufferPool struct {
	pool sync.Pool
}

// Get returns an empty buffer from the pool.
func (p *bufferPool) Get() (buf *bytes.Buffer) {
	return p.pool.Get().(*bytes.Buffer)
}

// Put resets buf and returns it to the pool.
func (p *bufferPool) Put(buf *bytes.Buffer) {
	buf.Reset()
	p.pool.Put(buf)
}
