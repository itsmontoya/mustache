package mustache

import "sync"

var rp = rendererPool{
	pool: sync.Pool{
		New: func() interface{} {
			return &Renderer{}
		},
	},
}

type rendererPool struct {
	pool sync.Pool
}

// Get returns a renderer ready for a new render.
func (p *rendererPool) Get() (r *Renderer) {
	return p.pool.Get().(*Renderer)
}

// Put clears render state and returns r to the pool.
func (p *rendererPool) Put(r *Renderer) {
	clear(r.parents)
	parents := r.parents[:0]
	*r = Renderer{parents: parents}
	p.pool.Put(r)
}
