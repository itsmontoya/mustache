package mustache

import "github.com/itsmontoya/mustache/internal/syntax"

type blockScope struct {
	overrides map[string]*syntax.Template
	parent    *blockScope
}

func (s *blockScope) lookup(name string) (tmpl *syntax.Template, ok bool) {
	// Walk from innermost to outermost so the outermost caller's override wins.
	for cur := s; cur != nil; cur = cur.parent {
		if candidate, exists := cur.overrides[name]; exists {
			tmpl = candidate
			ok = true
		}
	}

	return tmpl, ok
}
