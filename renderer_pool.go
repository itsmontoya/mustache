package mustache

import "sync"

var rp = rendererPool{
	p: sync.Pool{
		New: func() interface{} {
			return &Renderer{}
		},
	},
}

type rendererPool struct {
	p sync.Pool
}

// Get returns a renderer ready for a new render.
func (rp *rendererPool) Get() (r *Renderer) {
	return rp.p.Get().(*Renderer)
}

// Put clears render state and returns r to the pool.
func (rp *rendererPool) Put(r *Renderer) {
	*r = Renderer{}
	rp.p.Put(r)
}
