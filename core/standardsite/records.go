package standardsite

import (
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

// The collections the product writes.
const (
	CollectionPublication = "site.standard.publication"
	CollectionDocument    = "site.standard.document"
)

// Field limits, as the lexicon sets them.
const (
	maxTitle       = 500
	maxDescription = 3000
	maxTextContent = 100_000
	maxTags        = 50
	maxTagLen      = 100
)

// StrongRef points at one record by URI and CID.
type StrongRef struct {
	URI string `json:"uri"`
	CID string `json:"cid"`
}

// PublicationRecord is the site.standard.publication record for the site.
func PublicationRecord(siteURL, name, description string) map[string]any {
	r := map[string]any{"$type": CollectionPublication, "url": siteURL, "name": name}
	if description != "" {
		r["description"] = description
	}
	return r
}

// Document is an entry's values, as the caller worked them out from its file.
type Document struct {
	Slug        string
	Title       string
	Description string
	// Text is the entry's body as plain text (MarkdownText turns Markdown into it).
	Text string
	Tags []string
	// Published is the entry's date; Updated is when this copy was made.
	Published time.Time
	Updated   time.Time
	// BskyPost is the entry's Bluesky post, once it has one.
	BskyPost *StrongRef
}

// DocumentRecord is the site.standard.document record for an entry in a collection. The publication
// must be set (the settings' publication URI). The path is the collection's URL pattern, filled in.
func DocumentRecord(s Settings, collection string, d Document) (map[string]any, error) {
	c, ok := s.Collections[collection]
	if !ok {
		return nil, invalid("the collection " + collection + " is not published")
	}
	if s.Publication == "" {
		return nil, invalid("the site has no publication record yet")
	}
	if d.Slug == "" {
		return nil, invalid("the entry has no slug")
	}
	title := strings.TrimSpace(d.Title)
	if title == "" {
		title = d.Slug
	}
	published := d.Published.UTC()
	updated := d.Updated.UTC()
	if updated.IsZero() {
		updated = time.Now().UTC()
	}
	r := map[string]any{
		"$type":       CollectionDocument,
		"site":        s.Publication,
		"title":       truncate(title, maxTitle),
		"path":        ExpandPath(c.URL, d.Slug, published),
		"publishedAt": published.Format(time.RFC3339),
		"updatedAt":   updated.Format(time.RFC3339),
	}
	if desc := strings.TrimSpace(d.Description); desc != "" {
		r["description"] = truncate(desc, maxDescription)
	}
	if text := strings.TrimSpace(d.Text); text != "" {
		r["textContent"] = truncate(text, maxTextContent)
	}
	if tags := cleanTags(d.Tags); len(tags) > 0 {
		r["tags"] = tags
	}
	if d.BskyPost != nil && d.BskyPost.URI != "" && d.BskyPost.CID != "" {
		r["bskyPostRef"] = *d.BskyPost
	}
	return r, nil
}

func cleanTags(tags []string) []string {
	var out []string
	for _, t := range tags {
		if t = strings.TrimSpace(t); t != "" {
			out = append(out, truncate(t, maxTagLen))
			if len(out) == maxTags {
				break
			}
		}
	}
	return out
}

var (
	mdFence    = regexp.MustCompile("(?m)^\\s*(```|~~~).*$")
	mdImage    = regexp.MustCompile(`!\[([^\]]*)\]\([^)]*\)`)
	mdLink     = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)
	mdHTML     = regexp.MustCompile(`<[^>]+>`)
	mdHeading  = regexp.MustCompile(`(?m)^\s{0,3}#{1,6}\s+`)
	mdQuote    = regexp.MustCompile(`(?m)^\s{0,3}>\s?`)
	mdList     = regexp.MustCompile(`(?m)^\s*([-*+]|\d+[.)])\s+`)
	mdEmphasis = regexp.MustCompile("(\\*\\*|__|\\*|_|~~|`)")
	mdBlank    = regexp.MustCompile(`\n{3,}`)
	mdShortcut = regexp.MustCompile(`(?m)^\{\{.*\}\}\s*$|\{\{[<%].*?[>%]\}\}`)
)

// MarkdownText is a plain-text copy of a Markdown body, for search: markup and shortcodes dropped,
// words kept.
func MarkdownText(body string) string {
	s := strings.ReplaceAll(body, "\r\n", "\n")
	for _, re := range []*regexp.Regexp{mdFence, mdShortcut, mdHTML, mdHeading, mdQuote, mdList} {
		s = re.ReplaceAllString(s, "")
	}
	s = mdImage.ReplaceAllString(s, "$1")
	s = mdLink.ReplaceAllString(s, "$1")
	s = mdEmphasis.ReplaceAllString(s, "")
	s = mdBlank.ReplaceAllString(s, "\n\n")
	return strings.TrimSpace(s)
}

// withoutImages is a Markdown body without its images, for a post: they go with it as attachments, and their alt text is
// not part of what it says.
func withoutImages(body string) string { return mdImage.ReplaceAllString(body, "") }

// truncate keeps the first n characters (code points) of s.
func truncate(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n])
}
