package standardsite

import (
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/Omasiv/app/core/atproto"
)

// PostCollection is the Bluesky post record.
const PostCollection = "app.bsky.feed.post"

// Bluesky's limits for a post's text, and the most images a post carries.
const (
	MaxPostGraphemes = 300
	MaxPostBytes     = 3000
	MaxPostImages    = 4
	// MaxThumbBytes bounds a link card's thumbnail (Bluesky refuses larger ones).
	MaxThumbBytes = 1_000_000
)

// Card is the external link card a post may carry: the entry's address, its title and description,
// and a thumbnail blob.
type Card struct {
	URI         string
	Title       string
	Description string
	Thumb       *atproto.Blob
}

// Image is one image a post carries, with its uploaded blob and alt text.
type Image struct {
	Alt  string
	Blob atproto.Blob
}

// Graphemes counts user-perceived characters the way Bluesky's limit does, closely enough for a
// counter: combining marks, variation selectors, skin tones and ZWJ sequences join the character before
// them, and a pair of regional indicators is one flag. It is an approximation of Unicode segmentation
// (UAX #29), not an implementation of it; the limit is checked again by Bluesky.
func Graphemes(s string) int {
	n := 0
	joinNext, flagOpen := false, false
	for _, r := range s {
		switch {
		case joinNext:
			joinNext = false
			continue
		case r == '‍':
			joinNext = true
			continue
		case unicode.Is(unicode.Mn, r), unicode.Is(unicode.Me, r),
			r >= 0xfe00 && r <= 0xfe0f,
			r >= 0x1f3fb && r <= 0x1f3ff,
			r >= 0xe0020 && r <= 0xe007f:
			continue
		case r >= 0x1f1e6 && r <= 0x1f1ff:
			if flagOpen {
				flagOpen = false
				continue
			}
			flagOpen = true
			n++
			continue
		}
		flagOpen = false
		n++
	}
	return n
}

var postURL = regexp.MustCompile(`https?://[^\s<>"'()]+[^\s<>"'().,;:!?]`)

// LinkFacets marks every URL in text as a link. Facet indexes are byte offsets, as Bluesky requires.
func LinkFacets(text string) []map[string]any {
	var out []map[string]any
	for _, m := range postURL.FindAllStringIndex(text, -1) {
		out = append(out, map[string]any{
			"index": map[string]any{"byteStart": m[0], "byteEnd": m[1]},
			"features": []map[string]any{
				{"$type": "app.bsky.richtext.facet#link", "uri": text[m[0]:m[1]]},
			},
		})
	}
	return out
}

// FitGraphemes shortens s to at most n graphemes, ending with "…" when it cuts.
func FitGraphemes(s string, n int) string {
	if Graphemes(s) <= n {
		return s
	}
	r := []rune(s)
	for len(r) > 0 && Graphemes(string(r)+"…") > n {
		r = r[:len(r)-1]
	}
	return strings.TrimSpace(string(r)) + "…"
}

// PostRecord is the app.bsky.feed.post record. Images take the place of a card: a post has one embed.
// The text is checked against Bluesky's limits, and it can be empty
// only when there are images.
func PostRecord(text string, at time.Time, card *Card, images []Image) (map[string]any, error) {
	text = strings.TrimSpace(text)
	switch {
	case text == "" && len(images) == 0:
		return nil, invalid("write something to post")
	case !utf8.ValidString(text):
		return nil, invalid("the post is not valid text")
	case Graphemes(text) > MaxPostGraphemes || len(text) > MaxPostBytes:
		return nil, invalid("the post is too long: up to 300 characters")
	case len(images) > MaxPostImages:
		return nil, invalid("a post carries up to 4 images")
	}
	r := map[string]any{
		"$type":     PostCollection,
		"text":      text,
		"createdAt": at.UTC().Format("2006-01-02T15:04:05.000Z"),
	}
	switch {
	case len(images) > 0:
		imgs := make([]map[string]any, 0, len(images))
		for _, im := range images {
			imgs = append(imgs, map[string]any{"alt": im.Alt, "image": im.Blob})
		}
		r["embed"] = map[string]any{"$type": "app.bsky.embed.images", "images": imgs}
	case card != nil:
		ext := map[string]any{"uri": card.URI, "title": card.Title, "description": card.Description}
		if card.Thumb != nil {
			ext["thumb"] = *card.Thumb
		}
		r["embed"] = map[string]any{"$type": "app.bsky.embed.external", "external": ext}
	}
	if facets := LinkFacets(text); len(facets) > 0 {
		r["facets"] = facets
	}
	return r, nil
}

// ThumbMIME says whether data is an image small enough to be a link card's thumbnail, and its type.
func ThumbMIME(data []byte) (string, error) {
	if len(data) > MaxThumbBytes {
		return "", errors.New("the thumbnail is larger than 1 MB")
	}
	mime := http.DetectContentType(data)
	if !strings.HasPrefix(mime, "image/") {
		return "", errors.New("the thumbnail is not an image")
	}
	return mime, nil
}
