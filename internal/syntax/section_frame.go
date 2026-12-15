package syntax

type sectionFrame struct {
	key        string
	inverted   bool
	standalone bool
	tokens     []Token
}
