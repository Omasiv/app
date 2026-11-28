package maps

import (
	"net/url"
	"regexp"
	"strings"
)

// labelMax is the longest label an export draws, in characters, before an ellipsis.
const labelMax = 28

var (
	junkDigits = regexp.MustCompile(`^[\d\s:._\-/]+$`)
	junkScheme = regexp.MustCompile(`(?i)^https?:?/*…?\.*$`)
	slugExt    = regexp.MustCompile(`(?i)\.[a-z0-9]+$`)
	slugDate   = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}[-_ ]?`)
	slugNum    = regexp.MustCompile(`^\d+[-_ ]`)
	slugDash   = regexp.MustCompile(`[-_]+`)
	httpPrefix = regexp.MustCompile(`(?i)^https?://`)
)

// labelJunk reports whether s says nothing: digits, dates, times and bare
// scheme stubs.
func labelJunk(s string) bool {
	t := strings.TrimSpace(s)
	return len([]rune(t)) < 2 || junkDigits.MatchString(t) || junkScheme.MatchString(t)
}

func labelFirstWords(s string, n int) string {
	words := strings.Fields(s)
	if len(words) > n {
		words = words[:n]
	}
	return strings.Join(words, " ")
}

// labelURL is "example.com/blog/post" for a web address: the domain and a short
// tail of the path. It reports false for anything else.
func labelURL(raw string) (string, bool) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", false
	}
	host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	path := strings.TrimRight(u.EscapedPath(), "/")
	if len(path) <= 1 {
		return host, true
	}
	if r := []rune(path); len(r) > 18 {
		path = "…" + string(r[len(r)-16:])
	}
	return host + path, true
}

// labelSlug is a readable name from an entry's file: "2024-01-05-hello-world.md"
// gives "hello world".
func labelSlug(key string) string {
	parts := strings.Split(key, ":")
	var path string
	if len(parts) > 2 {
		path = strings.Join(parts[2:], ":")
	} else if len(parts) > 1 {
		path = strings.Join(parts[1:], ":")
	}
	base := path[strings.LastIndex(path, "/")+1:]
	base = slugExt.ReplaceAllString(base, "")
	base = slugDate.ReplaceAllString(base, "")
	base = slugNum.ReplaceAllString(base, "")
	base = slugDash.ReplaceAllString(base, " ")
	return strings.TrimSpace(base)
}

// NodeLabel is the text a node shows in an export, in the same order the app
// uses (ui/app/src/maps/nodeLabel.ts): the title when it says something, else
// the first words of its note, else a name from an entry's file, else a link's
// domain and path. It is not truncated; see exportLabel.
func NodeLabel(n Node) string {
	if n.Type == URL || httpPrefix.MatchString(strings.TrimSpace(n.Title)) {
		raw := n.URL
		if raw == "" {
			raw = n.Title
		}
		if l, ok := labelURL(raw); ok {
			return l
		}
	}
	if !labelJunk(n.Title) {
		return strings.TrimSpace(n.Title)
	}
	if !labelJunk(n.Note) {
		return labelFirstWords(n.Note, 5)
	}
	if n.Type == Entry {
		if s := labelSlug(n.Key); !labelJunk(s) {
			return s
		}
	}
	if n.URL != "" {
		if l, ok := labelURL(n.URL); ok {
			return l
		}
	}
	if t := strings.TrimSpace(n.Title); t != "" {
		return t
	}
	return n.Key
}

// exportLabel is NodeLabel on one line, cut at labelMax characters with an ellipsis.
func exportLabel(n Node) string {
	s := strings.Join(strings.Fields(NodeLabel(n)), " ")
	r := []rune(s)
	if len(r) > labelMax {
		return string(r[:labelMax-1]) + "…"
	}
	return s
}
