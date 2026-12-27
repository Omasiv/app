// Package bluesky posts a published entry to Bluesky on the user's explicit action (ADR 0028). The post is a
// record on the user's PDS. Its reference (uri and cid) is committed to the entry's file under the site's Bluesky
// key, and the entry's document record is written again with that reference, when the entry has one.
package bluesky

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"time"

	"github.com/Omasiv/app/core/atproto"
	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/fediverse"
	"github.com/Omasiv/app/core/frontmatter"
	"github.com/Omasiv/app/core/postmedia"
	"github.com/Omasiv/app/core/publish"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/site"
	"github.com/Omasiv/app/core/standardsite"
	"github.com/go-git/go-git/v5/plumbing"
)

var (
	// ErrOff: the site has no Bluesky settings.
	ErrOff = errors.New("bluesky: this site does not post to Bluesky")
	// ErrCollectionOff: the entry's collection does not post to Bluesky.
	ErrCollectionOff = errors.New("bluesky: this collection does not post to Bluesky")
	// ErrAlreadyPosted: the entry already has a Bluesky post.
	ErrAlreadyPosted = errors.New("bluesky: this entry is already posted to Bluesky")
	// ErrSignedOut: there is no atproto session to post with.
	ErrSignedOut = errors.New("bluesky: sign in to atproto first")
	// ErrDraft: a draft changes the entry; publish or discard it first.
	ErrDraft = errors.New("bluesky: the entry has a draft; publish or discard it first")
	// ErrReadOnly: the entry's frontmatter cannot hold the link to its post (JSON).
	ErrReadOnly = errors.New("bluesky: this entry's frontmatter is JSON, which can't hold the link to its post")
	// ErrWrongAccount: the session is for another account than the one the Bluesky settings name.
	ErrWrongAccount = errors.New("bluesky: signed in to a different account than the site's Bluesky settings name")
)

// Preview is the suggested post for an entry.
type Preview struct {
	Text        string `json:"text"`
	Link        string `json:"link"` // the entry's address on the site
	Title       string `json:"title"`
	Description string `json:"description"`
	Limit       int    `json:"limit"` // graphemes
	// Image is the site path of the card's thumbnail, "" when there is none.
	Image string `json:"image,omitempty"`
	// Images are the body's images, which go with the post as attachments instead of the card.
	Images []PreviewImage `json:"images,omitempty"`
}

// PreviewImage is one of the body's images, with why it will be left out ("" = it goes).
type PreviewImage struct {
	Src     string `json:"src"`
	Alt     string `json:"alt,omitempty"`
	Problem string `json:"problem,omitempty"`
}

// Input is what the user posts: the text, whether a card linking the entry is attached, and whether the body's
// images are attached instead (a post has one embed: the images take the card's place, and the link goes in the
// text).
type Input struct {
	Text     string
	LinkCard bool
	Images   bool
}

// Posted is a post made for an entry, and what became of its document record.
type Posted struct {
	URI, CID string
	// LeftOut says which of the body's images the post went without, and why; "" when none were left out.
	LeftOut string
	// Document is the outcome of writing the entry's document record again with the reference; zero when the
	// entry has no document record yet (it is published later, and carries the reference then).
	Document publish.Outcome
}

// Target is where a post goes: the site, and the atproto account and client that write the post.
type Target = publish.Target

// Suggest suggests the post for an entry: its text from the site's template, and its link.
func Suggest(snap content.Snapshot, collection, p string, now time.Time) (Preview, error) {
	ent, err := load(snap, collection, p)
	if err != nil {
		return Preview{}, err
	}
	fields := ent.doc.Fields()
	d := standardsite.DocumentFromEntry(content.Slug(ent.path), fields, string(ent.doc.Body()), now, "")
	link := ent.link(d.Published)
	text := fediverse.BuildText(
		ent.coll.Template,
		textFields(ent.col, fields, d, link),
		standardsite.MaxPostGraphemes,
		len([]rune(link)),
	)
	imgs := postmedia.Images(ent.doc.Body())
	problems, err := postmedia.Problems(snap.Main, snap.Ensure, ent.path, imgs, postmedia.MaxBlueskyImage)
	if err != nil {
		return Preview{}, err
	}
	thumb, err := postmedia.Thumb(snap.Main, snap.Ensure, fields, standardsite.MaxThumbBytes)
	if err != nil {
		return Preview{}, err
	}
	pv := Preview{
		Text: text, Link: link, Title: d.Title, Description: d.Description,
		Limit: standardsite.MaxPostGraphemes, Image: thumb,
	}
	for i, im := range imgs {
		pv.Images = append(pv.Images, PreviewImage{Src: im.Src, Alt: im.Alt, Problem: problems[i]})
	}
	return pv, nil
}

