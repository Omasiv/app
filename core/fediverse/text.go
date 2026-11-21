package fediverse

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	urlPattern      = regexp.MustCompile(`https?://\S+`)
	blankRunPattern = regexp.MustCompile(`\n{3,}`)
)

// CountChars is how many characters a server counts in text: one per code
// point, with every link counted as urlChars however long it is.
func CountChars(text string, urlChars int) int {
	n, last := 0, 0
	for _, m := range urlPattern.FindAllStringIndex(text, -1) {
		n += utf8.RuneCountInString(text[last:m[0]]) + urlChars
		last = m[1]
	}
	return n + utf8.RuneCountInString(text[last:])
}

// TextFields are the values a post template can use.
type TextFields struct {
	Title, URL, Summary string
	Body                string // the entry's text without markup
	Date                string // "2006-01-02"
	Tags                []string
	// Fields are the entry's other frontmatter values by name, for {name}.
	Fields map[string]string
}

var tokenPattern = regexp.MustCompile(`\{([A-Za-z_][A-Za-z0-9_]*)\}`)

// BuildText fills a template ({title} {url} {summary} {body} {tags} {date}, or
// the name of one of the entry's fields) and shortens it to limit characters.
// Shortening goes in order: the body (cut at a word), the summary, tags from the
// end, then the title, each ending in an ellipsis where text was cut. The link
// is never cut. A value is never read again as a token.
func BuildText(template string, f TextFields, limit, urlChars int) string {
	title, summary := strings.TrimSpace(f.Title), strings.TrimSpace(f.Summary)
	body := strings.TrimSpace(f.Body)
	tags := hashtags(f.Tags)
	render := func() string {
		return tidy(tokenPattern.ReplaceAllStringFunc(template, func(tok string) string {
			switch name := tok[1 : len(tok)-1]; name {
			case "title":
				return title
			case "summary":
				return summary
			case "body":
				return body
			case "tags":
				return strings.Join(tags, " ")
			case "url":
				return f.URL
			case "date":
				return f.Date
			default:
				return strings.TrimSpace(f.Fields[name])
			}
		}))
	}
	out := render()
	for limit > 0 { // a limit of 0 means none: nothing is cut
		over := CountChars(out, urlChars) - limit
		if over <= 0 {
			return out
		}
		switch {
		case body != "":
			body = shorten(body, over, cutWords)
		case summary != "":
			summary = shorten(summary, over, cutRunes)
		case len(tags) > 0:
			tags = tags[:len(tags)-1]
		case title != "":
			title = shorten(title, over, cutRunes)
		default:
			return out
		}
		out = render()
	}
	return out
}

// shorten cuts over characters from s; if that makes no progress (a trailing
// link keeps the ellipsis apart) it drops s.
func shorten(s string, over int, cut func(string, int) string) string {
	c := cut(s, over)
	if utf8.RuneCountInString(c) >= utf8.RuneCountInString(s) {
		return ""
	}
	return c
}

// cutWords is cutRunes, backed off to the end of a whole word.
func cutWords(s string, over int) string {
	c := cutRunes(s, over)
	if c == "" {
		return ""
	}
	tail := "…"
	head := strings.TrimSuffix(c, "…")
	if strings.HasSuffix(head, " ") {
		head, tail = strings.TrimRight(head, " "), " …"
	}
	if rest := s[len(head):]; rest != "" && !unicode.IsSpace([]rune(rest)[0]) {
		if i := strings.LastIndexFunc(head, unicode.IsSpace); i > 0 {
			head = strings.TrimRightFunc(head[:i], unicode.IsSpace)
		}
	}
	return head + tail
}

// cutRunes removes over characters from s, leaving room for an ellipsis. A
// link is never cut in the middle: a cut that lands inside one goes before it.
func cutRunes(s string, over int) string {
	r := []rune(s)
	keep := len(r) - over - 1
	if keep <= 0 {
		return ""
	}
	cut := len(string(r[:keep]))
	for _, m := range urlPattern.FindAllStringIndex(s, -1) {
		if m[0] < cut && cut < m[1] {
			cut = m[0]
			break
		}
	}
	head := strings.TrimRightFunc(s[:cut], unicode.IsSpace)
	if head == "" {
		return ""
	}
	// A whole link at the end stays whole: the ellipsis goes after a space, or it would join the link.
	for _, m := range urlPattern.FindAllStringIndex(head, -1) {
		if m[1] == len(head) {
			return head + " …"
		}
	}
	return head + "…"
}

// hashtags turns tags into #tags: letters, digits and underscores only.
func hashtags(tags []string) []string {
	var out []string
	for _, t := range tags {
		var b strings.Builder
		for _, r := range t {
			if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' {
				b.WriteRune(r)
			}
		}
		if b.Len() > 0 {
			out = append(out, "#"+b.String())
		}
	}
	return out
}

// tidy closes the gaps an empty value leaves: no run of blank lines, no blank edges.
func tidy(s string) string {
	return strings.TrimSpace(blankRunPattern.ReplaceAllString(s, "\n\n"))
}
