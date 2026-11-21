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
	Tags                []string
}

// BuildText fills a template ({title} {url} {summary} {tags}) and shortens it
// to limit characters. Shortening goes in order: the summary, then tags from
// the end, then the title, each ending in an ellipsis where text was cut. The
// link is never cut.
func BuildText(template string, f TextFields, limit, urlChars int) string {
	title, summary := strings.TrimSpace(f.Title), strings.TrimSpace(f.Summary)
	tags := hashtags(f.Tags)
	render := func() string {
		r := strings.NewReplacer(
			"{title}",
			title,
			"{summary}",
			summary,
			"{tags}",
			strings.Join(tags, " "),
			"{url}",
			f.URL,
		)
		return tidy(r.Replace(template))
	}
	out := render()
	for {
		over := CountChars(out, urlChars) - limit
		if over <= 0 {
			return out
		}
		switch {
		case summary != "":
			cut := cutRunes(summary, over)
			if utf8.RuneCountInString(cut) >= utf8.RuneCountInString(summary) {
				cut = "" // no progress (a trailing link keeps the ellipsis apart): drop it
			}
			summary = cut
		case len(tags) > 0:
			tags = tags[:len(tags)-1]
		case title != "":
			cut := cutRunes(title, over)
			if utf8.RuneCountInString(cut) >= utf8.RuneCountInString(title) {
				cut = ""
			}
			title = cut
		default:
			return out
		}
		out = render()
	}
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
