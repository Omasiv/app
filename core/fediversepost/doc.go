// Package fediversepost posts a published entry to the fediverse on the user's explicit action, and reads the
// post's replies and counts (ADR 0031). The post is made through a signed-in fediverse.Provider, which the shell
// supplies: the core never holds a token. The post's reference (url, id and instance) is committed to the entry
// under the site's fediverse key, with the same base check as every publish-branch write.
package fediversepost

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/fediverse"
	"github.com/Omasiv/app/core/frontmatter"
	"github.com/Omasiv/app/core/postmedia"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/site"
	"github.com/Omasiv/app/core/standardsite"
	"github.com/go-git/go-git/v6/plumbing"
)

const (
	// DefaultLimit and DefaultURLChars are Mastodon's usual limits, used when the instance cannot be asked.
	DefaultLimit    = 500
	DefaultURLChars = 23
)

var (
	// ErrOff: the site has no fediverse settings.
	ErrOff = errors.New("fediversepost: this site does not post to the fediverse")
	// ErrCollectionOff: the entry's collection does not post to the fediverse.
	ErrCollectionOff = errors.New("fediversepost: this collection does not post to the fediverse")
	// ErrAlreadyPosted: the entry already has a post.
	ErrAlreadyPosted = errors.New("fediversepost: this entry is already posted to the fediverse")
	// ErrSignedOut: there is no signed-in account on this device.
	ErrSignedOut = errors.New("fediversepost: sign in to the fediverse account first")
	// ErrDraft: a draft changes the entry; publish or discard it first.
	ErrDraft = errors.New("fediversepost: the entry has a draft; publish or discard it first")
	// ErrReadOnly: the entry's frontmatter cannot hold the link to its post (JSON).
	ErrReadOnly = errors.New("fediversepost: this entry's frontmatter is JSON, which can't hold the link to its post")
	// ErrWrongAccount: the signed-in account is not the one the site's fediverse settings name.
	ErrWrongAccount = errors.New("fediversepost: signed in to a different account than the site's fediverse settings name")
)

// Preview is the suggested post for an entry.
type Preview struct {
	Text       string            `json:"text"`
	Visibility string            `json:"visibility"`
	Link       string            `json:"link"`
	Limit      int               `json:"limit"` // characters
	Used       int               `json:"used"`  // characters the text counts as
	Images     []postmedia.Image `json:"images,omitempty"`
	Problems   []string          `json:"problems,omitempty"` // per image: why it would be left out ("" = it goes)
}

// Input is what the user posts.
type Input struct {
	Text       string
	Visibility string // "" = the collection's
	NoImages   bool   // post the text alone, without the body's images
}

// Posted is a post an entry has on the fediverse.
type Posted struct {
	URL, ID, Instance string
	// LeftOut says which of the body's images the post went without; "" when none were left out.
	LeftOut string
}

// Status is an entry's fediverse state: "off" (no settings or collection), "ready" (signed in, not posted),
// "posted", or "signedout" (no signed-in account on this device).
type Status struct {
	State string
	Post  *Posted
	// The post's counts, and its replies. A reply's HTML is the server's, and must be sanitized before it is shown.
	ReplyCount, Favourites, Boosts int
	Replies                        []fediverse.Reply
	Gone                           bool   // the server no longer has the post
	Elsewhere                      bool   // the post is on another instance than the one signed in
	Error                          string // the server could not be asked; the rest is what is known
}

// Target is where a post goes: the site, and the signed-in provider for the account the settings name.
type Target struct {
	Site     *site.Site
	Provider fediverse.Provider
}

// entry is a published entry ready to post.
type entry struct {
	settings *schema.Fediverse
	coll     schema.FediverseCollection
	col      schema.Collection
	path     string
	data     []byte
	doc      *frontmatter.Doc
	fields   map[string]any
	d        standardsite.Document
	link     string
}

func load(snap content.Snapshot, collection, p string, now time.Time) (entry, error) {
	sc, err := schema.Load(snap.Main)
	if err != nil {
		return entry{}, err
	}
	if sc.Fediverse == nil {
		return entry{}, ErrOff
	}
	c, ok := sc.Fediverse.Collections[collection]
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
		return entry{}, fmt.Errorf("fediversepost: %s: %w", cp, repo.ErrNotFound)
	}
	doc, err := frontmatter.Parse(data)
	if err != nil {
		return entry{}, err
	}
	fields := doc.Fields()
	d := standardsite.DocumentFromEntry(content.Slug(cp), fields, string(doc.Body()), now, "")
	return entry{
		settings: sc.Fediverse, coll: c, col: col, path: cp, data: data, doc: doc, fields: fields, d: d,
		link: sc.Fediverse.URL + standardsite.ExpandPath(c.URL, content.Slug(cp), d.Published),
	}, nil
}

