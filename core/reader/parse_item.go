package reader

import (
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"

	htmltomarkdown "github.com/JohannesKaufmann/html-to-markdown/v2"
	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
)

// fillBody sets Content (Markdown) and Summary (plain text) from a feed's body.
func fillBody(it *Item, body string, isHTML bool, base, summary string) {
	body = strings.TrimSpace(body)
	if body != "" {
		if isHTML {
			opts := []converter.ConvertOptionFunc{}
			if u, err := url.Parse(base); err == nil && u.Host != "" {
				opts = append(opts, converter.WithDomain(u.Scheme+"://"+u.Host))
			}
			if md, err := htmltomarkdown.ConvertString(youtubeEmbeds(body), opts...); err == nil {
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
