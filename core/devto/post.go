package devto

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"time"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/frontmatter"
	"github.com/Omasiv/app/core/longform"
	"github.com/Omasiv/app/core/posterr"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/standardsite"
	"github.com/go-git/go-git/v5/plumbing"
)

var (
	// ErrCollectionOff: the collection does not post to dev.to.
	ErrCollectionOff = errors.New("devto: this collection does not post to dev.to")
	// ErrAlreadyPosted: the entry already has its dev.to article.
	ErrAlreadyPosted = errors.New("devto: this entry is already posted to dev.to")
	// ErrSignedOut: the shell has no client for the account the settings name.
	ErrSignedOut = errors.New("devto: sign in to dev.to first")
	// ErrWrongAccount: the key belongs to another dev.to account than the settings name.
	ErrWrongAccount = errors.New("devto: signed in to a different account than the site's dev.to settings name")
	// ErrDraft: the entry has a draft; it is not published yet.
	ErrDraft = errors.New("devto: the entry has a draft; publish or discard it first")
	// ErrReadOnly: the entry's frontmatter is JSON, which can't hold the link to its article.
	ErrReadOnly = errors.New("devto: this entry's frontmatter is JSON, which can't hold the link to its article")
	// ErrNotLinked: the article is made but the entry is not linked yet. Posted carries the article's address and ID;
	// the shell keeps them and passes them back as PostInput.Remembered, so the retry writes only the link.
	ErrNotLinked = errors.New("devto: the article is made but the entry is not linked yet")
)

// Preview is the article an entry would post.
type Preview struct {
	Title        string   `json:"title"`
	Markdown     string   `json:"markdown"`     // the body, with links and images made absolute
	CanonicalURL string   `json:"canonicalUrl"` // the entry's address on the site
	Tags         []string `json:"tags,omitempty"`
	Cover        string   `json:"cover,omitempty"`
	Publish      bool     `json:"publish"` // false: saved as a draft on dev.to
	// Warnings name what dev.to will probably not render (site shortcodes).
	Warnings []string `json:"warnings,omitempty"`
}

// PostInput is what the shell passes to Post. Remembered is the article made by an earlier attempt whose link did not
// save (ErrNotLinked); Post then writes the link only and creates nothing.
type PostInput struct {
	Remembered Posted
}

// Posted is an article dev.to made.
type Posted struct {
	URL string
	ID  int64
}

type entry struct {
	settings *schema.Devto
	coll     schema.DevtoCollection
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
	if sc.Devto == nil {
		return entry{}, ErrOff
	}
	c, ok := sc.Devto.Collections[collection]
	if !ok || c.Post == schema.DevtoPostOff {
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
		return entry{}, fmt.Errorf("devto: %s: %w", cp, repo.ErrNotFound)
	}
	doc, err := frontmatter.Parse(data)
	if err != nil {
		return entry{}, err
	}
	fields := doc.Fields()
	d := standardsite.DocumentFromEntry(content.Slug(cp), fields, string(doc.Body()), now, "")
	return entry{
		settings: sc.Devto, coll: c, col: col, path: cp, data: data, doc: doc, fields: fields, d: d,
		link: sc.Devto.URL + standardsite.ExpandPath(c.URL, content.Slug(cp), d.Published),
	}, nil
}

// article prepares the entry's article: the title, the body with absolute links, the tags and the cover as the
// collection asks.
func (e entry) article() (longform.Article, error) {
	var tags []string
	if e.coll.Tags {
		tags = CleanTags(e.d.Tags)
	}
	coverPath := ""
	if e.coll.Cover {
		coverPath = entryCover(e.col, e.fields)
	}
	return longform.Prepare(e.d.Title, string(e.doc.Body()), tags, coverPath,
		longform.Options{SiteURL: e.settings.URL, EntryURL: e.link})
}

