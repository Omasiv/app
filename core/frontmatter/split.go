package frontmatter

import (
	"bytes"
	"fmt"
)

var utf8BOM = []byte{0xEF, 0xBB, 0xBF}

// parts are the byte ranges of a file. Joined in this order they are the file.
type parts struct {
	bom    []byte // UTF-8 byte order mark, if the file has one
	open   []byte // opening delimiter line; empty for JSON and None
	block  []byte // the frontmatter itself, without delimiter lines
	close  []byte // closing delimiter line; for JSON, the rest of the "}" line
	body   []byte
	eol    string // "\n" or "\r\n": the file's line ending, used for lines we write
	format Format
}

// split finds the frontmatter block. It only looks at delimiters; whether the
// block is valid YAML, TOML or JSON is the codecs' business.
func split(src []byte) (parts, error) {
	p := parts{eol: "\n"}
	rest := src
	if bytes.HasPrefix(rest, utf8BOM) {
		p.bom, rest = rest[:len(utf8BOM)], rest[len(utf8BOM):]
	}
	first, after := cutLine(rest)
	if bytes.HasSuffix(first, []byte("\r\n")) {
		p.eol = "\r\n"
	}

	var delim string
	switch string(trimLine(first)) {
	case "---":
		p.format, delim = YAML, "---"
	case "+++":
		p.format, delim = TOML, "+++"
	default:
		if opensJSON(rest) {
			return splitJSON(p, rest)
		}
		p.body = rest
		return p, nil
	}

	p.open = first
	block := after
	for line, next := cutLine(after); len(line) > 0; line, next = cutLine(next) {
		if string(trimLine(line)) == delim {
			p.block = block[:len(block)-len(line)-len(next)]
			p.close, p.body = line, next
			return p, nil
		}
	}
	return parts{}, fmt.Errorf(
		"%w: %s block opened with %q is never closed",
		ErrSyntax,
		p.format,
		delim,
	)
}

// opensJSON reports whether b starts a JSON object: "{" followed by a key or
// "}". A bare "{" is not enough: Markdown may start with a shortcode or a
// template tag ("{{< figure >}}", "{% include %}").
func opensJSON(b []byte) bool {
	if len(b) == 0 || b[0] != '{' {
		return false
	}
	b = bytes.TrimLeft(b[1:], " \t\r\n")
	return len(b) > 0 && (b[0] == '"' || b[0] == '}')
}

// splitJSON ends the block at the "}" that balances the opening "{".
func splitJSON(p parts, rest []byte) (parts, error) {
	p.format = JSON
	depth, inString, escaped := 0, false, false
	for i, c := range rest {
		switch {
		case escaped:
			escaped = false
		case inString:
			switch c {
			case '\\':
				escaped = true
			case '"':
				inString = false
			}
		case c == '"':
			inString = true
		case c == '{':
			depth++
		case c == '}':
			depth--
			if depth == 0 {
				p.block = rest[:i+1]
				p.close, p.body = cutLine(rest[i+1:])
				return p, nil
			}
		}
	}
	return parts{}, fmt.Errorf("%w: JSON block is never closed", ErrSyntax)
}

// cutLine returns the first line of b with its line ending, and what follows.
func cutLine(b []byte) (line, rest []byte) {
	if i := bytes.IndexByte(b, '\n'); i >= 0 {
		return b[:i+1], b[i+1:]
	}
	return b, nil
}

// trimLine drops a line's ending and trailing blanks.
func trimLine(line []byte) []byte {
	return bytes.TrimRight(trimBreak(line), " \t")
}

// trimBreak drops a line's ending: \n, \r, or one of the Unicode breaks YAML
// also honours (U+0085, U+2028, U+2029).
func trimBreak(line []byte) []byte {
	for {
		switch {
		case bytes.HasSuffix(line, []byte("\n")), bytes.HasSuffix(line, []byte("\r")):
			line = line[:len(line)-1]
		case bytes.HasSuffix(line, []byte("\xc2\x85")):
			line = line[:len(line)-2]
		case bytes.HasSuffix(line, []byte("\xe2\x80\xa8")),
			bytes.HasSuffix(line, []byte("\xe2\x80\xa9")):
			line = line[:len(line)-3]
		default:
			return line
		}
	}
}