// Suggest suggests the post for an entry: its text from the site's template, and its link. The limit is the
// instance's when provider is given and can be asked, else Mastodon's usual.
func Suggest(ctx context.Context, provider fediverse.Provider, snap content.Snapshot, collection, p string, now time.Time) (Preview, error) {
	ent, err := load(snap, collection, p, now)
	if err != nil {
		return Preview{}, err
	}
	limit, urlChars := DefaultLimit, DefaultURLChars
	if provider != nil {
		if info, err := provider.Instance(ctx); err == nil {
			limit, urlChars = info.MaxChars, info.URLChars
		}
	}
	text := fediverse.BuildText(ent.coll.Template, textFields(ent.col, ent.fields, ent.d, ent.link), limit, urlChars)
	imgs := postmedia.Images(ent.doc.Body())
	problems, err := postmedia.Problems(snap.Main, snap.Ensure, ent.path, imgs, postmedia.MaxFediverseImage)
	if err != nil {
		return Preview{}, err
	}
	return Preview{
		Text: text, Visibility: ent.coll.Visibility, Link: ent.link,
		Limit: limit, Used: fediverse.CountChars(text, urlChars),
		Images: imgs, Problems: problems,
	}, nil
}

// Post makes the post for a published entry through the provider, and commits its reference to the entry. A retry
// with the same text and visibility returns the same post on the server, so a post whose link was not saved is
// linked by posting again.
func Post(ctx context.Context, t Target, snap content.Snapshot, collection, p string, in Input, author repo.Signature, now time.Time) (Posted, error) {
	ent, err := load(snap, collection, p, now)
	if err != nil {
		return Posted{}, err
	}
	if draftTouches(snap, ent.path) {
		return Posted{}, ErrDraft
	}
	key := ent.settings.Key
	if l := linkOf(ent.fields, key); l.URL != "" {
		return Posted{}, ErrAlreadyPosted
	}
	// The reference must be writable before the post exists: a post nothing points to is a mess.
	probe, err := frontmatter.Parse(ent.data)
	if err == nil {
		err = probe.Set(key, map[string]any{"url": "", "id": "", "instance": ""})
	}
	if err != nil {
		return Posted{}, ErrReadOnly
	}
	if t.Provider == nil {
		return Posted{}, ErrSignedOut
	}
	text := strings.TrimSpace(in.Text)
	switch {
	case text == "":
		return Posted{}, errors.New("write something to post")
	case !utf8.ValidString(text):
		return Posted{}, errors.New("the post is not valid text")
	}
	vis := in.Visibility
	if vis == "" {
		vis = ent.coll.Visibility
	}
	if vis != schema.VisibilityPublic && vis != schema.VisibilityUnlisted {
		return Posted{}, fmt.Errorf("the visibility must be %s or %s", schema.VisibilityPublic, schema.VisibilityUnlisted)
	}
	acct, err := t.Provider.Verify(ctx)
	if err != nil {
		return Posted{}, fmt.Errorf("fediversepost: check the account: %w", err)
	}
	if acct.Acct != ent.settings.Acct {
		return Posted{}, ErrWrongAccount
	}
	info, err := t.Provider.Instance(ctx)
	if err != nil {
		return Posted{}, fmt.Errorf("fediversepost: ask the instance: %w", err)
	}
	if used := fediverse.CountChars(text, info.URLChars); used > info.MaxChars {
		return Posted{}, fmt.Errorf("the post is too long: %d of %d characters", used, info.MaxChars)
	}

	var mediaIDs []string
	var leftOut string
	if !in.NoImages {
		fetched, skipped, err := postmedia.Fetch(ctx, nil, snap.Main, snap.Ensure, ent.path,
			postmedia.Images(ent.doc.Body()), postmedia.MaxFediverseImage)
		if err != nil {
			return Posted{}, err
		}
		leftOut = postmedia.LeftOut(skipped)
		for _, f := range fetched {
			id, err := t.Provider.UploadMedia(ctx, fediverse.Media{Data: f.Data, MIME: f.MIME, Alt: f.Alt})
			if err != nil {
				return Posted{}, fmt.Errorf("fediversepost: upload an image: %w", err)
			}
			mediaIDs = append(mediaIDs, id)
		}
	}
	post, err := t.Provider.Post(ctx, fediverse.PostInput{
		Text: text, Visibility: vis, Language: language(ent.fields),
		IdempotencyKey: idempotencyKey(ent.settings.Instance+"/"+acct.ID, ent.path, vis, text),
		MediaIDs:       mediaIDs,
	})
	if err != nil {
		return Posted{}, fmt.Errorf("fediversepost: post: %w", err)
	}
	out := Posted{URL: post.URL, ID: post.ID, Instance: ent.settings.Instance, LeftOut: leftOut}
	if err := ent.doc.Set(key, map[string]any{"url": out.URL, "id": out.ID, "instance": out.Instance}); err != nil {
		return out, ErrReadOnly
	}
	if _, err := t.Site.CommitPublished(ctx, plumbing.NewHash(snap.Rev),
		[]repo.Change{{Path: ent.path, Content: ent.doc.Bytes()}},
		"Link the entry to its fediverse post", author); err != nil {
		if errors.Is(err, site.ErrPublishMoved) {
			return out, fmt.Errorf("fediversepost: the post is made (%s) but the entry is not linked yet: %w; post again with the same text to link it", out.URL, err)
		}
		return out, err
	}
	return out, nil
}

