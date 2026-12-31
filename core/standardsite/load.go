package standardsite

import (
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"time"
)

// LoadSettings reads the site's settings file. found is false when the site has none, which means atproto
// is off for it. A file that is not YAML is an error that names the file. What the settings say is checked
// against the site's collections by Validate, which the publish step calls.
func LoadSettings(site fs.FS) (s Settings, found bool, err error) {
	data, err := fs.ReadFile(site, SettingsFile)
	if errors.Is(err, fs.ErrNotExist) {
		return Settings{}, false, nil
	}
	if err != nil {
		return Settings{}, false, err
	}
	s, err = ParseSettings(data)
	if err != nil {
		return Settings{}, true, errors.New(SettingsFile + ": " + err.Error())
	}
	return s, true, nil
}

// DocumentFromEntry builds an entry's document from its frontmatter and body (pressroom ADR 0016). The
// title falls back to the slug. The published time is the entry's date when it has one, else now; the
// updated time is now. bskyKey names the frontmatter key that holds the entry's Bluesky post reference;
// "" leaves it out.
func DocumentFromEntry(slug string, fields map[string]any, body string, now time.Time, bskyKey string) Document {
	d := Document{
		Slug:        slug,
		Title:       firstText(fields, "title", "name", "heading"),
		Description: firstText(fields, "description", "summary", "excerpt", "subtitle"),
		Text:        MarkdownText(body),
		Tags:        stringList(fields["tags"]),
		Published:   now.UTC(),
		Updated:     now.UTC(),
	}
	if t, ok := entryTime(fields); ok {
		d.Published = t
	}
	if d.Title == "" {
		d.Title = slug
	}
	if bskyKey != "" {
		if b, ok := fields[bskyKey].(map[string]any); ok {
			uri, _ := b["uri"].(string)
			cid, _ := b["cid"].(string)
			if uri != "" && cid != "" {
				d.BskyPost = &StrongRef{URI: uri, CID: cid}
			}
		}
	}
	return d
}

// PostFromEntry is DocumentFromEntry for a post to another service: its Text leaves out the images' alt text.
func PostFromEntry(slug string, fields map[string]any, body string, now time.Time) Document {
	return DocumentFromEntry(slug, fields, withoutImages(body), now, "")
}

// firstText is the first of keys present with a scalar value, as text.
func firstText(f map[string]any, keys ...string) string {
	for _, k := range keys {
		switch v := f[k].(type) {
		case string:
			if v != "" {
				return v
			}
		case nil, map[string]any, []any:
		default:
			return fmt.Sprint(v)
		}
	}
	return ""
}

// entryTime reads an entry's date from the first of the date keys that parses.
func entryTime(f map[string]any) (time.Time, bool) {
	for _, k := range []string{"date", "pubDate", "published", "publishDate"} {
		switch v := f[k].(type) {
		case time.Time:
			return v.UTC(), true
		case string:
			for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05", "2006-01-02 15:04:05", "2006-01-02"} {
				if t, err := time.Parse(layout, strings.TrimSpace(v)); err == nil {
					return t.UTC(), true
				}
			}
		}
	}
	return time.Time{}, false
}

// stringList is the entry's tags as text: at most 50, each cut to 100 characters.
func stringList(v any) []string {
	var out []string
	xs, _ := v.([]any)
	for _, x := range xs {
		if s, ok := x.(string); ok && strings.TrimSpace(s) != "" && len(out) < maxTags {
			out = append(out, truncate(strings.TrimSpace(s), maxTagLen))
		}
	}
	return out
}
