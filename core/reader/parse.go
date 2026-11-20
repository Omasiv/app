package reader

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	htmltomarkdown "github.com/JohannesKaufmann/html-to-markdown/v2"
	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"golang.org/x/net/html/charset"
)

// Feed is what a feed document says about itself and its items. Item ids and SourceID are set by the caller.
type Feed struct {
	Title   string
	SiteURL string
	Items   []Item
}

// ParseFeed reads RSS 2.0, Atom 1.0 or JSON Feed. base resolves relative links.
func ParseFeed(body []byte, base string) (Feed, error) {
	trim := bytes.TrimSpace(body)
	if len(trim) == 0 {
		return Feed{}, ErrNotAFeed
	}
	if trim[0] == '{' {
		return parseJSONFeed(trim, base)
	}
	dec := xml.NewDecoder(bytes.NewReader(trim))
	dec.CharsetReader = charset.NewReaderLabel
	dec.Strict = false
	for {
		tok, err := dec.Token()
		if err != nil {
			return Feed{}, fmt.Errorf("%w: %v", ErrNotAFeed, err)
		}
		start, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		switch start.Name.Local {
		case "rss", "RDF":
			return parseRSS(trim, base)
		case "feed":
			return parseAtom(trim, base)
		default:
			return Feed{}, ErrNotAFeed
		}
	}
}

// --- RSS 2.0 (and RSS 1.0 items, which share the field names)

type rssDoc struct {
	Channel struct {
		Title string    `xml:"title"`
		Link  string    `xml:"link"`
		Items []rssItem `xml:"item"`
	} `xml:"channel"`
	Items []rssItem `xml:"item"` // RSS 1.0 puts items beside the channel
}

type rssItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	GUID        string `xml:"guid"`
	PubDate     string `xml:"pubDate"`
	DCDate      string `xml:"date"`
	Description string `xml:"description"`
	Encoded     string `xml:"encoded"`
	Creator     string `xml:"creator"`
	Author      string `xml:"author"`
}

func parseRSS(body []byte, base string) (Feed, error) {
	var d rssDoc
	dec := xml.NewDecoder(bytes.NewReader(body))
	dec.CharsetReader = charset.NewReaderLabel
	dec.Strict = false
	if err := dec.Decode(&d); err != nil && err != io.EOF {
		return Feed{}, fmt.Errorf("%w: %v", ErrNotAFeed, err)
	}
	f := Feed{Title: clean(d.Channel.Title), SiteURL: resolve(base, d.Channel.Link)}
	items := append(d.Channel.Items, d.Items...)
	for _, it := range items {
		link := resolve(base, strings.TrimSpace(it.Link))
		item := Item{
			Title:     clean(it.Title),
			URL:       link,
			Author:    clean(firstNonEmpty(it.Creator, it.Author)),
			Published: parseTime(firstNonEmpty(it.PubDate, it.DCDate)),
		}
		body := firstNonEmpty(it.Encoded, it.Description)
		fillBody(&item, body, it.Encoded != "" || looksHTML(it.Description), link, it.Description)
		item.ID = firstNonEmpty(strings.TrimSpace(it.GUID), "")
		f.Items = append(f.Items, item)
	}
	return f, nil
}

// --- Atom 1.0

type atomDoc struct {
	Title   string      `xml:"title"`
	Links   []atomLink  `xml:"link"`
	Entries []atomEntry `xml:"entry"`
}

type atomLink struct {
	Href string `xml:"href,attr"`
	Rel  string `xml:"rel,attr"`
}

type atomText struct {
	Type string `xml:"type,attr"`
	Text string `xml:",innerxml"`
}

type atomEntry struct {
	ID        string     `xml:"id"`
	Title     atomText   `xml:"title"`
	Links     []atomLink `xml:"link"`
	Published string     `xml:"published"`
	Updated   string     `xml:"updated"`
	Summary   atomText   `xml:"summary"`
	Content   atomText   `xml:"content"`
	Author    string     `xml:"author>name"`
}

func (t atomText) value() (string, bool) {
	s := strings.TrimSpace(t.Text)
	s = strings.TrimPrefix(s, "<![CDATA[")
	s = strings.TrimSuffix(s, "]]>")
	if t.Type == "html" {
		return html.UnescapeString(s), true
	}
	if t.Type == "xhtml" {
		return s, true
	}
	return html.UnescapeString(s), false
}

func atomHref(links []atomLink, base string) string {
	pick := ""
	for _, l := range links {
		if l.Rel == "alternate" || l.Rel == "" {
			pick = l.Href
			break
		}
		if pick == "" && l.Rel != "self" && l.Rel != "enclosure" && l.Rel != "edit" {
			pick = l.Href
		}
	}
	return resolve(base, strings.TrimSpace(pick))
}

