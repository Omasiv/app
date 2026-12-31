package reader

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"sort"
	"strings"
)

// DefaultAppView answers for public Bluesky accounts without a sign-in.
const DefaultAppView = "https://public.api.bsky.app"

// atPage is how many posts or documents are asked of an atproto server.
const atPage = 50

// ErrSignedInOnly is an account that asks apps to show it only to people who are signed in to Bluesky.
var ErrSignedInOnly = errors.New("this account asks that only people who are signed in to Bluesky see its posts")

type bskyAuthor struct {
	DID         string `json:"did"`
	Handle      string `json:"handle"`
	DisplayName string `json:"displayName"`
	Avatar      string `json:"avatar"`
	Labels      []struct {
		Val string `json:"val"`
	} `json:"labels"`
}

func (a bskyAuthor) name() string { return firstNonEmpty(a.DisplayName, a.Handle, a.DID) }

// page is the account's page. A handle that no longer works is "handle.invalid", and the DID always works.
func (a bskyAuthor) page() string {
	actor := a.Handle
	if actor == "" || actor == "handle.invalid" {
		actor = a.DID
	}
	return "https://bsky.app/profile/" + actor
}

func (a bskyAuthor) isSignedInOnly() bool {
	for _, l := range a.Labels {
		if l.Val == "!no-unauthenticated" {
			return true
		}
	}
	return false
}

type bskyPost struct {
	URI    string     `json:"uri"`
	Author bskyAuthor `json:"author"`
	Record struct {
		Text      string      `json:"text"`
		CreatedAt string      `json:"createdAt"`
		Facets    []bskyFacet `json:"facets"`
	} `json:"record"`
	Labels []struct {
		Val string `json:"val"`
	} `json:"labels"`
	Embed     json.RawMessage `json:"embed"`
	IndexedAt string          `json:"indexedAt"`
	Replies   int             `json:"replyCount"`
	Likes     int             `json:"likeCount"`
	Reposts   int             `json:"repostCount"`
	Viewer    struct {
		Like          string `json:"like"`
		ReplyDisabled bool   `json:"replyDisabled"`
	} `json:"viewer"`
}

func (f *Fetcher) appView(method string, q url.Values) string {
	return strings.TrimRight(firstNonEmpty(f.AppView, DefaultAppView), "/") + "/xrpc/" + method + "?" + q.Encode()
}

// findBluesky is the account at address, followed by its DID, so that a new handle changes nothing.
func (f *Fetcher) findBluesky(ctx context.Context, address string) (Candidate, error) {
	actor, _ := atAddress(address)
	if actor == "" {
		return Candidate{}, ErrNoFeed
	}
	var profile bskyAuthor
	if err := f.getJSON(ctx, f.appView("app.bsky.actor.getProfile", url.Values{"actor": {actor}}), &profile); err != nil {
		return Candidate{}, notThere(err)
	}
	if profile.DID == "" {
		return Candidate{}, ErrNoFeed
	}
	if profile.isSignedInOnly() {
		return Candidate{}, ErrSignedInOnly
	}
	return Candidate{Kind: KindBluesky, URL: "at://" + profile.DID, Title: profile.name()}, nil
}

// notThere turns an atproto server's answer about something it does not have into ErrNoFeed.
func notThere(err error) error {
	var status *StatusError
	if errors.As(err, &status) && (status.Code == http.StatusBadRequest || status.Code == http.StatusNotFound) {
		return ErrNoFeed
	}
	return err
}

// bluesky is an account's newest posts, without its replies and reposts. A post has no title.
func (f *Fetcher) bluesky(ctx context.Context, s Source) (Result, error) {
	actor, _ := atAddress(s.URL)
	var out struct {
		Feed []struct {
			Post   bskyPost        `json:"post"`
			Reason json.RawMessage `json:"reason"`
		} `json:"feed"`
	}
	q := url.Values{"actor": {actor}, "limit": {fmt.Sprint(atPage)}, "filter": {"posts_no_replies"}}
	if err := f.getJSON(ctx, f.appView("app.bsky.feed.getAuthorFeed", q), &out); err != nil {
		return Result{}, err
	}
	res := Result{SiteURL: bskyAuthor{Handle: actor}.page()}
	for _, e := range out.Feed {
		if len(e.Reason) > 0 && string(e.Reason) != "null" {
			continue // a repost
		}
		author := e.Post.Author
		if author.isSignedInOnly() {
			return Result{}, ErrSignedInOnly
		}
		res.Title, res.SiteURL, res.Icon = author.name(), author.page(), webAddress(author.Avatar)
		res.Items = append(res.Items, bskyItem(e.Post, false))
	}
	return res, nil
}