// attachImages reads the entry's images, uploads them to the account, and returns them for the post with the
// images the post went without. An upload that fails stops the post: a post without an image it promised is not
// what the user asked for.
func attachImages(ctx context.Context, t Target, snap content.Snapshot, ent entry) ([]standardsite.Image, string, error) {
	fetched, skipped, err := postmedia.Fetch(ctx, nil, snap.Main, snap.Ensure, ent.path,
		postmedia.Images(ent.doc.Body()), postmedia.MaxBlueskyImage)
	if err != nil {
		return nil, "", err
	}
	var out []standardsite.Image
	for _, f := range fetched {
		blob, sess, err := t.Client.UploadBlob(ctx, *t.Session, f.Data, f.MIME)
		*t.Session = sess
		if err != nil {
			return nil, "", fmt.Errorf("bluesky: upload an image: %w", err)
		}
		out = append(out, standardsite.Image{Alt: f.Alt, Blob: blob})
	}
	return out, postmedia.LeftOut(skipped), nil
}

// thumbFor uploads the entry's card thumbnail, or returns nil when there is none or it cannot be used. A card
// without its thumbnail is still a card, so a failed upload does not stop the post.
func thumbFor(ctx context.Context, t Target, snap content.Snapshot, ent entry) *atproto.Blob {
	p, err := postmedia.Thumb(snap.Main, snap.Ensure, ent.doc.Fields(), standardsite.MaxThumbBytes)
	if err != nil || p == "" {
		return nil
	}
	if err := snap.Ensure(p); err != nil {
		return nil
	}
	b, err := fs.ReadFile(snap.Main, p)
	if err != nil {
		return nil
	}
	blob, sess, err := standardsite.UploadThumb(ctx, t.Client, *t.Session, b)
	*t.Session = sess
	if err != nil {
		return nil
	}
	return blob
}

// Post writes the post for a published entry, commits its reference to the entry's file, and writes the entry's
// document record again when the entry has one. The post's key is derived from the account and the entry, so a
// retry after a failed commit replaces the post instead of making a second one.
func Post(
	ctx context.Context,
	t Target,
	snap content.Snapshot,
	collection, p string,
	in Input,
	author repo.Signature,
	now time.Time,
	tids *atproto.TIDClock,
) (Posted, error) {
	ent, out, err := send(ctx, t, snap, collection, p, in, now)
	if err != nil {
		return Posted{}, err
	}
	key := ent.settings.Key
	if err := ent.doc.Set(key, map[string]any{"uri": out.URI, "cid": out.CID}); err != nil {
		return out, ErrReadOnly
	}
	// The reference goes on the publish branch on top of the revision the post was planned from. If the branch
	// moved, the post exists but is not linked: posting again links it, since the post's key does not change.
	if _, err := t.Site.CommitPublished(ctx, plumbing.NewHash(snap.Rev),
		[]repo.Change{{Path: ent.path, Content: ent.doc.Bytes()}},
		"Link the entry to its Bluesky post", author); err != nil {
		if errors.Is(err, site.ErrPublishMoved) {
			return Posted{}, fmt.Errorf("bluesky: the post is made but the entry is not linked yet: %w; post again to link it", err)
		}
		return Posted{}, err
	}
	// A published entry's document record carries the reference too: write it again from the new file.
	fresh, err := content.Current(ctx, t.Site)
	if err != nil {
		return out, err
	}
	out.Document, _, err = Rerecord(ctx, t, fresh, collection, ent.path, now, tids)
	return out, err
}

// Send writes the post for a published entry and does not link the entry to it: the Outbox saves the links of many
// posts together (ADR 0253). The post's key is derived from the account and the entry, so sending again replaces it.
func Send(ctx context.Context, t Target, snap content.Snapshot, collection, p string, in Input, now time.Time) (Posted, error) {
	_, out, err := send(ctx, t, snap, collection, p, in, now)
	return out, err
}

// Rerecord writes a linked entry's document record again, with the reference its file now has. applies is false for an
// entry that has no record.
func Rerecord(ctx context.Context, t Target, snap content.Snapshot, collection, p string, now time.Time, tids *atproto.TIDClock) (o publish.Outcome, applies bool, err error) {
	if !linked(snap, p) {
		return publish.Outcome{}, false, nil
	}
	o, err = publish.Retry(ctx, t, snap, content.Ref{Collection: collection, Path: p}, now, tids)
	return o, true, err
}

