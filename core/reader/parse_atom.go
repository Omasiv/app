package reader

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"strings"

	"golang.org/x/net/html/charset"
)

type atomDoc struct {
	Title   string      `xml:"title"`
	Links   []atomLink  `xml:"link"`
	Entries []atomEntry `xml:"entry"`
}

type atomLink struct {
	Href   string `xml:"href,attr"`
	Rel    string `xml:"rel,attr"`
	Type   string `xml:"type,attr"`
	Length string `xml:"length,attr"`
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
	// Media RSS, which YouTube's channel feeds use instead of a summary: the video's description
	// and thumbnail sit in <media:group>.
	Media struct {
		Description string `xml:"description"`
		Thumbnail   struct {
			URL string `xml:"url,attr"`
		} `xml:"thumbnail"`
	} `xml:"group"`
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
		for _, l := range e.Links {
			if l.Rel == "replies" && item.Comments == "" {
				item.Comments = resolve(base, strings.TrimSpace(l.Href))
			}
			if l.Rel == "enclosure" {
				item.Enclosure = enclosureOf(
					resolve(base, strings.TrimSpace(l.Href)),
					l.Type,
					l.Length,
					"",
					"",
				)
				break
			}
		}
		if item.Content == "" {
			mediaBody(&item, e.Media.Thumbnail.URL, e.Media.Description)
		}
		f.Items = append(f.Items, item)
	}
	return f, nil
}
