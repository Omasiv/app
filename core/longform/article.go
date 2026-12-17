// Package longform prepares a published entry as an article for a long-form platform (dev.to, later others): trimmed
// title and tags, a body whose relative links and images are absolute, a canonical address and warnings for what the
// platform will not render. It sends nothing (ADR 0034).
package longform

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

var (
	// ErrEmptyTitle: an article needs a title.
	ErrEmptyTitle = errors.New("the entry has no title to post")
	// ErrEmptyBody: an article needs text.
	ErrEmptyBody = errors.New("the entry has no text to post")
)

// Options say where the entry lives.
type Options struct {
	SiteURL  string // the deployed site, https, no trailing slash
	EntryURL string // the entry's own address; also the canonical URL
}

// Article is what a platform client sends.
type Article struct {
	Title, Markdown, CanonicalURL, Cover, Description string
	Tags                                              []string
	// Warnings name what the platform will probably not render (shortcodes).
	Warnings []string
}

var (
	// An inline link or image target: ](target) or ](target "title").
	linkPattern = regexp.MustCompile(`\]\(([^)\s]+)((?:\s+"[^"]*")?)\)`)
	shortcodes  = regexp.MustCompile(`\{\{[<%].*?[>%]\}\}|\{%.*?%\}`)
	inlineCode  = regexp.MustCompile("`[^`\n]*`")
	fenceStart  = regexp.MustCompile("^\\s{0,3}(`{3,}|~{3,})")
)

// Prepare builds the article. Code (fenced or inline) is never touched.
func Prepare(title, body string, tags []string, cover string, o Options) (Article, error) {
	title, body = strings.TrimSpace(title), strings.TrimSpace(body)
	switch {
	case title == "":
		return Article{}, ErrEmptyTitle
	case body == "":
		return Article{}, ErrEmptyBody
	}
	a := Article{Title: title, CanonicalURL: o.EntryURL, Tags: CleanTags(tags)}
	if c := strings.TrimSpace(cover); c != "" {
		a.Cover = absolute(c, o)
	}
	lines := strings.Split(body, "\n")
	fence := ""
	for i, line := range lines {
		if m := fenceStart.FindStringSubmatch(line); m != nil {
			switch {
			case fence == "":
				fence = m[1][:1]
				continue
			case strings.HasPrefix(m[1], fence):
				fence = ""
				continue
			}
		}
		if fence != "" {
			continue
		}
		lines[i] = prose(line, o, &a)
	}
	a.Markdown = strings.Join(lines, "\n")
	return a, nil
}

// prose rewrites links and notes shortcodes in one line, leaving inline code alone.
func prose(line string, o Options, a *Article) string {
	var out strings.Builder
	last := 0
	for _, m := range inlineCode.FindAllStringIndex(line, -1) {
		out.WriteString(text(line[last:m[0]], o, a))
		out.WriteString(line[m[0]:m[1]])
		last = m[1]
	}
	out.WriteString(text(line[last:], o, a))
	return out.String()
}

func text(s string, o Options, a *Article) string {
	for _, sc := range shortcodes.FindAllString(s, -1) {
		a.Warnings = append(a.Warnings, fmt.Sprintf(
			"%s is a site shortcode and will not render on the platform", sc))
	}
	return linkPattern.ReplaceAllStringFunc(s, func(m string) string {
		sub := linkPattern.FindStringSubmatch(m)
		return "](" + absolute(sub[1], o) + sub[2] + ")"
	})
}

// absolute resolves a link target against the entry's address. Absolute addresses, protocol-relative ones, fragments
// and other schemes are left as they are.
func absolute(target string, o Options) string {
	if strings.HasPrefix(target, "#") || strings.HasPrefix(target, "//") {
		return target
	}
	u, err := url.Parse(target)
	if err != nil || u.Scheme != "" {
		return target
	}
	if strings.HasPrefix(target, "/") {
		return strings.TrimSuffix(o.SiteURL, "/") + target
	}
	base, err := url.Parse(o.EntryURL)
	if err != nil || base.Scheme == "" {
		return target
	}
	return base.ResolveReference(u).String()
}

// CleanTags trims tags, drops empties and repeats. (The dev.to client makes the stricter rules for its own tags.)
func CleanTags(tags []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, t := range tags {
		t = strings.TrimSpace(t)
		if t == "" || seen[t] {
			continue
		}
		seen[t] = true
		out = append(out, t)
	}
	return out
}
