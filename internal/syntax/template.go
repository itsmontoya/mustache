package syntax

func makeTemplate(source []byte, tokens []Token) (out Template) {
	out.Source = source
	out.Tokens = tokens
	return out
}

// Template holds parsed tokens and their original source bytes.
type Template struct {
	Source []byte
	Tokens []Token
}
