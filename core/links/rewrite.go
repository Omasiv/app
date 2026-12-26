package links

import (
	"regexp"
	"sort"
	"strings"

	"github.com/Omasiv/app/core/schema"
)

var (
	// mdDest is the destination of a Markdown link or image: in angle brackets, or bare with balanced brackets.
	mdDest = regexp.MustCompile(`\]\(\s*(?:<([^<>\n]+)>|((?:[^()\s<>]|\([^()\s]*\))+))`)
	// htmlRef is an address in an HTML tag. A tag has one of each at most, so each kind is looked for alone.
	htmlRefs = []*regexp.Regexp{
		regexp.MustCompile(`(?i)<[a-z][^>]*?\shref\s*=\s*(?:"([^"]+)"|'([^']+)')`),
		regexp.MustCompile(`(?i)<[a-z][^>]*?\ssrc\s*=\s*(?:"([^"]+)"|'([^']+)')`),
		regexp.MustCompile(`(?i)<[a-z][^>]*?\sposter\s*=\s*(?:"([^"]+)"|'([^']+)')`),
	}
	// siteMarkup is what only the site's own generator can read: a template tag, or a srcset, whose addresses are a list.
	siteMarkup = regexp.MustCompile(`(?i)\{\{|\{%|\ssrcset\s*=`)
)

// visible is body with its code and comments blanked, byte for byte.
func visible(body string) string {
	return maskIndentedCode(maskSpans(body, codeFence, tildeFence, htmlComment, inlineCodeDouble, inlineCode))
}

// HasSiteMarkup reports whether body uses template tags or a srcset, which RewriteTargets does not follow.
func HasSiteMarkup(body string) bool { return siteMarkup.MatchString(visible(body)) }

// RewriteTargets gives rewrite the address of every link, image and reference definition in body, Markdown or HTML, and
// puts its answer in the address's place. Code, comments, bare web addresses and every other byte stay as they are.
func RewriteTargets(body string, rewrite func(target string) string) string {
	vis := visible(body)
	type span struct{ from, to int }
	var spans []span
	for _, re := range append([]*regexp.Regexp{mdDest, defLinkRef}, htmlRefs...) {
		for _, m := range re.FindAllStringSubmatchIndex(vis, -1) {
			if m[2] >= 0 {
				spans = append(spans, span{m[2], m[3]})
			} else {
				spans = append(spans, span{m[4], m[5]})
			}
		}
	}
	sort.Slice(spans, func(i, j int) bool { return spans[i].from < spans[j].from })
	var out strings.Builder
	last := 0
	for _, s := range spans {
		if s.from < last {
			continue
		}
		out.WriteString(body[last:s.from])
		out.WriteString(rewrite(body[s.from:s.to]))
		last = s.to
	}
	out.WriteString(body[last:])
	return out.String()
}

// EntryAddress is the address of an entry's page on its site, like "/posts/hello/": "" when it cannot be worked out.
func EntryAddress(c schema.Collection, entryPath string, fields map[string]any) string {
	if all := entryAddresses(c, entryPath, fields); len(all) > 0 {
		return all[0]
	}
	return ""
}
