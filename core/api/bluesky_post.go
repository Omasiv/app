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

	"github.com/webxsid/pressroom/core/atproto"
	"github.com/webxsid/pressroom/core/fediverse"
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
	Link        string `json:"link"` // the entry's address on the site
	Title       string `json:"title"`
	Description string `json:"description"`
	Image       string `json:"image,omitempty"` // repo path of the card thumbnail
	Limit       int    `json:"limit"`           // graphemes
	// Images are the body's images that go with the post. With any, Bluesky shows them in
	// place of a link card, and the link goes at the end of the text instead.
	Images []PostImage `json:"images,omitempty"`
}

// BlueskyPost is a post made for an entry.
type BlueskyPost struct {
	URI string `json:"uri"`
	CID string `json:"cid"`
	URL string `json:"url"` // on bsky.app
	// LeftOut names the body's images the post went without (missing, too large).
	LeftOut string `json:"leftOut,omitempty"`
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
		case unicode.Is(unicode.Mn, r),
			unicode.Is(unicode.Me, r),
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

// linkFacets marks every URL in text as a link (byte offsets, as the
// facet index requires).
func linkFacets(text string) []map[string]any {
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

// postEntry is a published entry ready to post.
type postEntry struct {
	sc       schema.Schema
	settings *schema.Bluesky
	coll     schema.BlueskyCollection
	path     string
	data     []byte
	link     map[string]any // the entry's {uri, cid}, once posted
	preview  BlueskyPreview
	// readOnly: the entry's frontmatter can't take the link (JSON), so it can't be posted.
	readOnly bool
}

func (s *Service) loadPostEntry(
	site fs.FS,
	repo *gitsync.Repo,
	ref EntryRef,
	checkDraft bool,
) (*postEntry, error) {
	sc, _, p, err := entryContext(site, ref)
	if err != nil {
		return nil, err
	}
	b := sc.Bluesky
	if b == nil {
		return nil, ErrBlueskyOff
	}
	c, ok := b.Collections[ref.Collection]
	if !ok || !postsOn(c.Post) {
		return nil, ErrBlueskyCollectionOff
	}
	if checkDraft {
		drafts, err := draftViews(repo)
		if err != nil {
			return nil, err
		}
		if _, ok := draftFor(drafts, p); ok {
			return nil, &ConflictError{
				Kind: ConflictHasDraft,
				Path: p,
				Msg:  p + " has a draft; publish or discard it first",
			}
		}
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
	slug := entrySlug(p)
	when, ok := entryTime(f)
	if !ok {
		when = s.now()
	}
	title := firstText(f, "title", "name", "heading")
	if title == "" {
		title = slug
	}
	desc := firstText(f, "description", "summary", "excerpt", "subtitle")
	link := b.URL + schema.EntryURLPath(
		c.URL,
		slug,
		when.Format("2006"),
		when.Format("01"),
		when.Format("02"),
	)
	e := &postEntry{sc: sc, settings: b, coll: c, path: p, data: data}
	e.link, _ = f[b.Key].(map[string]any)
	e.readOnly = doc.Set(b.Key, map[string]any{"uri": "", "cid": ""}) != nil // in memory only
	e.preview = BlueskyPreview{
		Link:        link,
		Title:       title,
		Description: desc,
		Image:       thumbPath(site, f),
		Limit:       maxPostGraphemes,
	}
	e.preview.Images = imagePreviews(site, p, data, maxBlueskyImage)
	e.preview.Text = fediverse.BuildText(
		c.Template,
		postFields(f, data, title, link, desc, when, ok),
		maxPostGraphemes,
		utf8.RuneCountInString(link),
	)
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
			if st, err := fs.Stat(site, p); err == nil && !st.IsDir() &&
				st.Size() <= maxThumbBytes {
				return p
			}
		}
	}
	return ""
}

// PreviewBlueskyPost suggests a post for a published entry.
func (s *Service) PreviewBlueskyPost(siteID string, ref EntryRef) (BlueskyPreview, error) {
	var out BlueskyPreview
	err := s.withSiteRepo(
		siteID,
		"preview Bluesky post",
		func(repo *gitsync.Repo, _ string, site fs.FS) error {
			e, err := s.loadPostEntry(site, repo, ref, true)
			if err != nil {
				return err
			}
			out = e.preview
			return nil
		},
	)
	return out, err
}

// BlueskyPostInput is what the user posts.
type BlueskyPostInput struct {
	Text string `json:"text"`
	// LinkCard attaches a card linking the entry on the site.
	LinkCard bool `json:"linkCard"`
	// Images attaches the body's images instead (a post has one embed). The link the card
	// would have carried is added to the text when LinkCard is also set.
	Images bool `json:"images"`
}

// PostToBluesky posts for a published entry, with a card linking the entry
// if asked. It needs only the site's Bluesky settings: Standard.site may be
// off. The post's reference is committed to the entry under Bluesky's own key;
// when the same account also publishes the entry as a Standard.site document,
// the reference is added to that record too.
func (s *Service) PostToBluesky(
	ctx context.Context,
	siteID string,
	ref EntryRef,
	in BlueskyPostInput,
) (BlueskyPost, error) {
	release, cerr := s.claimFor(ctx, siteID, ref, "bluesky")
	if cerr != nil {
		return BlueskyPost{}, cerr
	}
	defer release()
	author, ok := s.siteAuthor(siteID)
	if !ok {
		return BlueskyPost{}, ErrNotFound
	}
	text := strings.TrimSpace(in.Text)
	switch {
	case text == "":
		return BlueskyPost{}, errors.New("write something to post")
	case !utf8.ValidString(text):
		return BlueskyPost{}, errors.New("the post is not valid text")
	case Graphemes(text) > maxPostGraphemes || len(text) > maxPostBytes:
		return BlueskyPost{}, fmt.Errorf(
			"the post is too long: up to %d characters",
			maxPostGraphemes,
		)
	}
	// The images are read, downloaded and uploaded before the site's lock is taken: on a slow
	// network that takes a while, and the entry stays readable meanwhile.
	var images []map[string]any
	var skipped []string
	if in.Images {
		pics, sk, sc, err := s.entryPostImages(ctx, siteID, ref, maxBlueskyImage)
		if err != nil {
			return BlueskyPost{}, err
		}
		skipped = sk
		if len(pics) > 0 && sc.Bluesky != nil {
			sess, xc, err := s.atprotoSession(ctx, sc.Bluesky.DID)
			if err != nil {
				return BlueskyPost{}, err
			}
			for _, im := range pics {
				blob, err := xc.UploadBlob(ctx, sess, im.Data, im.MIME)
				if err != nil {
					return BlueskyPost{}, fmt.Errorf("upload an image to Bluesky: %w", err)
				}
				images = append(images, map[string]any{"alt": im.Alt, "image": blob})
			}
		}
	}
	var out BlueskyPost
	err := s.withSiteRepo(
		siteID,
		"post to Bluesky",
		func(repo *gitsync.Repo, mainRev string, site fs.FS) error {
			e, err := s.loadPostEntry(site, repo, ref, true)
			if err != nil {
				return err
			}
			if e.readOnly {
				return errors.New(
					"this entry's frontmatter is JSON, which can't hold the link to its post",
				)
			}
			if u, _ := e.link["uri"].(string); u != "" {
				return ErrAlreadyPosted
			}
			did := e.settings.DID
			sess, xc, err := s.atprotoSession(ctx, did)
			if err != nil {
				return err
			}
			// The post's key is the document's when the same account publishes one: a
			// retry after a failed commit replaces the post instead of posting twice.
			var plan *docPlan
			rkey := ""
			if a := e.sc.Atproto; a != nil && a.DID == did {
				if p, err := planDocument(e.sc, ref.Collection, e.path, e.data, nil, s.now(), &s.tids); err == nil &&
					p.willPut() &&
					!p.changed {
					plan, rkey = p, p.rkey
				}
			}
			if rkey == "" {
				// Saved before the post, so a retry replaces it instead of posting twice.
				if rkey = s.blueskyPendingKey(siteID, e.path); rkey == "" {
					rkey = s.tids.Next(s.now())
					if err := s.setBlueskyPendingKey(siteID, e.path, rkey); err != nil {
						return err
					}
				}
			}
			post := map[string]any{
				"$type": collPost, "text": text, "createdAt": s.now().UTC().Format("2006-01-02T15:04:05.000Z"),
			}
			// A post has one embed: the body's images when asked for and it has any (the link
			// then goes in the text), else the link card when asked for.
			if len(images) > 0 {
				post["embed"] = map[string]any{"$type": "app.bsky.embed.images", "images": images}
				// The images take the embed: the link the card would have carried goes in the text.
				if in.LinkCard && !strings.Contains(text, e.preview.Link) {
					withLink := text + "\n\n" + e.preview.Link
					if Graphemes(withLink) > maxPostGraphemes || len(withLink) > maxPostBytes {
						return fmt.Errorf(
							"with the link added (the images take the link card's place), the post is over %d characters",
							maxPostGraphemes,
						)
					}
					text = withLink
					post["text"] = text
				}
			} else if in.LinkCard {
				external := map[string]any{
					"uri":         e.preview.Link,
					"title":       e.preview.Title,
					"description": e.preview.Description,
				}
				if e.preview.Image != "" {
					if b, err := fs.ReadFile(site, e.preview.Image); err == nil {
						if mime := http.DetectContentType(b); strings.HasPrefix(mime, "image/") {
							if blob, err := xc.UploadBlob(ctx, sess, b, mime); err == nil {
								external["thumb"] = blob
							}
						}
					}
				}
				post["embed"] = map[string]any{
					"$type":    "app.bsky.embed.external",
					"external": external,
				}
			}
			if facets := linkFacets(text); len(facets) > 0 {
				post["facets"] = facets
			}
			res, err := xc.PutRecord(ctx, sess, collPost, rkey, post)
			if err != nil {
				return fmt.Errorf("post to Bluesky: %w", err)
			}
			out = BlueskyPost{
				URI:     res.URI,
				CID:     res.CID,
				URL:     "https://bsky.app/profile/" + did + "/post/" + rkey,
				LeftOut: leftOut(skipped),
			}

			// Record the post on the entry, then on its document record. The post
			// stands even if these fail: say so rather than post twice.
			doc, err := frontmatter.Parse(e.data)
			if err != nil {
				return err
			}
			if err := doc.Set(e.settings.Key, map[string]any{"uri": res.URI, "cid": res.CID}); err != nil {
				return fmt.Errorf(
					"posted (%s), but the entry could not be updated: %w",
					out.URL,
					err,
				)
			}
			data := doc.Bytes()
			if _, err := repo.CommitToMain(ctx, gitsync.Change{Quiet: true, Base: mainRev, Files: map[string][]byte{e.path: data}, Message: "Post " + e.path + " to Bluesky", Author: author}); err != nil {
				return fmt.Errorf(
					"posted (%s), but the entry could not be updated: %w",
					out.URL,
					authErr(err),
				)
			}
			_ = s.setBlueskyPendingKey(siteID, e.path, "") // the link is on the entry now
			if plan != nil {
				plan.data = data
				if o := s.putDocument(ctx, plan); o.State != AtprotoPublished {
					return fmt.Errorf(
						"posted (%s), but the document record could not be updated: %s",
						out.URL,
						o.Detail,
					)
				}
			}
			return nil
		},
	)
	return out, err
}

// EntryBluesky is an entry's Bluesky state.
type EntryBluesky struct {
	// State: "off" (the site or collection does not post), "ready" (not posted yet),
	// "posted", or "signedout" (this device does not have the account).
	State string       `json:"state"`
	Post  *BlueskyPost `json:"post,omitempty"`
	// Key is the frontmatter key the app owns for the link; hide it from the form ("" = off).
	Key string `json:"key,omitempty"`
}

// GetEntryBluesky reports whether an entry can be posted to Bluesky, or has been. It makes no network call.
func (s *Service) GetEntryBluesky(
	ctx context.Context,
	siteID string,
	ref EntryRef,
) (EntryBluesky, error) {
	var out EntryBluesky
	err := s.withSiteFS(siteID, "Bluesky state", func(site fs.FS) error {
		sc, _, p, err := entryContext(site, ref)
		if err != nil {
			return err
		}
		b := sc.Bluesky
		if b == nil {
			out.State = "off"
			return nil
		}
		out.Key = b.Key
		if c, ok := b.Collections[ref.Collection]; !ok || !postsOn(c.Post) {
			out.State = "off"
			return nil
		}
		out.State = "ready"
		if data, err := fs.ReadFile(site, p); err == nil {
			if doc, err := frontmatter.Parse(data); err == nil {
				m, _ := doc.Fields()[b.Key].(map[string]any)
				if uri, _ := m["uri"].(string); uri != "" {
					cid, _ := m["cid"].(string)
					out.State, out.Post = "posted", &BlueskyPost{URI: uri, CID: cid}
					if d, _, k, err := atproto.ParseRecordURI(uri); err == nil {
						out.Post.URL = "https://bsky.app/profile/" + d + "/post/" + k
					}
					return nil
				}
			}
		}
		if _, ok := s.atprotoIdentityForDID(b.DID); !ok {
			out.State = "signedout"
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
