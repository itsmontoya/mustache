package syntax

import (
	"fmt"
	"path/filepath"
)

func newPartialCache() (out *partialCache) {
	out = new(partialCache)
	out.templates = make(map[string]*Template)
	return out
}

type partialCache struct {
	// A nil entry marks a partial that is still being parsed.
	templates map[string]*Template
}

func (c *partialCache) load(baseDir, key string) (out *Template, err error) {
	name := filepath.Join(baseDir, key)
	if cached, found := c.templates[name]; found {
		if cached == nil {
			return nil, fmt.Errorf("load partial %q: recursive inclusion: %w", name, ErrInvalidSyntax)
		}

		return cached, nil
	}

	c.templates[name] = nil
	var source []byte
	if source, err = loadPartial(baseDir, key); err != nil {
		delete(c.templates, name)
		return nil, err
	}

	p := newParser(source, baseDir)
	p.partials = c
	if err = p.parse(); err != nil {
		delete(c.templates, name)
		return nil, err
	}

	out = new(Template)
	*out = makeTemplate(source, p.tokens)
	c.templates[name] = out
	return out, nil
}
