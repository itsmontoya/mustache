// Package buffer provides reusable rendering buffers.
package buffer

import (
	"bytes"
	"sync"
)

const maxRetainedCapacity = 64 * 1024

// NewPool creates a pool whose buffers have at least size bytes of capacity.
func NewPool(size int) (out *Pool) {
	return NewPoolWithLimit(size, max(size, maxRetainedCapacity))
}

// NewPoolWithLimit creates a pool with an explicit retained-capacity limit.
// Initial capacity requests are clamped to limit. Both arguments must be nonnegative.
func NewPoolWithLimit(size, limit int) (out *Pool) {
	out = new(Pool)
	out.maxCapacity = limit
	size = min(size, limit)
	out.pool.New = func() interface{} {
		buf := new(bytes.Buffer)
		buf.Grow(size)
		return buf
	}
	return out
}

// Pool reuses buffers safely across concurrent callers.
type Pool struct {
	pool        sync.Pool
	maxCapacity int
}

// Get returns an empty buffer from the pool.
func (p *Pool) Get() (buf *bytes.Buffer) {
	return p.pool.Get().(*bytes.Buffer)
}

// Put resets buf and retains it when its capacity is within the pool's limit.
func (p *Pool) Put(buf *bytes.Buffer) {
	buf.Reset()
	if buf.Cap() > p.maxCapacity {
		return
	}

	p.pool.Put(buf)
}
