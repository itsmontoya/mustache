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

func (rp *rendererPool) Get() (r *Renderer) {
	return rp.p.Get().(*Renderer)
}

func (rp *rendererPool) Put(r *Renderer) {
	*r = Renderer{}
	rp.p.Put(r)
}
