package api

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"path"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/webxsid/pressroom/core/frontmatter"
	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/schema"
)

// Posting an entry to Bluesky (ADR 0016): only ever on the user's explicit
// action, from a published entry with a document record. The post links the
// entry with a card; its reference is committed under the entry's key and
// added to the document record as bskyPostRef.

const (
	collPost = "app.bsky.feed.post"
	// Bluesky's limits for a post's text.
	maxPostGraphemes = 300
	maxPostBytes     = 3000
	maxThumbBytes    = 1_000_000
)

// ErrAlreadyPosted: the entry already has a Bluesky post.
var ErrAlreadyPosted = errors.New("this entry is already posted to Bluesky")

// BlueskyPreview is the suggested post for an entry.
type BlueskyPreview struct {
	// Text is the suggested post: the entry's own text when it fits in a
	// post, else its title and description. It never contains the link;
	// the link goes in the card, if the user attaches one.
	Text        string `json:"text"`
	Whole       bool   `json:"whole"` // Text is the entry's whole body
	Link        string `json:"link"`  // the entry's address on the site
	Title       string `json:"title"`
	Description string `json:"description"`
	Image       string `json:"image,omitempty"` // repo path of the card thumbnail
	Limit       int    `json:"limit"`           // graphemes
}

// BlueskyPost is a post made for an entry.
type BlueskyPost struct {
	URI string `json:"uri"`
	CID string `json:"cid"`
	URL string `json:"url"` // on bsky.app
}

// Graphemes counts user-perceived characters the way Bluesky's limit does,
// closely enough for a counter: combining marks, variation selectors, skin
// tones and ZWJ sequences join the character before them, and a pair of
// regional indicators is one flag.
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
		case unicode.Is(unicode.Mn, r), unicode.Is(unicode.Me, r), r >= 0xfe00 && r <= 0xfe0f, r >= 0x1f3fb && r <= 0x1f3ff, r >= 0xe0020 && r <= 0xe007f:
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

// linkFacets marks every URL in text as a link (byte offsets, as the
// facet index requires).
func linkFacets(text string) []map[string]any {
	var out []map[string]any
	for _, m := range postURL.FindAllStringIndex(text, -1) {
		out = append(out, map[string]any{
			"index":    map[string]any{"byteStart": m[0], "byteEnd": m[1]},
			"features": []map[string]any{{"$type": "app.bsky.richtext.facet#link", "uri": text[m[0]:m[1]]}},
		})
	}
	return out
}

// postEntry is a published entry ready to post.
type postEntry struct {
	settings *schema.Atproto
	coll     schema.AtprotoCollection
	path     string
	data     []byte
	link     entryLink
	fields   map[string]any
	preview  BlueskyPreview
}

func (s *Service) loadPostEntry(site fs.FS, repo *gitsync.Repo, ref EntryRef) (*postEntry, error) {
	sc, _, p, err := entryContext(site, ref)
	if err != nil {
		return nil, err
	}
	a := sc.Atproto
	if a == nil {
		return nil, ErrAtprotoOff
	}
	c, ok := a.Collections[ref.Collection]
	if !ok {
		return nil, errors.New("this collection does not publish to atproto")
	}
	drafts, err := draftViews(repo)
	if err != nil {
		return nil, err
	}
	if _, ok := draftFor(drafts, p); ok {
		return nil, &ConflictError{Kind: ConflictHasDraft, Path: p, Msg: p + " has a draft; publish or discard it first"}
	}
	data, err := fs.ReadFile(site, p)
	if err != nil {
		return nil, fmt.Errorf("entry %s: %w", p, ErrNotFound)
	}
	doc, err := frontmatter.Parse(data)
	if err != nil {
		return nil, err
	}
	f := doc.Fields()
	e := &postEntry{settings: a, coll: c, path: p, data: data, link: readLink(f, a.Key), fields: f}
	rec, err := documentRecord(a, c, p, data, s.now())
	if err != nil {
		return nil, err
	}
	title, _ := rec["title"].(string)
	desc, _ := rec["description"].(string)
	recPath, _ := rec["path"].(string)
	e.preview = BlueskyPreview{
		Link: a.URL + recPath, Title: title, Description: desc, Image: thumbPath(site, f), Limit: maxPostGraphemes,
	}
	if body := strings.TrimSpace(markdownText(fmBody(data))); body != "" && Graphemes(body) <= maxPostGraphemes && len(body) <= maxPostBytes {
		e.preview.Text, e.preview.Whole = body, true
		return e, nil
	}
	text := title
	if desc != "" {
		text += "\n\n" + desc
	}
	e.preview.Text = fitGraphemes(text, maxPostGraphemes)
	return e, nil
}

// thumbPath finds the entry's card image in the repo: an image field that
// names a repo file, directly or under the static folder.
func thumbPath(site fs.FS, f map[string]any) string {
	for _, k := range []string{"image", "cover", "thumbnail", "heroImage", "featured_image", "og_image"} {
		v, _ := f[k].(string)
		v = strings.TrimSpace(v)
		if v == "" || strings.Contains(v, "://") {
			continue
		}
		v = strings.TrimPrefix(path.Clean("/"+v), "/")
		for _, p := range []string{v, "static/" + v, "public/" + v} {
			if st, err := fs.Stat(site, p); err == nil && !st.IsDir() && st.Size() <= maxThumbBytes {
				return p
			}
		}
	}
	return ""
}

