package syntax

import "path/filepath"

func newPartialCache(baseDir string, sourceMap map[string][]byte, inMemory bool) (out *partialCache) {
	out = new(partialCache)
	out.baseDir = baseDir
	out.sourceMap = sourceMap
	out.inMemory = inMemory
	out.templates = make(map[string]*Template)
	return out
}

type partialCache struct {
	baseDir   string
	sourceMap map[string][]byte
	inMemory  bool
	templates map[string]*Template
}

func (c *partialCache) load(key string) (out *Template, err error) {
	name := c.cacheKey(key)
	if cached, found := c.templates[name]; found {
		return cached, nil
	}

	var (
		source []byte
		ok     bool
	)

	switch c.inMemory {
	case true:
		if source, ok = c.sourceMap[key]; !ok {
			out = new(Template)
			c.templates[name] = out
			return out, nil
		}
	default:
		if source, err = loadPartial(c.baseDir, key); err != nil {
			return nil, err
		}
	}

	// Publish the template pointer before parsing so recursive references bind to it.
	out = new(Template)
	c.templates[name] = out

	p := newParserWithCache(source, c)
	if err = p.parse(); err != nil {
		delete(c.templates, name)
		return nil, err
	}

	*out = makeTemplate(source, p.tokens)
	return out, nil
}

func (c *partialCache) cacheKey(key string) (name string) {
	switch c.inMemory {
	case true:
		return key
	default:
		return filepath.Join(c.baseDir, key)
	}
}
