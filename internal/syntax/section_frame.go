package syntax

type sectionFrame struct {
	kind       TokenKind
	key        string
	dynamic    bool
	standalone bool
	indent     string
	bodyStart  int
	openDelim  string
	closeDelim string
	tokens     []Token
}