// isSensitive says whether the post's pictures are labelled as ones to ask about first.
func (p bskyPost) isSensitive() bool {
	for _, l := range p.Labels {
		switch l.Val {
		case "porn", "sexual", "nudity", "graphic-media", "gore", "nsfl":
			return true
		}
	}
	return false
}

// bskyItem is a post. isSignedIn says that it was read with the user's account, so it can quote those who ask for that.
func bskyItem(p bskyPost, isSignedIn bool) Item {
	address := p.Author.page() + "/post/" + p.URI[strings.LastIndex(p.URI, "/")+1:]
	parts := []string{escapeLines(richText(strings.TrimSpace(p.Record.Text), p.Record.Facets))}
	embed := bskyEmbed(p.Embed, address, isSignedIn)
	if p.isSensitive() {
		embed.image, embed.shape = "", 0
	}
	parts = append(parts, embed.parts...)
	return Item{
		ID: p.URI, Ref: p.URI, URL: address, Author: p.Author.name(),
		Published: parseTime(firstNonEmpty(p.Record.CreatedAt, p.IndexedAt)),
		Summary:   shorten(firstNonEmpty(p.Record.Text, embed.about), 280),
		Content:   paragraphs(parts),
		Image:     embed.image, ImageShape: embed.shape,
	}
}

// paragraphs joins the parts that are not empty.
func paragraphs(parts []string) string {
	parts = slices.DeleteFunc(parts, func(p string) bool { return strings.TrimSpace(p) == "" })
	return strings.Join(parts, "\n\n")
}

type bskyFacet struct {
	Index struct {
		Start int `json:"byteStart"`
		End   int `json:"byteEnd"`
	} `json:"index"`
	Features []struct {
		Type string `json:"$type"`
		URI  string `json:"uri"`
		DID  string `json:"did"`
		Tag  string `json:"tag"`
	} `json:"features"`
}

func (f bskyFacet) link() string {
	for _, x := range f.Features {
		switch x.Type {
		case "app.bsky.richtext.facet#link":
			return webAddress(x.URI)
		case "app.bsky.richtext.facet#mention":
			return webAddress("https://bsky.app/profile/" + x.DID)
		case "app.bsky.richtext.facet#tag":
			return webAddress("https://bsky.app/hashtag/" + url.PathEscape(x.Tag))
		}
	}
	return ""
}

// richText is a post's text with its links, mentions and hashtags as Markdown links. Facets count in bytes, and one that does
// not fit the text, or is inside another, is left out.
func richText(text string, facets []bskyFacet) string {
	facets = slices.Clone(facets)
	sort.SliceStable(facets, func(i, j int) bool { return facets[i].Index.Start < facets[j].Index.Start })
	var out strings.Builder
	at := 0
	for _, f := range facets {
		start, end, link := f.Index.Start, f.Index.End, f.link()
		if start < at || end > len(text) || start >= end || link == "" {
			continue
		}
		out.WriteString(escapeMD(text[at:start]))
		out.WriteString("[" + escapeMD(strings.ReplaceAll(text[start:end], "\n", " ")) + "](" + link + ")")
		at = end
	}
	out.WriteString(escapeMD(text[at:]))
	return strings.ToValidUTF8(out.String(), "")
}

// bskyMedia is what a post has besides its text.
type bskyMedia struct {
	parts []string // Markdown
	image string   // the small picture for a list
	shape float64  // its width by its height, 0 when it is not known
	about string   // says what it is, for a post with no text
}

