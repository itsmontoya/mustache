package mustache

import "bytes"

func writeEscaped(buf *bytes.Buffer, in []byte) {
	var start int
	for i, b := range in {
		var replacement string
		switch b {
		case '\'':
			replacement = "&#39;"
		case '"':
			replacement = "&#34;"
		case '&':
			replacement = "&#38;"
		case '<':
			replacement = "&#60;"
		case '>':
			replacement = "&#62;"
		default:
			continue
		}

		buf.Write(in[start:i])
		buf.WriteString(replacement)
		start = i + 1
	}

	buf.Write(in[start:])
}
