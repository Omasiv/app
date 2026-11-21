package reader

import (
	"encoding/json"
	"sort"
	"strings"
)

// Rich text and media for Bluesky posts: facets become Markdown links, and the AppView's embed view
// (images, link cards, video, quoted posts) is appended as Markdown, so the reading pane shows them.

type bskyFacet struct {
	Index struct {
		ByteStart int `json:"byteStart"`
		ByteEnd   int `json:"byteEnd"`
	} `json:"index"`
	Features []struct {
		Type string `json:"$type"`
		URI  string `json:"uri"`
		DID  string `json:"did"`
		Tag  string `json:"tag"`
	} `json:"features"`
}

var mdEscaper = strings.NewReplacer(
	`\`,
	`\\`,
	"*",
	`\*`,
	"_",
	`\_`,
	"`",
	"\\`",
	"[",
	`\[`,
	"]",
	`\]`,
	"<",
	`\<`,
	">",
	`\>`,
	"#",
	`\#`,
)

// escapeMD makes plain text safe inside Markdown, keeping line breaks.
func escapeMD(s string) string {
	s = mdEscaper.Replace(s)
	return strings.ReplaceAll(s, "\n", "  \n")
}

// richText is the post's text as Markdown: link, mention and hashtag facets become links.
func richText(text string, facets []bskyFacet) string {
	b := []byte(text)
	type span struct {
		start, end int
		href       string
	}
	var spans []span
	for _, f := range facets {
		if f.Index.ByteStart < 0 || f.Index.ByteEnd > len(b) ||
			f.Index.ByteStart >= f.Index.ByteEnd {
			continue
		}
		href := ""
		for _, ft := range f.Features {
			switch ft.Type {
			case "app.bsky.richtext.facet#link":
				href = ft.URI
			case "app.bsky.richtext.facet#mention":
				href = "https://bsky.app/profile/" + ft.DID
			case "app.bsky.richtext.facet#tag":
				href = "https://bsky.app/hashtag/" + ft.Tag
			}
			if href != "" {
				break
			}
		}
		if href != "" {
			spans = append(spans, span{f.Index.ByteStart, f.Index.ByteEnd, href})
		}
	}
	sort.Slice(spans, func(i, j int) bool { return spans[i].start < spans[j].start })
	var out strings.Builder
	pos := 0
	for _, sp := range spans {
		if sp.start < pos { // overlapping facets: keep the first
			continue
		}
		out.WriteString(escapeMD(string(b[pos:sp.start])))
		out.WriteString(
			"[" + escapeMD(
				string(b[sp.start:sp.end]),
			) + "](" + strings.ReplaceAll(
				sp.href,
				")",
				"%29",
			) + ")",
		)
		pos = sp.end
	}
	out.WriteString(escapeMD(string(b[pos:])))
	return out.String()
}

type bskyEmbedView struct {
	Type   string `json:"$type"`
	Images []struct {
		Thumb    string `json:"thumb"`
		Fullsize string `json:"fullsize"`
		Alt      string `json:"alt"`
	} `json:"images"`
	External struct {
		URI         string `json:"uri"`
		Title       string `json:"title"`
		Description string `json:"description"`
		Thumb       string `json:"thumb"`
	} `json:"external"`
	Thumbnail string          `json:"thumbnail"` // video
	Alt       string          `json:"alt"`
	Record    json.RawMessage `json:"record"`
	Media     json.RawMessage `json:"media"`
}

type bskyQuoted struct {
	Type   string `json:"$type"`
	URI    string `json:"uri"`
	Author struct {
		Handle      string `json:"handle"`
		DisplayName string `json:"displayName"`
	} `json:"author"`
	Value struct {
		Text string `json:"text"`
	} `json:"value"`
	// A quoted post's own embed record sits one level down (record#viewRecord wraps it as "record").
	Record json.RawMessage `json:"record"`
}

// bskyEmbedMarkdown renders an embed view, led by a blank line; "" when there is none.
func bskyEmbedMarkdown(raw json.RawMessage, postURL string) string {
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	var e bskyEmbedView
	if json.Unmarshal(raw, &e) != nil {
		return ""
	}
	var out strings.Builder
	switch e.Type {
	case "app.bsky.embed.images#view":
		for _, im := range e.Images {
			src := firstNonEmpty(im.Fullsize, im.Thumb)
			if src != "" {
				out.WriteString(
					"\n\n![" + escapeMD(strings.ReplaceAll(im.Alt, "\n", " ")) + "](" + src + ")",
				)
			}
		}
	case "app.bsky.embed.external#view":
		x := e.External
		if x.URI != "" {
			out.WriteString("\n\n")
			if x.Thumb != "" {
				out.WriteString("[![](" + x.Thumb + ")](" + x.URI + ")\n\n")
			}
			out.WriteString("**[" + escapeMD(firstNonEmpty(x.Title, x.URI)) + "](" + x.URI + ")**")
			if x.Description != "" {
				out.WriteString("  \n" + escapeMD(x.Description))
			}
		}
	case "app.bsky.embed.video#view":
		if e.Thumbnail != "" {
			out.WriteString(
				"\n\n[![" + escapeMD(
					firstNonEmpty(e.Alt, "Video"),
				) + "](" + e.Thumbnail + ")](" + postURL + ")\n\n[Watch the video on Bluesky](" + postURL + ")",
			)
		}
	case "app.bsky.embed.record#view":
		out.WriteString(quotedMarkdown(e.Record))
	case "app.bsky.embed.recordWithMedia#view":
		out.WriteString(bskyEmbedMarkdown(e.Media, postURL))
		var rec struct {
			Record json.RawMessage `json:"record"`
		}
		if json.Unmarshal(e.Record, &rec) == nil {
			out.WriteString(quotedMarkdown(rec.Record))
		}
	}
	return out.String()
}

// quotedMarkdown is a quoted post as a blockquote with a link to it.
func quotedMarkdown(raw json.RawMessage) string {
	var q bskyQuoted
	if len(raw) == 0 || json.Unmarshal(raw, &q) != nil ||
		q.Type != "app.bsky.embed.record#viewRecord" {
		return ""
	}
	_, _, rkey := splitURI(q.URI)
	name := firstNonEmpty(q.Author.DisplayName, q.Author.Handle)
	href := "https://bsky.app/profile/" + q.Author.Handle + "/post/" + rkey
	var lines []string
	lines = append(lines, "**["+escapeMD(name)+"]("+href+")** @"+escapeMD(q.Author.Handle))
	for _, l := range strings.Split(strings.TrimSpace(q.Value.Text), "\n") {
		lines = append(lines, escapeMD(l))
	}
	return "\n\n> " + strings.Join(lines, "  \n> ")
}