func parseAtom(body []byte, base string) (Feed, error) {
	var d atomDoc
	dec := xml.NewDecoder(bytes.NewReader(body))
	dec.CharsetReader = charset.NewReaderLabel
	dec.Strict = false
	if err := dec.Decode(&d); err != nil && err != io.EOF {
		return Feed{}, fmt.Errorf("%w: %v", ErrNotAFeed, err)
	}
	f := Feed{Title: clean(d.Title), SiteURL: atomHref(d.Links, base)}
	for _, e := range d.Entries {
		link := atomHref(e.Links, base)
		title, _ := e.Title.value()
		item := Item{
			Title:     clean(title),
			URL:       link,
			Author:    clean(e.Author),
			Published: parseTime(firstNonEmpty(e.Published, e.Updated)),
			ID:        strings.TrimSpace(e.ID),
		}
		content, contentHTML := e.Content.value()
		summary, summaryHTML := e.Summary.value()
		if content != "" {
			fillBody(&item, content, contentHTML, link, summary)
		} else {
			fillBody(&item, summary, summaryHTML, link, summary)
		}
		f.Items = append(f.Items, item)
	}
	return f, nil
}

// --- JSON Feed

type jsonFeed struct {
	Title       string `json:"title"`
	HomePageURL string `json:"home_page_url"`
	Items       []struct {
		ID            string `json:"id"`
		URL           string `json:"url"`
		Title         string `json:"title"`
		ContentHTML   string `json:"content_html"`
		ContentText   string `json:"content_text"`
		Summary       string `json:"summary"`
		DatePublished string `json:"date_published"`
		DateModified  string `json:"date_modified"`
		Author        struct {
			Name string `json:"name"`
		} `json:"author"`
		Authors []struct {
			Name string `json:"name"`
		} `json:"authors"`
	} `json:"items"`
}

func parseJSONFeed(body []byte, base string) (Feed, error) {
	var j jsonFeed
	if err := json.Unmarshal(body, &j); err != nil {
		return Feed{}, fmt.Errorf("%w: %v", ErrNotAFeed, err)
	}
	if j.Items == nil && j.Title == "" {
		return Feed{}, ErrNotAFeed
	}
	f := Feed{Title: clean(j.Title), SiteURL: resolve(base, j.HomePageURL)}
	for _, it := range j.Items {
		link := resolve(base, it.URL)
		author := it.Author.Name
		if author == "" && len(it.Authors) > 0 {
			author = it.Authors[0].Name
		}
		item := Item{
			ID: it.ID, Title: clean(it.Title), URL: link, Author: clean(author),
			Published: parseTime(firstNonEmpty(it.DatePublished, it.DateModified)),
		}
		if it.ContentHTML != "" {
			fillBody(&item, it.ContentHTML, true, link, it.Summary)
		} else {
			fillBody(&item, it.ContentText, false, link, it.Summary)
		}
		if item.Summary == "" {
			item.Summary = clean(it.Summary)
		}
		f.Items = append(f.Items, item)
	}
	return f, nil
}

// --- shared helpers

// fillBody sets Content (Markdown) and Summary (plain text) from a feed's body.
func fillBody(it *Item, body string, isHTML bool, base, summary string) {
	body = strings.TrimSpace(body)
	if body != "" {
		if isHTML {
			opts := []converter.ConvertOptionFunc{}
			if u, err := url.Parse(base); err == nil && u.Host != "" {
				opts = append(opts, converter.WithDomain(u.Scheme+"://"+u.Host))
			}
			if md, err := htmltomarkdown.ConvertString(body, opts...); err == nil {
				it.Content = strings.TrimSpace(md)
			}
		} else {
			it.Content = body
		}
	}
	s := summary
	if s == "" {
		s = body
	}
	it.Summary = snippet(s, 280)
}

var tagRE = regexp.MustCompile(`<[^>]*>`)

// snippet is plain text from s (which may be HTML), cut at n runes.
func snippet(s string, n int) string {
	s = html.UnescapeString(tagRE.ReplaceAllString(s, " "))
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	r := []rune(s)
	return strings.TrimSpace(string(r[:n])) + "…"
}

func looksHTML(s string) bool { return strings.ContainsAny(s, "<>") && tagRE.MatchString(s) }

func clean(s string) string {
	return strings.Join(strings.Fields(html.UnescapeString(tagRE.ReplaceAllString(s, ""))), " ")
}

func firstNonEmpty(ss ...string) string {
	for _, s := range ss {
		if strings.TrimSpace(s) != "" {
			return strings.TrimSpace(s)
		}
	}
	return ""
}

func resolve(base, ref string) string {
	if ref == "" {
		return ""
	}
	r, err := url.Parse(ref)
	if err != nil {
		return ref
	}
	if b, err := url.Parse(base); err == nil && base != "" {
		return b.ResolveReference(r).String()
	}
	return r.String()
}

var timeLayouts = []string{
	time.RFC3339, time.RFC3339Nano, time.RFC1123Z, time.RFC1123, time.RFC822Z, time.RFC822,
	"Mon, 2 Jan 2006 15:04:05 -0700", "Mon, 2 Jan 2006 15:04:05 MST", "2 Jan 2006 15:04:05 -0700",
	"2006-01-02T15:04:05", "2006-01-02 15:04:05", "2006-01-02",
}

func parseTime(s string) time.Time {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}
	}
	for _, l := range timeLayouts {
		if t, err := time.Parse(l, s); err == nil {
			return t.UTC()
		}
	}
	return time.Time{}
}