// proportions are a picture's sides, in any unit.
type proportions struct {
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

func (p proportions) shape() float64 {
	if p.Width <= 0 || p.Height <= 0 {
		return 0
	}
	return p.Width / p.Height
}

// isGIF says whether an address is a GIF's own, as a link from a GIF library is.
func isGIF(address string) bool {
	u, err := url.Parse(address)
	return err == nil && strings.HasSuffix(strings.ToLower(u.Path), ".gif")
}

func bskyEmbed(raw json.RawMessage, address string, isSignedIn bool) bskyMedia {
	var e struct {
		Type   string `json:"$type"`
		Images []struct {
			Thumb    string      `json:"thumb"`
			Fullsize string      `json:"fullsize"`
			Alt      string      `json:"alt"`
			Shape    proportions `json:"aspectRatio"`
		} `json:"images"`
		External struct {
			URI         string `json:"uri"`
			Title       string `json:"title"`
			Description string `json:"description"`
			Thumb       string `json:"thumb"`
		} `json:"external"`
		Thumbnail string          `json:"thumbnail"`
		Shape     proportions     `json:"aspectRatio"`
		Alt       string          `json:"alt"`
		Record    json.RawMessage `json:"record"`
		Media     json.RawMessage `json:"media"`
	}
	if len(raw) == 0 || json.Unmarshal(raw, &e) != nil {
		return bskyMedia{}
	}
	var out bskyMedia
	switch e.Type {
	case "app.bsky.embed.images#view":
		for _, im := range e.Images {
			out.parts = append(out.parts, picture(im.Alt, firstNonEmpty(im.Fullsize, im.Thumb)))
			if out.image == "" {
				out.image, out.shape = webAddress(im.Thumb), im.Shape.shape()
			}
			out.about = firstNonEmpty(out.about, im.Alt)
		}
		out.about = firstNonEmpty(out.about, "Picture")
	case "app.bsky.embed.external#view":
		x := e.External
		link := webAddress(x.URI)
		if link == "" {
			break
		}
		if isGIF(link) {
			// A GIF is a picture and not a page: its first frame, which opens the moving one.
			alt := strings.TrimSpace(x.Description)
			if len(alt) > 4 && strings.EqualFold(alt[:4], "alt:") {
				alt = strings.TrimSpace(alt[4:])
			}
			alt = firstNonEmpty(alt, "GIF")
			still := picture(alt, firstNonEmpty(webAddress(x.Thumb), link))
			out.parts, out.image, out.about = append(out.parts, "["+still+"]("+link+")"), webAddress(x.Thumb), alt
			break
		}
		if thumb := picture("", x.Thumb); thumb != "" {
			out.parts = append(out.parts, "["+thumb+"]("+link+")")
		}
		title := firstNonEmpty(shorten(x.Title, 200), x.URI)
		out.parts = append(out.parts, "**["+escapeMD(title)+"]("+link+")**", escapeLines(escapeMD(strings.TrimSpace(x.Description))))
		out.image, out.about = webAddress(x.Thumb), title
	case "app.bsky.embed.video#view":
		if thumb := picture(firstNonEmpty(e.Alt, "Video"), e.Thumbnail); thumb != "" {
			out.parts = append(out.parts, "["+thumb+"]("+address+")")
		}
		out.parts = append(out.parts, "[Watch the video on Bluesky]("+address+")")
		out.image, out.shape, out.about = webAddress(e.Thumbnail), e.Shape.shape(), firstNonEmpty(e.Alt, "Video")
	case "app.bsky.embed.record#view":
		out = bskyQuote(e.Record, isSignedIn)
	case "app.bsky.embed.recordWithMedia#view":
		out = bskyEmbed(e.Media, address, isSignedIn)
		var inner struct {
			Record json.RawMessage `json:"record"`
		}
		if json.Unmarshal(e.Record, &inner) == nil {
			quote := bskyQuote(inner.Record, isSignedIn)
			out.parts = append(out.parts, quote.parts...)
			out.about = firstNonEmpty(out.about, quote.about)
		}
	}
	return out
}

// bskyQuote is a quoted post as a blockquote that names its author. One that was deleted or blocked has nothing to show.
func bskyQuote(raw json.RawMessage, isSignedIn bool) bskyMedia {
	var q struct {
		Type   string     `json:"$type"`
		URI    string     `json:"uri"`
		Author bskyAuthor `json:"author"`
		Value  struct {
			Text string `json:"text"`
		} `json:"value"`
	}
	if len(raw) == 0 || json.Unmarshal(raw, &q) != nil || q.Type != "app.bsky.embed.record#viewRecord" ||
		!isSignedIn && q.Author.isSignedInOnly() {
		return bskyMedia{}
	}
	address := q.Author.page() + "/post/" + q.URI[strings.LastIndex(q.URI, "/")+1:]
	text := "**[" + escapeMD(q.Author.name()) + "](" + webAddress(address) + ")**"
	if words := strings.TrimSpace(q.Value.Text); words != "" {
		text += "\n\n" + escapeLines(escapeMD(words))
	}
	return bskyMedia{
		parts: []string{"> " + strings.ReplaceAll(text, "\n", "\n> ")},
		about: "Quotes " + q.Author.name(),
	}
}