// PreviewBlueskyPost suggests a post for a published entry.
func (s *Service) PreviewBlueskyPost(siteID string, ref EntryRef) (BlueskyPreview, error) {
	var out BlueskyPreview
	err := s.withSiteRepo(siteID, "preview Bluesky post", func(repo *gitsync.Repo, _ string, site fs.FS) error {
		e, err := s.loadPostEntry(site, repo, ref)
		if err != nil {
			return err
		}
		out = e.preview
		return nil
	})
	return out, err
}

// PostToBluesky posts for a published entry, with a card linking the
// entry if asked. The entry must already have its document record. The post's
// reference is committed to the entry and added to the record.
// BlueskyPostInput is what the user posts.
type BlueskyPostInput struct {
	Text string `json:"text"`
	// LinkCard attaches a card linking the entry on the site.
	LinkCard bool `json:"linkCard"`
}

func (s *Service) PostToBluesky(ctx context.Context, siteID string, ref EntryRef, in BlueskyPostInput) (BlueskyPost, error) {
	text := in.Text
	author, ok := s.siteAuthor(siteID)
	if !ok {
		return BlueskyPost{}, ErrNotFound
	}
	text = strings.TrimSpace(text)
	switch {
	case text == "":
		return BlueskyPost{}, errors.New("write something to post")
	case !utf8.ValidString(text):
		return BlueskyPost{}, errors.New("the post is not valid text")
	case Graphemes(text) > maxPostGraphemes || len(text) > maxPostBytes:
		return BlueskyPost{}, fmt.Errorf("the post is too long: up to %d characters", maxPostGraphemes)
	}
	var out BlueskyPost
	err := s.withSiteRepo(siteID, "post to Bluesky", func(repo *gitsync.Repo, mainRev string, site fs.FS) error {
		e, err := s.loadPostEntry(site, repo, ref)
		if err != nil {
			return err
		}
		if u, _ := e.link.Bluesky["uri"].(string); u != "" {
			return ErrAlreadyPosted
		}
		plan, err := planDocument(schema.Schema{Atproto: e.settings}, ref.Collection, e.path, e.data, nil, s.now(), &s.tids)
		if err != nil {
			return err
		}
		if !plan.willPut() || plan.changed {
			return errors.New("publish the entry to atproto first")
		}
		sess, xc, err := s.atprotoSession(ctx, e.settings.DID)
		if err != nil {
			return err
		}
		post := map[string]any{
			"$type": collPost, "text": text, "createdAt": s.now().UTC().Format("2006-01-02T15:04:05.000Z"),
		}
		if in.LinkCard {
			external := map[string]any{"uri": e.preview.Link, "title": e.preview.Title, "description": e.preview.Description}
			if e.preview.Image != "" {
				if b, err := fs.ReadFile(site, e.preview.Image); err == nil {
					if mime := http.DetectContentType(b); strings.HasPrefix(mime, "image/") {
						if blob, err := xc.UploadBlob(ctx, sess, b, mime); err == nil {
							external["thumb"] = blob
						}
					}
				}
			}
			post["embed"] = map[string]any{"$type": "app.bsky.embed.external", "external": external}
		}
		if facets := linkFacets(text); len(facets) > 0 {
			post["facets"] = facets
		}
		// The post's key is the document's: a retry after a failed commit
		// replaces the post instead of posting twice.
		rkey := plan.rkey
		res, err := xc.PutRecord(ctx, sess, collPost, rkey, post)
		if err != nil {
			return fmt.Errorf("post to Bluesky: %w", err)
		}
		out = BlueskyPost{URI: res.URI, CID: res.CID, URL: "https://bsky.app/profile/" + e.settings.DID + "/post/" + rkey}

		// Record the post on the entry, then on its document record. The post
		// stands even if these fail: say so rather than post twice.
		doc, err := frontmatter.Parse(e.data)
		if err != nil {
			return err
		}
		e.link.raw["bluesky"] = map[string]any{"uri": res.URI, "cid": res.CID}
		if err := doc.Set(e.settings.Key, e.link.raw); err != nil {
			return fmt.Errorf("posted (%s), but the entry could not be updated: %w", out.URL, err)
		}
		data := doc.Bytes()
		if _, err := repo.CommitToMain(ctx, gitsync.Change{Base: mainRev, Files: map[string][]byte{e.path: data}, Message: "Post " + e.path + " to Bluesky", Author: author}); err != nil {
			return fmt.Errorf("posted (%s), but the entry could not be updated: %w", out.URL, authErr(err))
		}
		plan.data = data
		if o := s.putDocument(ctx, plan); o.State != AtprotoPublished {
			return fmt.Errorf("posted (%s), but the document record could not be updated: %s", out.URL, o.Detail)
		}
		return nil
	})
	return out, err
}

// fmBody is a file's body without its frontmatter.
func fmBody(data []byte) []byte {
	doc, err := frontmatter.Parse(data)
	if err != nil {
		return data
	}
	return doc.Body()
}

// fitGraphemes shortens s to at most n graphemes, ending with "…" if cut.
func fitGraphemes(s string, n int) string {
	if Graphemes(s) <= n {
		return s
	}
	r := []rune(s)
	for len(r) > 0 && Graphemes(string(r)+"…") > n {
		r = r[:len(r)-1]
	}
	return strings.TrimSpace(string(r)) + "…"
}
