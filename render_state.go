package mustache

type renderState struct {
	tmpl         *Template
	indent       string
	lineStart    *bool
	partialDepth int
	blocks       *blockScope
}
