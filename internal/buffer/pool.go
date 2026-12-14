// Package buffer provides reusable buffers for parsing and rendering.
package buffer

import (
	"bytes"
	"sync"
)

// NewPool creates a pool whose buffers have at least size bytes of capacity.
func NewPool(size int) (out *Pool) {
	out = new(Pool)
	out.pool.New = func() interface{} {
		buf := new(bytes.Buffer)
		buf.Grow(size)
		return buf
	}
	return out
}

// Pool reuses buffers safely across concurrent callers.
type Pool struct {
	pool sync.Pool
}

// Get returns an empty buffer from the pool.
func (p *Pool) Get() (buf *bytes.Buffer) {
	return p.pool.Get().(*bytes.Buffer)
}

// Put resets buf and returns it to the pool.
func (p *Pool) Put(buf *bytes.Buffer) {
	buf.Reset()
	p.pool.Put(buf)
}
