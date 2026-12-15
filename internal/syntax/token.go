package syntax

// TokenKind identifies the syntax construct represented by a Token.
type TokenKind uint8

const (
	// KindText identifies literal bytes in the template source.
	KindText TokenKind = iota
	// KindValue identifies a lookup and whether its output is escaped.
	KindValue
	// KindSection renders a child template using a selected value.
	KindSection
	// KindInvertedSection renders a child template for an empty value.
	KindInvertedSection
	// KindPartial includes a child template without applying section truthiness.
	KindPartial
	// KindBlock defines a named overridable block with default content.
	KindBlock
	// KindParent includes a parent template with optional block overrides.
	KindParent
)

// Token represents a parsed template element in a contiguous token slice.
type Token struct {
	Kind   TokenKind
	Escape bool
	// Path distinguishes dotted keys, including the current-context key.
	Path            bool
	Dynamic         bool
	Standalone      bool
	CloseStandalone bool
	Start           int
	End             int
	Key             string
	Indent          string
	CloseNewline    string
	// OpenDelim and CloseDelim store custom delimiters active at open tags.
	OpenDelim  string
	CloseDelim string
	Template   *Template
	Blocks     map[string]*Template
}
