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
	"time"

	"github.com/Omasiv/app/core/atproto"
	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/fediverse"
	"github.com/Omasiv/app/core/frontmatter"
	"github.com/Omasiv/app/core/publish"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/site"
	"github.com/Omasiv/app/core/standardsite"
	"github.com/go-git/go-git/v6/plumbing"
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
}

// Input is what the user posts: the text, and whether a card linking the entry is attached.
type Input struct {
	Text     string
	LinkCard bool
}

// Posted is a post made for an entry, and what became of its document record.
type Posted struct {
	URI, CID string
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
	return Preview{
		Text: text, Link: link, Title: d.Title, Description: d.Description,
		Limit: standardsite.MaxPostGraphemes,
	}, nil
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
	ent, err := load(snap, collection, p)
	if err != nil {
		return Posted{}, err
	}
	if draftTouches(snap, ent.path) {
		return Posted{}, ErrDraft
	}
	key := ent.settings.Key
	if standardsite.ReadLink(ent.doc.Fields(), key).URI != "" {
		return Posted{}, ErrAlreadyPosted
	}
	if t.Session == nil || t.Client == nil {
		return Posted{}, ErrSignedOut
	}
	did := t.Session.Metadata().Identity.DID
	if did != ent.settings.DID {
		return Posted{}, ErrWrongAccount
	}
	// Check that the reference can be written before the post exists: a post that is not linked is a mess.
	probe, err := frontmatter.Parse(ent.data)
	if err == nil {
		err = probe.Set(key, map[string]any{"uri": "", "cid": ""})
	}
	if err != nil {
		return Posted{}, ErrReadOnly
	}
	d := standardsite.DocumentFromEntry(content.Slug(ent.path), ent.doc.Fields(), string(ent.doc.Body()), now, "")
	link := ent.link(d.Published)
	var card *standardsite.Card
	if in.LinkCard {
		card = &standardsite.Card{URI: link, Title: d.Title, Description: d.Description}
	}
	record, err := standardsite.PostRecord(in.Text, now, card, nil)
	if err != nil {
		return Posted{}, err
	}
	rkey := postKey(did, ent.path)
	res, sess, err := standardsite.PutPost(ctx, t.Client, *t.Session, rkey, record)
	*t.Session = sess
	if err != nil {
		return Posted{}, fmt.Errorf("bluesky: write the post: %w", err)
	}
	if err := ent.doc.Set(key, map[string]any{"uri": res.URI, "cid": res.CID}); err != nil {
		return Posted{URI: res.URI, CID: res.CID}, ErrReadOnly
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
	out := Posted{URI: res.URI, CID: res.CID}
	// A published entry's document record carries the reference too: write it again from the new file.
	fresh, err := content.Current(t.Site)
	if err != nil {
		return out, err
	}
	if linked(fresh, ent.path) {
		o, err := publish.Retry(ctx, t, fresh, content.Ref{Collection: collection, Path: ent.path}, now, tids)
		if err != nil {
			return out, err
		}
		out.Document = o
	}
	return out, nil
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
	col, err := findCollection(sc.Collections, collection)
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

func findCollection(cs []schema.Collection, name string) (schema.Collection, error) {
	for _, c := range cs {
		if c.Name == name {
			return c, nil
		}
	}
	return schema.Collection{}, fmt.Errorf("bluesky: no collection %q: %w", name, repo.ErrNotFound)
}
