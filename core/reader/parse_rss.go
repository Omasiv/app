package reader

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strings"

	"golang.org/x/net/html/charset"
)

type rssDoc struct {
	Channel struct {
		Title string    `xml:"title"`
		Link  string    `xml:"link"`
		Items []rssItem `xml:"item"`
		// The show's cover art, for episodes with none of their own: <image><url> and
		// <itunes:image href> both land here (they share a local name).
		Images []rssImage `xml:"image"`
	} `xml:"channel"`
	Items []rssItem `xml:"item"` // RSS 1.0 puts items beside the channel
}

// rssImage is a <image><url>…</url></image> or an <itunes:image href="…"/>.
type rssImage struct {
	URL  string `xml:"url"`
	Href string `xml:"href,attr"`
}

// firstImage prefers <itunes:image href> (podcast art is square and large) over <image><url>.
func firstImage(images []rssImage) string {
	for _, im := range images {
		if v := strings.TrimSpace(im.Href); v != "" {
			return v
		}
	}
	for _, im := range images {
		if v := strings.TrimSpace(im.URL); v != "" {
			return v
		}
	}
	return ""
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
	// A podcast episode's file, running time and cover art.
	Enclosure struct {
		URL    string `xml:"url,attr"`
		Type   string `xml:"type,attr"`
		Length string `xml:"length,attr"`
	} `xml:"enclosure"`
	Duration string `xml:"duration"`
	// <podcast:chapters url="…" type="application/json+chapters"/> (Podcasting 2.0).
	Chapters struct {
		URL string `xml:"url,attr"`
	} `xml:"chapters"`
	Images []rssImage `xml:"image"`
	// A link post's discussion page and tags.
	Comments   string   `xml:"comments"`
	Categories []string `xml:"category"`
	// Media RSS attachments (Mastodon and Pixelfed pictures, video files).
	Media []rssMedia `xml:"content"`
}

// rssMedia is a <media:content>: a picture or file attached to a post, with its description.
type rssMedia struct {
	URL         string `xml:"url,attr"`
	Type        string `xml:"type,attr"`
	Medium      string `xml:"medium,attr"`
	Description string `xml:"description"`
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
		item.Enclosure = enclosureOf(
			resolve(
				base,
				strings.TrimSpace(it.Enclosure.URL),
			),
			it.Enclosure.Type,
			it.Enclosure.Length,
			it.Duration,
			firstNonEmpty(firstImage(it.Images), firstImage(d.Channel.Images)),
		)
		if item.Enclosure != nil {
			item.Enclosure.Chapters = resolve(base, strings.TrimSpace(it.Chapters.URL))
		}
		addMedia(&item, base, it.Media)
		item.Comments = resolve(base, strings.TrimSpace(it.Comments))
		item.Tags = tagList(it.Categories)
		item.ID = firstNonEmpty(strings.TrimSpace(it.GUID), "")
		f.Items = append(f.Items, item)
	}
	return f, nil
}
