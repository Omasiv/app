package frontmatter

import (
	"bytes"
	"unicode/utf8"
)

// tokenEnd returns the byte offset just past the value token that starts at
// line[start]: a "double" or 'single' quoted string, a [flow list] or {flow
// map}, or plain text up to a " #" comment or the end of the line, without
// trailing blanks. It returns -1 if a quoted or bracketed token does not end
// on this line.
func tokenEnd(line []byte, start int) int {
	if start >= len(line) {
		return start
	}
	switch line[start] {
	case '"', '\'':
		return quotedEnd(line, start)
	case '[', '{':
		depth := 0
		for i := start; i < len(line); i++ {
			switch line[i] {
			case '"', '\'':
				end := quotedEnd(line, i)
				if end < 0 {
					return -1
				}
				i = end - 1
			case '[', '{':
				depth++
			case ']', '}':
				if depth--; depth == 0 {
					return i + 1
				}
			}
		}
		return -1
	}
	return plainEnd(line, start)
}

// quotedEnd returns the offset just past the quoted string opening at
// line[start], or -1. In "..." a backslash escapes the next byte; in '...'
// a doubled quote is a literal quote.
func quotedEnd(line []byte, start int) int {
	q := line[start]
	for i := start + 1; i < len(line); i++ {
		switch {
		case q == '"' && line[i] == '\\':
			i++
		case line[i] == q:
			if q == '\'' && i+1 < len(line) && line[i+1] == '\'' {
				i++
				continue
			}
			return i + 1
		}
	}
	return -1
}

// plainEnd returns where unquoted text starting at line[start] ends: before a
// comment (a "#" that follows a blank) or the line ending, minus trailing blanks.
func plainEnd(line []byte, start int) int {
	end := len(bytes.TrimRight(line, "\r\n"))
	for i := start + 1; i < end; i++ {
		if line[i] == '#' && (line[i-1] == ' ' || line[i-1] == '\t') {
			end = i
			break
		}
	}
	for end > start && (line[end-1] == ' ' || line[end-1] == '\t') {
		end--
	}
	return end
}

// onlyComment reports whether rest (what follows a token on its line) holds
// nothing but blanks and an optional comment.
func onlyComment(rest []byte) bool {
	trimmed := bytes.TrimLeft(rest, " \t")
	if len(bytes.TrimRight(trimmed, "\r\n")) == 0 {
		return true
	}
	return trimmed[0] == '#' && len(trimmed) < len(rest)
}

// colOffset converts a 1-based column counted in characters (as yaml.v3
// reports it) to a byte offset into line.
func colOffset(line []byte, col int) int {
	off := 0
	for i := 1; i < col && off < len(line); i++ {
		_, size := utf8.DecodeRune(line[off:])
		off += size
	}
	return off
}
