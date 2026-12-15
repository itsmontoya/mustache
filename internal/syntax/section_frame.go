package syntax

type sectionFrame struct {
	key        string
	inverted   bool
	standalone bool
	bodyStart  int
	openDelim  string
	closeDelim string
	tokens     []Token
}
