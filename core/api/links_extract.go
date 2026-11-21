package api

import (
	"bytes"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// rawLink is one link found in an entry body.
type rawLink struct {
	URL  string
	Text string // link text, cut at 80 runes; "" for autolinks and definitions
	Line int    // 1-based line within the body
	Col  int    // byte offset of URL within that line
}

const linkTextRunes = 80

var (
	mdLinkRef = regexp.MustCompile(
		`(!?)\[([^\]]*)\]\(\s*(?:<([^>]+)>|((?:[^()\s]|\([^()\s]*\))+))`,
	)
	mdImageSpan = regexp.MustCompile(`!\[[^\]]*\]\([^)]*\)`)
	htmlAnchor  = regexp.MustCompile(`(?i)<a\b[^>]*?\bhref\s*=\s*["']([^"']+)["']`)
	autolinkRef = regexp.MustCompile(`<(https?://[^>\s]+)>`)
	defLinkRef  = regexp.MustCompile(`(?m)^ {0,3}\[[^\]^][^\]]*\]:[ \t]*(?:<([^>]+)>|(\S+))`)
	bareLinkRef = regexp.MustCompile(`https?://(?:[^\s<>()\]"']|\([^\s<>()]*\))+`)
	// Inline code opened and closed by two backticks, which may hold single ones.
	inlineCodeDouble = regexp.MustCompile("``(?:[^`]|`[^`])+``")
	htmlTagSpan      = regexp.MustCompile(`<[a-zA-Z/][^>]*>`)
)

// maskSpans blanks the given regexps' matches in s with spaces, keeping
// every newline and the byte length, so offsets, lines and columns stay true.
func maskSpans(s string, res ...*regexp.Regexp) string {
	b := []byte(s)
	for _, re := range res {
		for _, m := range re.FindAllIndex(b, -1) {
			for i := m[0]; i < m[1]; i++ {
				if b[i] != '\n' && b[i] != '\r' {
					b[i] = ' '
				}
			}
		}
	}
	return string(b)
}

// extractLinks lists the links in body in order of appearance, duplicates
// kept: markdown links, HTML anchors, autolinks, bare URLs and reference
// definitions. Images, code blocks, inline code and HTML comments are left out.
func extractLinks(body string) []rawLink {
	vis := maskIndentedCode(
		maskSpans(body, codeFence, tildeFence, htmlComment, inlineCodeDouble, inlineCode),
	)
	type hit struct {
		at        int
		url, text string
	}
	var hits []hit
	taken := map[int]bool{}
	var covered [][2]int
	add := func(at int, u, text string) {
		if u == "" || taken[at] {
			return
		}
		taken[at] = true
		hits = append(hits, hit{at, u, text})
	}
	for _, m := range mdImageSpan.FindAllStringIndex(vis, -1) {
		covered = append(covered, [2]int{m[0], m[1]})
	}
	for _, m := range mdLinkRef.FindAllStringSubmatchIndex(vis, -1) {
		covered = append(covered, [2]int{m[0], m[1]})
		if m[3] > m[2] { // "!" before "[": an image
			continue
		}
		g := 6
		if m[6] < 0 {
			g = 8
		}
		add(m[g], vis[m[g]:m[g+1]], cutRunes(vis[m[4]:m[5]], linkTextRunes))
	}
	for _, m := range htmlAnchor.FindAllStringSubmatchIndex(vis, -1) {
		add(m[2], vis[m[2]:m[3]], "")
	}
	for _, m := range autolinkRef.FindAllStringSubmatchIndex(vis, -1) {
		add(m[2], vis[m[2]:m[3]], "")
	}
	for _, m := range defLinkRef.FindAllStringSubmatchIndex(vis, -1) {
		covered = append(covered, [2]int{m[0], m[1]})
		g := 2
		if m[2] < 0 {
			g = 4
		}
		add(m[g], vis[m[g]:m[g+1]], "")
	}
	for _, m := range htmlTagSpan.FindAllStringIndex(vis, -1) {
		covered = append(covered, [2]int{m[0], m[1]})
	}
	for _, m := range bareLinkRef.FindAllStringIndex(vis, -1) {
		if inside(covered, m[0]) {
			continue
		}
		u := strings.TrimRight(vis[m[0]:m[1]], ".,;:!?'\"*_~")
		add(m[0], u, "")
	}
	sort.Slice(hits, func(i, j int) bool { return hits[i].at < hits[j].at })
	out := make([]rawLink, 0, len(hits))
	for _, h := range hits {
		start := strings.LastIndexByte(vis[:h.at], '\n') + 1
		out = append(
			out,
			rawLink{
				URL:  h.url,
				Text: h.text,
				Line: 1 + strings.Count(vis[:h.at], "\n"),
				Col:  h.at - start,
			},
		)
	}
	return out
}

// maskIndentedCode blanks indented code blocks: lines indented four spaces or
// a tab that follow a blank line or another such line. An indented line right
// after a paragraph or list item is a continuation, not code. Lengths and
// newlines are kept.
func maskIndentedCode(s string) string {
	lines := strings.SplitAfter(s, "\n")
	prevOK := true // the start of the body counts as after a blank line
	for i, ln := range lines {
		trim := strings.TrimRight(ln, "\r\n")
		switch {
		case strings.TrimSpace(trim) == "":
		case prevOK && (strings.HasPrefix(trim, "    ") || strings.HasPrefix(trim, "\t")):
			b := []byte(ln)
			for j := range b {
				if b[j] != '\n' && b[j] != '\r' {
					b[j] = ' '
				}
			}
			lines[i] = string(b)
		default:
			prevOK = false
			continue
		}
		prevOK = true
	}
	return strings.Join(lines, "")
}

func inside(spans [][2]int, at int) bool {
	for _, s := range spans {
		if at >= s[0] && at < s[1] {
			return true
		}
	}
	return false
}

func cutRunes(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

var (
	atxHeading    = regexp.MustCompile(`(?m)^ {0,3}#{1,6}[ \t]+(.*?)(?:[ \t]+#+)?[ \t]*$`)
	setextHeading = regexp.MustCompile(
		"(?m)^ {0,3}([^\\s#>*+\\-=`|][^\\n]*)\\n {0,3}(?:=+|-+)[ \\t]*$",
	)
	customID    = regexp.MustCompile(`[ \t]*\{#([^}\s]+)\}[ \t]*$`)
	htmlID      = regexp.MustCompile(`(?i)\bid\s*=\s*["']([^"']+)["']`)
	mdLinkInTxt = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)
)

// headingAnchors lists the fragments a body answers to: GitHub/Goldmark-style
// slugs of its headings (repeats get -1, -2), explicit {#id}s and HTML id
// attributes. Headings inside code fences are ignored.
func headingAnchors(body string) map[string]bool { return headingAnchorsFor(body, false) }

func headingAnchorsFor(body string, zola bool) map[string]bool {
	out := map[string]bool{}
	for _, a := range headingList(body, zola) {
		out[a] = true
	}
	return out
}

// headingList is headingAnchors in order of appearance (headings first, then
// HTML ids). zola collapses runs of dashes in slugs, as Zola does.
func headingList(body string, zola bool) []string {
	vis := maskSpans(body, codeFence, tildeFence, htmlComment)
	type head struct {
		at   int
		text string
	}
	var heads []head
	for _, m := range atxHeading.FindAllStringSubmatchIndex(vis, -1) {
		heads = append(heads, head{m[0], vis[m[2]:m[3]]})
	}
	for _, m := range setextHeading.FindAllStringSubmatchIndex(vis, -1) {
		heads = append(heads, head{m[0], strings.TrimSpace(vis[m[2]:m[3]])})
	}
	sort.Slice(heads, func(i, j int) bool { return heads[i].at < heads[j].at })
	var out []string
	seen := map[string]int{}
	for _, h := range heads {
		text := h.text
		if c := customID.FindStringSubmatch(text); c != nil {
			out = append(out, c[1])
			continue
		}
		slug := anchorSlug(mdLinkInTxt.ReplaceAllString(text, "$1"), zola)
		if slug == "" {
			continue
		}
		n := seen[slug]
		seen[slug]++
		if n > 0 {
			out = append(out, slug+"-"+strconv.Itoa(n))
		} else {
			out = append(out, slug)
		}
	}
	for _, m := range htmlID.FindAllStringSubmatch(vis, -1) {
		out = append(out, m[1])
	}
	return out
}

func anchorSlug(s string, zola bool) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_':
			b.WriteRune(r)
		case unicode.IsSpace(r):
			b.WriteByte('-')
		}
	}
	out := b.String()
	if zola {
		for strings.Contains(out, "--") {
			out = strings.ReplaceAll(out, "--", "-")
		}
		out = strings.Trim(out, "-")
	}
	return out
}

// bodyStartLine is the 1-based line of file where body begins: 1 when the
// file has no front matter (or body is not found in it).
func bodyStartLine(file, body []byte) int {
	if len(body) == 0 {
		return 1
	}
	i := bytes.LastIndex(file, body)
	if i < 0 {
		return 1
	}
	return 1 + bytes.Count(file[:i], []byte("\n"))
}

// isExternal reports whether u points off the site: http://, https:// or //host.
func isExternal(u string) bool {
	l := strings.ToLower(u)
	return strings.HasPrefix(l, "http://") || strings.HasPrefix(l, "https://") ||
		(strings.HasPrefix(u, "//") && !strings.HasPrefix(u, "///"))
}

// skipScheme reports whether u uses a scheme that is never checked.
func skipScheme(u string) bool {
	l := strings.ToLower(strings.TrimSpace(u))
	for _, p := range []string{"mailto:", "tel:", "javascript:", "data:"} {
		if strings.HasPrefix(l, p) {
			return true
		}
	}
	return false
}
