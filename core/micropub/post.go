package micropub

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"path"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/fediverse"
	"github.com/Omasiv/app/core/frontmatter"
	"github.com/Omasiv/app/core/posterr"
	"github.com/Omasiv/app/core/postmedia"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/standardsite"
	"github.com/go-git/go-git/v5/plumbing"
)

var (
	// ErrCollectionOff: the collection does not post to Micropub.
	ErrCollectionOff = errors.New("micropub: this collection does not post to Micropub")
	// ErrAlreadyPosted: the entry already has its Micropub post.
	ErrAlreadyPosted = errors.New("micropub: this entry is already posted to Micropub")
	// ErrSignedOut: the shell has no client for the endpoint the settings name.
	ErrSignedOut = errors.New("micropub: sign in to the Micropub endpoint first")
	// ErrDraft: the entry has a draft; it is not published yet.
	ErrDraft = errors.New("micropub: the entry has a draft; publish or discard it first")
	// ErrReadOnly: the entry's frontmatter is JSON, which can't hold the link to its post.
	ErrReadOnly = errors.New("micropub: this entry's frontmatter is JSON, which can't hold the link to its post")
	// ErrWrongEndpoint: the client is for another endpoint than the settings name.
	ErrWrongEndpoint = errors.New("micropub: signed in to a different endpoint than the site's Micropub settings name")
	// ErrNotLinked: the post is made but the entry is not linked yet. Posted.URL carries the post's address; the shell
	// keeps it and passes it back as PostInput.Remembered, so the retry writes only the link.
	ErrNotLinked = errors.New("micropub: the post is made but the entry is not linked yet")
)

// Preview is the suggested post for an entry.
type Preview struct {
	Text string `json:"text"` // the collection's text filled in for the entry
	Link string `json:"link"` // the entry's address on the site
	// Title is sent as the post's name when the collection asks for it; Tags as categories when it asks.
	Title    string            `json:"title"`
	Name     bool              `json:"name"`
	Tags     []string          `json:"tags,omitempty"`
	Images   []postmedia.Image `json:"images,omitempty"`
	Problems []string          `json:"problems,omitempty"` // per image: why it would be left out ("" = it goes)
}

// PostInput is what the user posts.
type PostInput struct {
	Text string
	// NoImages posts the text alone, without the body's images.
	NoImages bool
	// Remembered is the address of a post made earlier whose link did not save (ErrNotLinked). Post then writes the
	// link only and makes no second post.
	Remembered string
}

// Posted is a post the server made.
type Posted struct {
	URL string
	// LeftOut says which of the body's images the post went without; "" when none were left out.
	LeftOut string
}

type entry struct {
	settings *schema.Micropub
	coll     schema.MicropubCollection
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
	if sc.Micropub == nil {
		return entry{}, ErrOff
	}
	c, ok := sc.Micropub.Collections[collection]
	if !ok || c.Post == schema.MicropubPostOff {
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
		return entry{}, fmt.Errorf("micropub: %s: %w", cp, repo.ErrNotFound)
	}
	doc, err := frontmatter.Parse(data)
	if err != nil {
		return entry{}, err
	}
	fields := doc.Fields()
	d := standardsite.PostFromEntry(content.Slug(cp), fields, string(doc.Body()), now)
	return entry{
		settings: sc.Micropub, coll: c, col: col, path: cp, data: data, doc: doc, fields: fields, d: d,
		link: sc.Micropub.URL + standardsite.ExpandPath(c.URL, content.Slug(cp), d.Published),
	}, nil
}

// Suggest previews the post for a published entry.
func Suggest(snap content.Snapshot, collection, p string, now time.Time) (Preview, error) {
	ent, err := load(snap, collection, p, now)
	if err != nil {
		return Preview{}, err
	}
	imgs := postmedia.Images(ent.doc.Body())
	var problems []string
	for _, im := range imgs {
		problem := ""
		if photoURL(ent.settings.URL, ent.link, im.Src) == "" {
			problem = path.Base(im.Src) + " has no public address and will be left out"
		}
		problems = append(problems, problem)
	}
	pv := Preview{
		Text:     fediverse.BuildText(ent.coll.Template, textFields(ent.col, ent.fields, ent.d, ent.link), 0, 0),
		Link:     ent.link,
		Title:    ent.d.Title,
		Name:     ent.coll.Title,
		Images:   imgs,
		Problems: problems,
	}
	if ent.coll.Tags {
		pv.Tags = ent.d.Tags
	}
	return pv, nil
}

