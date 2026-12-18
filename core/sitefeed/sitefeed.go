// Package sitefeed writes an Astro site's RSS feed and robots.txt (ADR 0083). A file is the app's only if it is exactly
// what the app writes from the settings in its own first line; anything else at those paths is the site's own.
package sitefeed

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"strings"

	"github.com/Omasiv/app/core/repo"
)

// Paths of the files, in the site.
const (
	FeedPath   = "src/pages/rss.xml.js"
	RobotsPath = "public/robots.txt"
)

const (
	feedMarker   = "// omasiv-feed: "
	robotsMarker = "# omasiv-robots"
)

// Settings are what the feed says about the site. They live in the feed file's first line.
type Settings struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	URL         string `json:"url"`        // the site's address, including any folder it is served from
	Collection  string `json:"collection"` // the content collection the feed lists
	Limit       int    `json:"limit"`      // items, 1 to 100
}

// Validate checks the settings against the site's collections.
func (s Settings) Validate(collections []string) error {
	if strings.TrimSpace(s.Title) == "" {
		return errors.New("the feed needs a title")
	}
	u, err := url.Parse(s.URL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return errors.New("the site address must be an absolute http or https address")
	}
	found := false
	for _, c := range collections {
		found = found || c == s.Collection
	}
	if !found {
		return fmt.Errorf("the feed lists a collection the site does not have: %q", s.Collection)
	}
	if s.Limit < 1 || s.Limit > 100 {
		return errors.New("the item limit must be from 1 to 100")
	}
	return nil
}

// Feed renders the feed file for settings.
func Feed(s Settings) ([]byte, error) {
	line, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	var b strings.Builder
	b.WriteString(feedMarker + string(line) + "\n")
	b.WriteString("// Written by Omasiv (ADR 0083). Change the feed in Omasiv; a hand edit makes this the site's own file.\n")
	b.WriteString("import { getCollection } from 'astro:content';\n\n")
	b.WriteString("const settings = " + string(line) + ";\n")
	b.WriteString(feedBody)
	return []byte(b.String()), nil
}

// feedBody is the endpoint: RSS 2.0 built from one collection, with no dependencies.
const feedBody = `
const escape = (s) =>
  String(s ?? '')
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;');

export async function GET() {
  const site = new URL(settings.url);
  const entries = (await getCollection(settings.collection))
    .filter((e) => !e.data.draft)
    .sort((a, b) => new Date(b.data.date ?? 0) - new Date(a.data.date ?? 0))
    .slice(0, settings.limit);
  const items = entries
    .map((e) => {
      const link = new URL('/' + settings.collection + '/' + e.id + '/', site).href;
      const date = e.data.date ? '<pubDate>' + new Date(e.data.date).toUTCString() + '</pubDate>' : '';
      return '    <item>\n' +
        '      <title>' + escape(e.data.title) + '</title>\n' +
        '      <link>' + escape(link) + '</link>\n' +
        '      <guid isPermaLink="true">' + escape(link) + '</guid>\n' +
        '      <description>' + escape(e.data.description) + '</description>\n' +
        (date ? '      ' + date + '\n' : '') +
        '    </item>';
    })
    .join('\n');
  const xml = '<?xml version="1.0" encoding="UTF-8"?>\n' +
    '<rss version="2.0">\n  <channel>\n' +
    '    <title>' + escape(settings.title) + '</title>\n' +
    '    <link>' + escape(site.href) + '</link>\n' +
    '    <description>' + escape(settings.description) + '</description>\n' +
    items + (items ? '\n' : '') +
    '  </channel>\n</rss>\n';
  return new Response(xml, { headers: { 'Content-Type': 'application/rss+xml; charset=utf-8' } });
}
`

// Robots renders the robots.txt file: every crawler may read the site.
func Robots() []byte {
	return []byte(robotsMarker + "\nUser-agent: *\nAllow: /\n")
}

// File is what the site has at one path.
type File struct {
	Present   bool
	Owned     bool   // exactly what the app writes from its own settings
	FirstLine string // the first line, for the site's own files
	Settings  Settings
}

// ReadFeed reports the feed file, and its settings when the app wrote it. A file the app did not write has no settings.
func ReadFeed(site fs.FS) (File, error) {
	b, err := fs.ReadFile(site, FeedPath)
	if errors.Is(err, fs.ErrNotExist) {
		return File{}, nil
	}
	if err != nil {
		return File{}, err
	}
	f := File{Present: true, FirstLine: firstLine(b)}
	raw, ok := strings.CutPrefix(firstLine(b), feedMarker)
	if !ok {
		return f, nil
	}
	var s Settings
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		return f, nil
	}
	want, err := Feed(s)
	if err != nil || string(want) != string(b) {
		return f, nil
	}
	f.Owned, f.Settings = true, s
	return f, nil
}

// ReadRobots reports the robots.txt file at the Astro path.
func ReadRobots(site fs.FS) (File, error) { return ReadRobotsAt(site, RobotsPath) }

// ReadRobotsAt reports a robots.txt file at p.
func ReadRobotsAt(site fs.FS, p string) (File, error) {
	b, err := fs.ReadFile(site, p)
	if errors.Is(err, fs.ErrNotExist) {
		return File{}, nil
	}
	if err != nil {
		return File{}, err
	}
	return File{Present: true, Owned: string(b) == string(Robots()), FirstLine: firstLine(b)}, nil
}

func firstLine(b []byte) string {
	s, _, _ := strings.Cut(string(b), "\n")
	return strings.TrimSuffix(s, "\r")
}

// ErrSiteOwned is the refusal to write over a feed the site has written itself.
var ErrSiteOwned = &repo.Error{Code: repo.CodeInvalid, Err: errors.New("the site has its own feed file; it is not changed")}
