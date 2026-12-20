package reader

import (
	"encoding/xml"
	"fmt"
	"io"
	"strings"
	"time"
)

type opmlDoc struct {
	XMLName xml.Name `xml:"opml"`
	Version string   `xml:"version,attr"`
	Head    struct {
		Title string `xml:"title"`
	} `xml:"head"`
	Body struct {
		Outlines []opmlOutline `xml:"outline"`
	} `xml:"body"`
}

type opmlOutline struct {
	Type    string `xml:"type,attr,omitempty"`
	Text    string `xml:"text,attr"`
	Title   string `xml:"title,attr,omitempty"`
	XMLURL  string `xml:"xmlUrl,attr,omitempty"`
	HTMLURL string `xml:"htmlUrl,attr,omitempty"`
	// The app's own per-subscription options; other readers ignore them.
	Paused   string        `xml:"omasivPaused,attr,omitempty"`
	Every    string        `xml:"omasivEvery,attr,omitempty"`
	Readable string        `xml:"omasivReadable,attr,omitempty"`
	Children []opmlOutline `xml:"outline"`
}

var opmlType = map[Kind]string{
	KindFeed:     "rss",
	KindBluesky:  "bluesky",
	KindStandard: "standard-site",

	KindBlueskyFollowing:   "bluesky-following",
	KindFediverseFollowing: "fediverse-following",
}

// ReadOPML reads subscriptions. A top-level outline with children is a folder; deeper nesting
// is flattened into the top-level folder. Outlines without an address are ignored.
func ReadOPML(r io.Reader) ([]Source, error) {
	var d opmlDoc
	if err := xml.NewDecoder(r).Decode(&d); err != nil {
		return nil, fmt.Errorf("reader: read OPML: %w", err)
	}
	var out []Source
	var walk func(o opmlOutline, folder string)
	walk = func(o opmlOutline, folder string) {
		name := firstNonEmpty(o.Text, o.Title)
		if strings.TrimSpace(o.XMLURL) != "" {
			kind := KindFeed
			switch o.Type {
			case "bluesky":
				kind = KindBluesky
			case "standard-site":
				kind = KindStandard
			case "bluesky-following":
				kind = KindBlueskyFollowing
			case "fediverse-following":
				kind = KindFediverseFollowing
			}
			s := NewSource(kind, o.XMLURL, name)
			s.SiteURL, s.Folder = strings.TrimSpace(o.HTMLURL), folder
			s.Paused, s.Readable = o.Paused == "true", o.Readable == "true"
			if d, err := time.ParseDuration(o.Every); err == nil && d > 0 {
				s.Every = d
			}
			out = append(out, s)
		}
		for _, c := range o.Children {
			f := folder
			if f == "" {
				f = name
			}
			walk(c, f)
		}
	}
	for _, o := range d.Body.Outlines {
		walk(o, "")
	}
	return out, nil
}

// WriteOPML writes subscriptions, grouped by folder (folders and loose sources in the order the sources first appear).
func WriteOPML(w io.Writer, title string, sources []Source) error {
	var d opmlDoc
	d.Version = "2.0"
	d.Head.Title = title
	folders := map[string]int{}
	for _, s := range sources {
		o := opmlOutline{
			Type:    opmlType[s.Kind],
			Text:    s.Title,
			Title:   s.Title,
			XMLURL:  s.URL,
			HTMLURL: s.SiteURL,
		}
		if s.Paused {
			o.Paused = "true"
		}
		if s.Readable {
			o.Readable = "true"
		}
		if s.Every > 0 {
			o.Every = s.Every.String()
		}
		if o.Text == "" {
			o.Text = s.URL
		}
		if s.Folder == "" {
			d.Body.Outlines = append(d.Body.Outlines, o)
			continue
		}
		i, ok := folders[s.Folder]
		if !ok {
			d.Body.Outlines = append(d.Body.Outlines, opmlOutline{Text: s.Folder})
			i = len(d.Body.Outlines) - 1
			folders[s.Folder] = i
		}
		d.Body.Outlines[i].Children = append(d.Body.Outlines[i].Children, o)
	}
	if _, err := io.WriteString(w, xml.Header); err != nil {
		return err
	}
	enc := xml.NewEncoder(w)
	enc.Indent("", "  ")
	if err := enc.Encode(d); err != nil {
		return fmt.Errorf("reader: write OPML: %w", err)
	}
	_, err := io.WriteString(w, "\n")
	return err
}
