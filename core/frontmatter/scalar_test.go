package frontmatter

import "testing"

func TestTokenEnd(t *testing.T) {
	tests := []struct {
		line  string
		start int
		token string
	}{
		{`title: "Post 1"   # keep me`, 7, `"Post 1"`},
		{`title: "a \" b" # c`, 7, `"a \" b"`},
		{`title: "a \\" # c`, 7, `"a \\"`},
		{`title: 'it''s' # c`, 7, `'it''s'`},
		{`title: '' # c`, 7, `''`},
		{`title: plain text   # c`, 7, `plain text`},
		{`title: a#b`, 7, `a#b`},
		{`url: http://x/#frag`, 5, `http://x/#frag`},
		{`title: x`, 7, `x`},
		{"title: x  \r\n", 7, `x`},
		{"title: tab\t# c", 7, `tab`},
		{`tags: [a, "b ] c", [d]]  # c`, 6, `[a, "b ] c", [d]]`},
		{`m: {a: 1, b: {c: '}'}} # c`, 3, `{a: 1, b: {c: '}'}}`},
	}
	for _, tt := range tests {
		end := tokenEnd([]byte(tt.line), tt.start)
		if end < 0 {
			t.Errorf("%q: no token end found", tt.line)
		} else if got := tt.line[tt.start:end]; got != tt.token {
			t.Errorf("%q: token = %q, want %q", tt.line, got, tt.token)
		}
	}
	// A token that does not end on its line has no end.
	for _, line := range []string{`t: "open`, `t: 'open`, `t: [a, b`} {
		if end := tokenEnd([]byte(line), 3); end != -1 {
			t.Errorf("%q: end = %d, want -1", line, end)
		}
	}
}