func send(ctx context.Context, t Target, snap content.Snapshot, collection, p string, in Input, now time.Time) (entry, Posted, error) {
	ent, err := load(snap, collection, p)
	if err != nil {
		return entry{}, Posted{}, err
	}
	if draftTouches(snap, ent.path) {
		return entry{}, Posted{}, ErrDraft
	}
	key := ent.settings.Key
	if standardsite.ReadLink(ent.doc.Fields(), key).URI != "" {
		return entry{}, Posted{}, ErrAlreadyPosted
	}
	if t.Session == nil || t.Client == nil {
		return entry{}, Posted{}, ErrSignedOut
	}
	did := t.Session.Metadata().Identity.DID
	if did != ent.settings.DID {
		return entry{}, Posted{}, ErrWrongAccount
	}
	// Check that the reference can be written before the post exists: a post that is not linked is a mess.
	probe, err := frontmatter.Parse(ent.data)
	if err == nil {
		err = probe.Set(key, map[string]any{"uri": "", "cid": ""})
	}
	if err != nil {
		return entry{}, Posted{}, ErrReadOnly
	}
	d := standardsite.DocumentFromEntry(content.Slug(ent.path), ent.doc.Fields(), string(ent.doc.Body()), now, "")
	link := ent.link(d.Published)
	text := in.Text
	var card *standardsite.Card
	var images []standardsite.Image
	var leftOut string
	if in.Images {
		images, leftOut, err = attachImages(ctx, t, snap, ent)
		if err != nil {
			return entry{}, Posted{}, err
		}
	}
	switch {
	case len(images) > 0:
		// The images take the card's place; the link goes at the end of the text instead.
		if in.LinkCard && !strings.Contains(text, link) {
			text += "\n\n" + link
		}
	case in.LinkCard:
		card = &standardsite.Card{URI: link, Title: d.Title, Description: d.Description}
		card.Thumb = thumbFor(ctx, t, snap, ent)
	}
	record, err := standardsite.PostRecord(text, now, card, images)
	if err != nil {
		return entry{}, Posted{}, err
	}
	rkey := postKey(did, ent.path)
	res, sess, err := standardsite.PutPost(ctx, t.Client, *t.Session, rkey, record)
	*t.Session = sess
	if err != nil {
		return entry{}, Posted{}, fmt.Errorf("bluesky: write the post: %w", err)
	}
	return ent, Posted{URI: res.URI, CID: res.CID, LeftOut: leftOut}, nil
}

// entry is an entry on the snapshot, ready to post.
type entry struct {
	settings *schema.Bluesky
	coll     schema.BlueskyCollection
	col      schema.Collection
	path     string
	data     []byte
	doc      *frontmatter.Doc
	site     string // the site's address, https, without a trailing slash
}

func load(snap content.Snapshot, collection, p string) (entry, error) {
	sc, err := schema.Load(snap.Main)
	if err != nil {
		return entry{}, err
	}
	if sc.Bluesky == nil {
		return entry{}, ErrOff
	}
	c, ok := sc.Bluesky.Collections[collection]
	if !ok || c.Post == schema.PostOff {
		return entry{}, ErrCollectionOff
	}
	col, err := content.CollectionNamed(sc.Collections, collection)
	if err != nil {
		return entry{}, err
	}
	cp, err := content.CheckPath(col, p)
	if err != nil {
		return entry{}, err
	}
	if err := snap.Ensure(cp); err != nil {
		return entry{}, err
	}
	data, err := fs.ReadFile(snap.Main, cp)
	if err != nil {
		return entry{}, fmt.Errorf("bluesky: %s: %w", cp, repo.ErrNotFound)
	}
	doc, err := frontmatter.Parse(data)
	if err != nil {
		return entry{}, err
	}
	return entry{settings: sc.Bluesky, coll: c, col: col, path: cp, data: data, doc: doc, site: sc.Bluesky.URL}, nil
}

// link is the entry's address on the site, for the day it was published.
func (e entry) link(published time.Time) string {
	return e.site + standardsite.ExpandPath(e.coll.URL, content.Slug(e.path), published)
}

func textFields(col schema.Collection, fields map[string]any, d standardsite.Document, link string) fediverse.TextFields {
	f := fediverse.TextFields{
		Title:   d.Title,
		URL:     link,
		Summary: d.Description,
		Body:    d.Text,
		Date:    d.Published.Format("2006-01-02"),
		Tags:    d.Tags,
		Fields:  map[string]string{},
	}
	for _, fd := range col.Fields {
		if v, ok := fields[fd.Name]; ok && v != nil {
			f.Fields[fd.Name] = fmt.Sprint(v)
		}
	}
	return f
}

// draftTouches says whether a draft changes the entry.
func draftTouches(snap content.Snapshot, p string) bool {
	for _, d := range snap.Drafts {
		for _, t := range d.Touched {
			if t == p {
				return true
			}
		}
	}
	return false
}

// linked says whether the entry on the snapshot links to a document record, as a published entry does: the
// atproto settings name the key, and the file holds a link under it.
func linked(snap content.Snapshot, p string) bool {
	st, found, err := standardsite.LoadSettings(snap.Main)
	if err != nil || !found {
		return false
	}
	if err := snap.Ensure(p); err != nil {
		return false
	}
	data, err := fs.ReadFile(snap.Main, p)
	if err != nil {
		return false
	}
	doc, err := frontmatter.Parse(data)
	if err != nil {
		return false
	}
	return standardsite.ReadLink(doc.Fields(), st.Key).URI != ""
}

// postKey is the post's record key: stable for an account and an entry, so posting again replaces the post.
func postKey(did, p string) string {
	h := sha256.Sum256([]byte(did + "\x00" + p))
	return "omasiv-" + hex.EncodeToString(h[:12])
}

// PostAddress is a post's page on bsky.app, from its at:// address; "" when it is not one.
func PostAddress(uri string) string {
	did, collection, rkey, err := atproto.ParseRecordURI(uri)
	if err != nil || collection != standardsite.PostCollection {
		return ""
	}
	return "https://bsky.app/profile/" + did + "/post/" + rkey
}
