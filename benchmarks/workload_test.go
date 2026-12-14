package benchmarks

type workload struct {
	name        string
	source      string
	textSource  string
	htmlSource  string
	data        interface{}
	htmlData    interface{}
	want        string
	wantEscaped string
}

func (w workload) standardSource(html bool) (out string) {
	switch html {
	case true:
		return w.htmlSource
	default:
		return w.textSource
	}
}

func (w workload) standardData(html bool) (out interface{}) {
	if html && w.htmlData != nil {
		return w.htmlData
	}

	return w.data
}

func (w workload) escapedOutput() (out string) {
	if w.wantEscaped != "" {
		return w.wantEscaped
	}

	return w.want
}
