package reader

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"net/url"
	"path"
	"regexp"
	"strconv"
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
	f, err := parseAny(body, base)
	if err != nil {
		return f, err
	}
	for i := range f.Items {
		tidy(&f.Items[i])
	}
	return f, nil
}

func parseAny(body []byte, base string) (Feed, error) {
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
	Duration string     `xml:"duration"`
	Images   []rssImage `xml:"image"`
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
		addMedia(&item, base, it.Media)
		item.Comments = resolve(base, strings.TrimSpace(it.Comments))
		item.Tags = tagList(it.Categories)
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
		Image       string `json:"image"`
		Attachments []struct {
			URL      string  `json:"url"`
			MimeType string  `json:"mime_type"`
			Size     int64   `json:"size_in_bytes"`
			Duration float64 `json:"duration_in_seconds"`
		} `json:"attachments"`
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
		for _, a := range it.Attachments {
			e := enclosureOf(
				resolve(base, a.URL),
				a.MimeType,
				strconv.FormatInt(a.Size, 10),
				"",
				it.Image,
			)
			if e != nil {
				e.Seconds = int(a.Duration)
				item.Enclosure = e
				break
			}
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

// enclosureOf is a post's attached media, or nil when there is none or it is not audio or video.
// The type is the feed's own; when it is missing the file name's extension decides.
func enclosureOf(rawURL, mime, length, duration, image string) *Enclosure {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return nil
	}
	mime = strings.ToLower(strings.TrimSpace(strings.SplitN(mime, ";", 2)[0]))
	if mime == "" || mime == "application/octet-stream" {
		mime = mimeByExtension(rawURL)
	}
	if !strings.HasPrefix(mime, "audio/") && !strings.HasPrefix(mime, "video/") {
		return nil
	}
	n, _ := strconv.ParseInt(strings.TrimSpace(length), 10, 64)
	return &Enclosure{
		URL: rawURL, Type: mime, Bytes: max(n, 0), Seconds: parseDuration(duration),
		Image: strings.TrimSpace(image),
	}
}

func mimeByExtension(rawURL string) string {
	name := rawURL
	if u, err := url.Parse(rawURL); err == nil {
		name = u.Path
	}
	switch strings.ToLower(path.Ext(name)) {
	case ".mp3":
		return "audio/mpeg"
	case ".m4a", ".aac":
		return "audio/mp4"
	case ".ogg", ".oga", ".opus":
		return "audio/ogg"
	case ".wav":
		return "audio/wav"
	case ".mp4", ".m4v":
		return "video/mp4"
	case ".webm":
		return "video/webm"
	}
	return ""
}

// parseDuration reads itunes:duration: seconds ("1830"), "MM:SS" or "HH:MM:SS". 0 = unknown.
func parseDuration(s string) int {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	total := 0
	for _, part := range strings.Split(s, ":") {
		n, err := strconv.ParseFloat(strings.TrimSpace(part), 64)
		if err != nil || n < 0 {
			return 0
		}
		total = total*60 + int(n)
	}
	return total
}

// mediaBody gives a video post (YouTube's feeds have no body) something to read: its thumbnail
// linking to the video, the description, and a link to watch it. Nothing plays by itself.
func mediaBody(it *Item, thumb, desc string) {
	thumb, desc = strings.TrimSpace(thumb), strings.TrimSpace(desc)
	if thumb == "" && desc == "" {
		return
	}
	var b strings.Builder
	if thumb != "" && it.URL != "" {
		b.WriteString(
			"[![" + strings.NewReplacer("[", "", "]", "").
				Replace(it.Title) +
				"](" + thumb + ")](" + it.URL + ")\n\n",
		)
	}
	if desc != "" {
		// Descriptions are plain text with single line breaks; keep each line as its own paragraph.
		b.WriteString(
			strings.Join(
				strings.Split(strings.ReplaceAll(desc, "\r\n", "\n"), "\n"),
				"\n\n",
			) + "\n\n",
		)
	}
	if it.URL != "" {
		b.WriteString("[Watch on " + hostOf(it.URL) + "](" + it.URL + ")")
	}
	it.Content = strings.TrimSpace(b.String())
	if it.Summary == "" || it.Summary == it.Title {
		it.Summary = snippet(desc, 280)
	}
}

func hostOf(u string) string {
	if p, err := url.Parse(u); err == nil && p.Host != "" {
		return strings.TrimPrefix(p.Host, "www.")
	}
	return u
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

var (
	firstImageRE = regexp.MustCompile(`!\[[^\]]*\]\(([^)\s]+)`)
	authorNameRE = regexp.MustCompile(`\(([^)]+)\)\s*$`)
)

// tidy settles what a post shows when the feed is thin. A title that is the whole post or is cut
// short with an ellipsis (microblogs make one by cutting the post short) is dropped, so the post
// reads as the text by its author; "a@b.c (Ann)" is just "Ann"; the first picture is kept as the
// post's thumbnail. A comic's hover text stays in the content, as the picture's caption: it is
// the joke, so it is not used as the list's preview line.
func tidy(it *Item) {
	dropCommentsStub(it)
	stripLinkMeta(it)
	if m := firstImageRE.FindStringSubmatch(it.Content); m != nil {
		it.Image = m[1]
	}
	if repeats(it.Title, it.Summary, it.Content) {
		it.Title = ""
	}
	it.Author = authorName(it.Author)
}

// repeats reports whether title is the post's own text: the whole of it, or cut short with an
// ellipsis. A real title that merely starts like the text is kept.
func repeats(title, summary, content string) bool {
	raw := strings.TrimSpace(title)
	t := strings.TrimSpace(strings.TrimRight(raw, "…."))
	if t == "" {
		return false
	}
	cut := t != raw
	for _, body := range []string{summary, snippet(content, 400)} {
		switch {
		case norm(body) == norm(t):
			return true
		case cut && strings.HasPrefix(norm(body), norm(t)):
			return true
		}
	}
	return false
}

func norm(s string) string { return strings.ToLower(strings.Join(strings.Fields(s), " ")) }

// authorName turns an RSS author ("a@b.c (Ann)", "Ann <a@b.c>", "a@b.c") into a name to show.
func authorName(a string) string {
	a = strings.TrimSpace(a)
	if m := authorNameRE.FindStringSubmatch(a); m != nil {
		return strings.TrimSpace(m[1])
	}
	if i := strings.Index(a, "<"); i > 0 {
		return strings.TrimSpace(a[:i])
	}
	return a
}

// addMedia puts a post's attached pictures into its content (after the text), each with its
// description as the title, which the Reader shows as a caption. A playable file with no
// enclosure of its own becomes the enclosure. A picture the text already contains is not repeated.
func addMedia(it *Item, base string, media []rssMedia) {
	for _, m := range media {
		u := resolve(base, strings.TrimSpace(m.URL))
		if u == "" {
			continue
		}
		kind := strings.ToLower(strings.TrimSpace(m.Medium))
		typ := strings.ToLower(strings.TrimSpace(strings.SplitN(m.Type, ";", 2)[0]))
		switch {
		case kind == "image" || strings.HasPrefix(typ, "image/"):
			if strings.Contains(it.Content, u) {
				continue
			}
			desc := strings.Join(strings.Fields(m.Description), " ")
			alt := snippet(desc, 80)
			if alt == "" {
				alt = "Picture"
			}
			img := "![" + strings.NewReplacer("[", "(", "]", ")").Replace(alt) + "](" + u
			if desc != "" {
				img += ` "` + strings.ReplaceAll(snippet(desc, 600), `"`, "'") + `"`
			}
			img += ")"
			if it.Content == "" {
				it.Content = img
			} else {
				it.Content += "\n\n" + img
			}
		case it.Enclosure == nil && (kind == "audio" || kind == "video" || strings.HasPrefix(typ, "audio/") || strings.HasPrefix(typ, "video/")):
			it.Enclosure = enclosureOf(u, m.Type, "", "", "")
		}
	}
}

// tagList cleans a post's categories: trimmed, no repeats, no empties.
func tagList(in []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, t := range in {
		t = clean(t)
		if t != "" && !seen[strings.ToLower(t)] {
			seen[strings.ToLower(t)] = true
			out = append(out, t)
		}
	}
	return out
}

// dropCommentsStub empties a body that is only a link to the discussion (Lobsters and Tildes send
// "Comments" and nothing else): the Reader shows the link post's own card instead. Hacker News
// posts keep theirs, which the Reader reads for the story's details.
func dropCommentsStub(it *Item) {
	if it.Comments == "" || strings.Contains(it.Comments, "news.ycombinator.com") {
		return
	}
	stub := regexp.MustCompile(`\[[^\]]*\]\(` + regexp.QuoteMeta(it.Comments) + `\)`)
	rest := strings.TrimSpace(stub.ReplaceAllString(it.Content, ""))
	if rest != "" {
		return
	}
	it.Content, it.Summary = "", ""
}

var (
	linkMetaRE = regexp.MustCompile(
		`(?m)^(Link URL|Comments URL|Article URL|Votes|Comments|Points):[^\n]*\n*`,
	)
	votesRE      = regexp.MustCompile(`(?m)^Votes:\s*(\d+)`)
	repliesRE    = regexp.MustCompile(`(?m)^Comments:\s*(\d+)`)
	trailingRule = regexp.MustCompile(`(\n*\s*\* \* \*\s*)+$`)
)

// stripLinkMeta takes the facts a link site puts in a post's body (Tildes: "Link URL: …",
// "Comments URL: …", "Votes: 23", "Comments: 9") out of the text and into the post's own fields,
// so what is left is only what the poster wrote. Hacker News bodies are left as they are.
func stripLinkMeta(it *Item) {
	if it.Comments == "" || strings.Contains(it.Comments, "news.ycombinator.com") ||
		!strings.Contains(it.Content, "Comments URL:") {
		return
	}
	if m := votesRE.FindStringSubmatch(it.Content); m != nil {
		it.Votes, _ = strconv.Atoi(m[1])
	}
	if m := repliesRE.FindStringSubmatch(it.Content); m != nil {
		it.Replies, _ = strconv.Atoi(m[1])
	}
	rest := strings.TrimSpace(
		trailingRule.ReplaceAllString(linkMetaRE.ReplaceAllString(it.Content, ""), ""),
	)
	it.Content = rest
	if rest == "" {
		it.Summary = ""
	} else {
		it.Summary = snippet(rest, 280)
	}
}