// Read returns an entry's status: its post, and the post's replies and counts when the provider is signed in to
// the account that made it.
func Read(ctx context.Context, provider fediverse.Provider, snap content.Snapshot, collection, p string, now time.Time) (Status, error) {
	sc, err := schema.Load(snap.Main)
	if err != nil {
		return Status{}, err
	}
	if sc.Fediverse == nil {
		return Status{State: "off"}, nil
	}
	if c, ok := sc.Fediverse.Collections[collection]; !ok || c.Post == schema.PostOff {
		return Status{State: "off"}, nil
	}
	ent, err := load(snap, collection, p, now)
	if err != nil {
		return Status{}, err
	}
	out := Status{State: "ready"}
	if l := linkOf(ent.fields, ent.settings.Key); l.URL != "" {
		out.State, out.Post = "posted", &l
	}
	if out.Post == nil {
		return out, nil
	}
	if provider == nil {
		out.State = "signedout"
		return out, nil
	}
	if out.Post.Instance != "" && out.Post.Instance != ent.settings.Instance {
		out.Elsewhere = true
		return out, nil
	}
	thread, err := provider.Replies(ctx, out.Post.ID)
	switch {
	case errors.Is(err, fediverse.ErrNotFound):
		out.Gone = true
	case err != nil:
		out.Error = "the server could not be reached: " + err.Error()
	default:
		out.ReplyCount, out.Favourites, out.Boosts = thread.ReplyCount, thread.Favourites, thread.Boosts
		out.Replies = thread.Replies
	}
	return out, nil
}

// idempotencyKey is the post's key on the server: stable for the account, the entry, the visibility and the text,
// so a retry is the same post, and a different text is a different post.
func idempotencyKey(instance, p, vis, text string) string {
	h := sha256.Sum256([]byte(strings.Join([]string{instance, p, vis, text}, "\x00")))
	return hex.EncodeToString(h[:16])
}

func linkOf(fields map[string]any, key string) Posted {
	m, _ := fields[key].(map[string]any)
	var l Posted
	l.URL, _ = m["url"].(string)
	l.ID, _ = m["id"].(string)
	l.Instance, _ = m["instance"].(string)
	return l
}

func language(fields map[string]any) string {
	for _, k := range []string{"lang", "language"} {
		if v, _ := fields[k].(string); v != "" {
			return v
		}
	}
	return ""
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

func findCollection(cs []schema.Collection, name string) (schema.Collection, error) {
	for _, c := range cs {
		if c.Name == name {
			return c, nil
		}
	}
	return schema.Collection{}, fmt.Errorf("fediversepost: no collection %q: %w", name, repo.ErrNotFound)
}

// snapHash is the publish-branch revision a snapshot was read from, for the base check of a publish-branch commit.
func snapHash(snap content.Snapshot) plumbing.Hash { return plumbing.NewHash(snap.Rev) }