// Suggest previews the article for a published entry.
func Suggest(snap content.Snapshot, collection, p string, now time.Time) (Preview, error) {
	ent, err := load(snap, collection, p, now)
	if err != nil {
		return Preview{}, err
	}
	art, err := ent.article()
	if err != nil {
		return Preview{}, err
	}
	return Preview{
		Title:        art.Title,
		Markdown:     art.Markdown,
		CanonicalURL: art.CanonicalURL,
		Tags:         art.Tags,
		Cover:        art.Cover,
		Publish:      ent.coll.Publish,
		Warnings:     art.Warnings,
	}, nil
}

// Post creates the entry's dev.to article and writes its address and ID into the entry as one publish-branch commit.
// If the article is made and the link cannot be written, Post returns ErrNotLinked with the article; see
// PostInput.Remembered.
func Post(ctx context.Context, t Target, snap content.Snapshot, collection, p string, in PostInput, author repo.Signature, now time.Time) (Posted, error) {
	ent, out, err := send(ctx, t, snap, collection, p, in, now)
	if err != nil {
		return Posted{}, err
	}
	key := ent.settings.Key
	if err := ent.doc.Set(key, map[string]any{"url": out.URL, "id": out.ID}); err != nil {
		return out, ErrReadOnly
	}
	if _, err := t.Site.CommitPublished(ctx, plumbing.NewHash(snap.Rev),
		[]repo.Change{{Path: ent.path, Content: ent.doc.Bytes()}},
		"Link the entry to its dev.to article", author); err != nil {
		return out, fmt.Errorf("%w (%s): %v", ErrNotLinked, out.URL, err)
	}
	return out, nil
}

// Find looks for the entry's article on dev.to, by its canonical address, so that one an earlier try or another device
// made is not made again (ADR 0253). A nil result is none found.
func Find(ctx context.Context, t Target, snap content.Snapshot, collection, p string, now time.Time) (*Posted, error) {
	ent, err := load(snap, collection, p, now)
	if err != nil {
		return nil, err
	}
	if t.Client == nil {
		return nil, ErrSignedOut
	}
	art, err := ent.article()
	if err != nil {
		return nil, err
	}
	made, ok, err := t.Client.Find(ctx, art.CanonicalURL)
	if err != nil || !ok {
		return nil, err
	}
	return &Posted{URL: made.URL, ID: made.ID}, nil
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
	if content.LinkField(ent.fields, key, "url") != "" {
		return entry{}, Posted{}, ErrAlreadyPosted
	}
	probe, err := frontmatter.Parse(ent.data)
	if err == nil {
		err = probe.Set(key, map[string]any{"url": "", "id": ""})
	}
	if err != nil {
		return entry{}, Posted{}, ErrReadOnly
	}

	var out Posted
	if in.Remembered.URL != "" {
		out = in.Remembered // dev.to has the article; only its link is missing
	} else {
		if t.Client == nil {
			return entry{}, Posted{}, ErrSignedOut
		}
		me, err := t.Client.Me(ctx)
		if err != nil {
			return entry{}, Posted{}, fmt.Errorf("devto: check the account: %w", err)
		}
		if !strings.EqualFold(me, ent.settings.Account) {
			return entry{}, Posted{}, ErrWrongAccount
		}
		art, err := ent.article()
		if err != nil {
			return entry{}, Posted{}, err
		}
		made, err := t.Client.Create(ctx, art, ent.coll.Publish)
		if err != nil {
			if errors.Is(err, ErrNoURL) {
				return entry{}, Posted{}, &posterr.MaybeSent{Err: fmt.Errorf("devto: posted, but %w", err)}
			}
			return entry{}, Posted{}, fmt.Errorf("devto: post: %w", posterr.Making(err))
		}
		out = Posted{URL: made.URL, ID: made.ID}
	}
	return ent, out, nil
}

// entryCover is the entry's first image field with a value, as a path on the site.
func entryCover(c schema.Collection, fields map[string]any) string {
	for _, f := range c.Fields {
		if f.Type != schema.Image {
			continue
		}
		v, _ := fields[f.Name].(string)
		if v = strings.TrimSpace(v); v != "" {
			if !strings.Contains(v, ":") && !strings.HasPrefix(v, "/") {
				v = "/" + v // a path in the site, not relative to the entry
			}
			return v
		}
	}
	return ""
}
