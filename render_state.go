package mustache

type renderState struct {
	indent       string
	lineStart    *bool
	partialDepth int
}
