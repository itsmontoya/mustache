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

func (p *bufferPool) Get() (buf *bytes.Buffer) {
	return p.pool.Get().(*bytes.Buffer)
}

func (p *bufferPool) Put(buf *bytes.Buffer) {
	buf.Reset()
	p.pool.Put(buf)
}