// Post creates the entry's Micropub post and writes its address into the entry as one publish-branch commit. If the
// post is made and the link cannot be written, Post returns ErrNotLinked with the post's address; see PostInput.Remembered.
func Post(ctx context.Context, t Target, snap content.Snapshot, collection, p string, in PostInput, author repo.Signature, now time.Time) (Posted, error) {
	ent, out, err := send(ctx, t, snap, collection, p, in, now)
	if err != nil {
		return Posted{}, err
	}
	key := ent.settings.Key
	if err := ent.doc.Set(key, map[string]any{"url": out.URL}); err != nil {
		return out, ErrReadOnly
	}
	if _, err := t.Site.CommitPublished(ctx, plumbing.NewHash(snap.Rev),
		[]repo.Change{{Path: ent.path, Content: ent.doc.Bytes()}},
		"Link the entry to its Micropub post", author); err != nil {
		return out, fmt.Errorf("%w (%s): %v", ErrNotLinked, out.URL, err)
	}
	return out, nil
}

// Send makes the post and does not link the entry to it: the Outbox saves the links of many posts together (ADR 0253).
// An error that is a posterr.MaybeSent may have made the post.
func Send(ctx context.Context, t Target, snap content.Snapshot, collection, p string, in PostInput, now time.Time) (Posted, error) {
	_, out, err := send(ctx, t, snap, collection, p, in, now)
	return out, err
}

func send(ctx context.Context, t Target, snap content.Snapshot, collection, p string, in PostInput, now time.Time) (entry, Posted, error) {
	ent, err := load(snap, collection, p, now)
	if err != nil {
		return entry{}, Posted{}, err
	}
	if snap.Touched(ent.path) {
		return entry{}, Posted{}, ErrDraft
	}
	key := ent.settings.Key
	if l := content.LinkField(ent.fields, key, "url"); l != "" {
		return entry{}, Posted{}, ErrAlreadyPosted
	}
	// The reference must be writable before the post exists: a post nothing points to is a mess.
	probe, err := frontmatter.Parse(ent.data)
	if err == nil {
		err = probe.Set(key, map[string]any{"url": ""})
	}
	if err != nil {
		return entry{}, Posted{}, ErrReadOnly
	}
	if t.Client == nil {
		return entry{}, Posted{}, ErrSignedOut
	}
	if t.Client.Endpoint() != ent.settings.Endpoint {
		return entry{}, Posted{}, ErrWrongEndpoint
	}

	var out Posted
	if in.Remembered != "" {
		out.URL = in.Remembered // the server has the post already; only its link is missing
	} else {
		text := strings.TrimSpace(in.Text)
		if !utf8.ValidString(text) {
			return entry{}, Posted{}, errors.New("the post is not valid text")
		}
		post := Entry{Content: text}
		if ent.coll.Title {
			post.Name = ent.d.Title
		}
		if ent.coll.Tags {
			post.Categories = ent.d.Tags
		}
		if !in.NoImages {
			var skipped []string
			for _, im := range postmedia.Images(ent.doc.Body()) {
				u := photoURL(ent.settings.URL, ent.link, im.Src)
				if u == "" {
					skipped = append(skipped, path.Base(im.Src))
					continue
				}
				post.Photos = append(post.Photos, Photo{URL: u, Alt: im.Alt})
			}
			out.LeftOut = postmedia.LeftOut(skipped)
		}
		// Pictures can go without text.
		if text == "" && len(post.Photos) == 0 {
			return entry{}, Posted{}, errors.New("write something to post")
		}
		loc, err := t.Client.Create(ctx, post)
		if err != nil {
			if errors.Is(err, ErrNoLocation) {
				return entry{}, Posted{}, &posterr.MaybeSent{Err: fmt.Errorf("micropub: posted, but %w", err)}
			}
			return entry{}, Posted{}, fmt.Errorf("micropub: post: %w", posterr.Making(err))
		}
		out.URL = loc
	}
	return ent, out, nil
}

// photoURL is the address the server fetches an image from: an absolute address as it is, a site-root path on the
// deployed site, or a path relative to the entry. "" when the image has no public address.
func photoURL(siteURL, entryURL, src string) string {
	if strings.HasPrefix(src, "http://") || strings.HasPrefix(src, "https://") {
		return src
	}
	if postmedia.Remote(src) || siteURL == "" {
		return ""
	}
	if strings.HasPrefix(src, "/") {
		p := strings.TrimPrefix(path.Clean(src), "/")
		for _, pre := range []string{"static/", "public/"} {
			p = strings.TrimPrefix(p, pre)
		}
		return strings.TrimRight(siteURL, "/") + "/" + p
	}
	base, err := url.Parse(entryURL)
	if err != nil || !base.IsAbs() {
		return ""
	}
	ref, err := url.Parse(src)
	if err != nil {
		return ""
	}
	return base.ResolveReference(ref).String()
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
