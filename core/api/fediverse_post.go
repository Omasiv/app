package api

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/webxsid/pressroom/core/fediverse"
	"github.com/webxsid/pressroom/core/frontmatter"
	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/schema"
)

// Posting a published entry to the fediverse and reading its replies (ADR
// 0054). The post is its own step after Publish: it never fails a publish, and
// the link to the post is written back to the entry as a follow-up commit.

var (
	// ErrFediverseAlreadyPosted: the entry already has a post.
	ErrFediverseAlreadyPosted = errors.New("this entry is already posted to the fediverse")
	// ErrFediverseCollectionOff: the entry's collection does not post.
	ErrFediverseCollectionOff = errors.New("this collection does not post to the fediverse")
)

const (
	defaultFediverseLimit    = 500
	defaultFediverseURLChars = 23
)

// FediversePreview is the suggested post for an entry.
type FediversePreview struct {
	Text       string `json:"text"`
	Visibility string `json:"visibility"`
	Link       string `json:"link"` // the entry's address on the site
	Limit      int    `json:"limit"`
	Used       int    `json:"used"` // characters the text counts as
	// Images are the body's images that go with the post.
	Images []PostImage `json:"images,omitempty"`
}

// FediversePostInput is what the user posts.
type FediversePostInput struct {
	Text       string `json:"text"`
	Visibility string `json:"visibility"` // "" = the collection's
	// NoImages posts the text alone, without the body's images.
	NoImages bool `json:"noImages,omitempty"`
}

// FediversePost is a post an entry has on the fediverse.
type FediversePost struct {
	URL      string `json:"url"`
	ID       string `json:"id"`
	Instance string `json:"instance"`
	// LeftOut names the body's images the post went without (missing, too large).
	LeftOut string `json:"leftOut,omitempty"`
}

// FediverseCounts are a post's reply, favourite and boost counts.
type FediverseCounts struct {
	Replies    int `json:"replies"`
	Favourites int `json:"favourites"`
	Boosts     int `json:"boosts"`
}

// FediverseReply is one reply. HTML is the server's markup: sanitize it before showing it.
type FediverseReply struct {
	ID         string    `json:"id"`
	URL        string    `json:"url"`
	AuthorAcct string    `json:"authorAcct"`
	AuthorName string    `json:"authorName"`
	Avatar     string    `json:"avatar"`
	HTML       string    `json:"html"`
	At         time.Time `json:"at"`
}

// EntryFediverse is an entry's fediverse state.
type EntryFediverse struct {
	// State: "off" (the site or collection does not post), "ready" (signed in, not posted yet),
	// "posted", or "signedout" (this device has no working sign-in for the account).
	State   string           `json:"state"`
	Post    *FediversePost   `json:"post,omitempty"`
	Counts  FediverseCounts  `json:"counts"`
	Replies []FediverseReply `json:"replies,omitempty"`
	// LinkPending: the post was made but its link is not on the entry yet; PostEntryToFediverse saves it without posting again.
	LinkPending bool `json:"linkPending,omitempty"`
	// Elsewhere: the post is on another server than this site's current account, so its replies are not asked for here.
	Elsewhere bool `json:"elsewhere,omitempty"`
	// Gone: the server no longer has the post (deleted, or not visible to this account).
	Gone bool `json:"gone,omitempty"`
	// Error: the server could not be reached; the rest is what is known.
	Error string `json:"error,omitempty"`
}

type fediverseEntry struct {
	settings *schema.Fediverse
	coll     schema.FediverseCollection
	path     string
	data     []byte
	fields   map[string]any
	link     FediversePost
	preview  FediversePreview
	template fediverse.TextFields
	lang     string
	// readOnly: the entry's frontmatter can't take the link (JSON), so it can't be posted.
	readOnly bool
}

func readFediverseLink(f map[string]any, key string) FediversePost {
	m, _ := f[key].(map[string]any)
	var l FediversePost
	l.URL, _ = m["url"].(string)
	l.ID, _ = m["id"].(string)
	l.Instance, _ = m["instance"].(string)
	return l
}

// loadFediverseEntry reads a published entry for posting. forPost also
// refuses an entry with a draft: it is not published yet.
func (s *Service) loadFediverseEntry(
	site fs.FS,
	repo *gitsync.Repo,
	ref EntryRef,
	forPost bool,
) (*fediverseEntry, error) {
	sc, _, p, err := entryContext(site, ref)
	if err != nil {
		return nil, err
	}
	f := sc.Fediverse
	if f == nil {
		return nil, ErrFediverseOff
	}
	c, ok := f.Collections[ref.Collection]
	if !ok || !postsOn(c.Post) {
		return nil, ErrFediverseCollectionOff
	}
	if forPost {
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
		if forPost {
			return nil, fmt.Errorf("entry %s: %w", p, ErrNotFound)
		}
		// Not published yet: its state is still known (it can be posted once published).
		return &fediverseEntry{settings: f, coll: c, path: p}, nil
	}
	doc, err := frontmatter.Parse(data)
	if err != nil {
		return nil, err
	}
	fields := doc.Fields()
	slug := entrySlug(p)
	when, dated := entryTime(fields)
	if !dated {
		when = s.now()
	}
	title := firstText(fields, "title", "name", "heading")
	if title == "" {
		title = slug
	}
	link := f.URL + schema.EntryURLPath(
		c.URL,
		slug,
		when.Format("2006"),
		when.Format("01"),
		when.Format("02"),
	)
	e := &fediverseEntry{
		settings: f,
		coll:     c,
		path:     p,
		data:     data,
		fields:   fields,
		link:     readFediverseLink(fields, f.Key),
	}
	e.readOnly = doc.Set(
		f.Key,
		map[string]any{"url": "", "id": "", "instance": ""},
	) != nil // in memory only
	e.template = postFields(
		fields,
		data,
		title,
		link,
		firstText(fields, "description", "summary", "excerpt", "subtitle"),
		when,
		dated,
	)
	for _, k := range []string{"lang", "language"} {
		if v, _ := fields[k].(string); v != "" {
			e.lang = v
			break
		}
	}
	e.preview = FediversePreview{
		Visibility: c.Visibility,
		Link:       link,
		Images:     imagePreviews(site, p, data, maxFediverseImage),
	}
	return e, nil
}

// PreviewFediversePost suggests a post for a published entry. The limit is the
// server's when the account is signed in on this device, else Mastodon's usual.
func (s *Service) PreviewFediversePost(
	ctx context.Context,
	siteID string,
	ref EntryRef,
) (FediversePreview, error) {
	var e *fediverseEntry
	err := s.withSiteRepo(
		siteID,
		"preview fediverse post",
		func(repo *gitsync.Repo, _ string, site fs.FS) error {
			var err error
			e, err = s.loadFediverseEntry(site, repo, ref, false)
			return err
		},
	)
	if err != nil {
		return FediversePreview{}, err
	}
	if e.data == nil {
		return FediversePreview{}, fmt.Errorf("entry %s: %w", e.path, ErrNotFound)
	}
	limit, urlChars := defaultFediverseLimit, defaultFediverseURLChars
	if _, p, err := s.fediverseProvider(e.settings.Acct); err == nil {
		if info, err := p.Instance(ctx); err == nil {
			limit, urlChars = info.MaxChars, info.URLChars
		}
	}
	out := e.preview
	out.Text = fediverse.BuildText(e.coll.Template, e.template, limit, urlChars)
	out.Limit, out.Used = limit, fediverse.CountChars(out.Text, urlChars)
	return out, nil
}

// PostEntryToFediverse posts a published entry as the site's account and
// commits the link to the post to the entry. A retry after a lost response
// returns the same post. If the commit fails the error names the post.
func (s *Service) PostEntryToFediverse(
	ctx context.Context,
	siteID string,
	ref EntryRef,
	in FediversePostInput,
) (FediversePost, error) {
	release, cerr := s.claimFor(ctx, siteID, ref, "fediverse")
	if cerr != nil {
		return FediversePost{}, cerr
	}
	defer release()
	author, ok := s.siteAuthor(siteID)
	if !ok {
		return FediversePost{}, ErrNotFound
	}
	text := strings.TrimSpace(in.Text)
	// Images are downloaded and uploaded before the site's lock is taken: on a slow network
	// that takes a while, and the entry stays readable meanwhile.
	var mediaIDs, skipped []string
	if !in.NoImages && text != "" {
		pics, sk, sc, err := s.entryPostImages(ctx, siteID, ref, maxFediverseImage)
		if err != nil {
			return FediversePost{}, err
		}
		skipped = sk
		if len(pics) > 0 && sc.Fediverse != nil {
			_, p, err := s.fediverseProvider(sc.Fediverse.Acct)
			if err != nil {
				return FediversePost{}, err
			}
			for _, im := range pics {
				id, err := p.UploadMedia(
					ctx,
					fediverse.Media{Data: im.Data, MIME: im.MIME, Alt: im.Alt},
				)
				if err != nil {
					return FediversePost{}, fmt.Errorf(
						"post to the fediverse: %w",
						s.fediverseUnauthorized(sc.Fediverse.Acct, err),
					)
				}
				mediaIDs = append(mediaIDs, id)
			}
		}
	}
	var out FediversePost
	err := s.withSiteRepo(
		siteID,
		"post to the fediverse",
		func(repo *gitsync.Repo, mainRev string, site fs.FS) error {
			e, err := s.loadFediverseEntry(site, repo, ref, true)
			if err != nil {
				return err
			}
			if e.link.URL != "" {
				_ = s.setPending(siteID, e.path, nil)
				return ErrFediverseAlreadyPosted
			}
			if e.readOnly {
				// Posting first and failing to save the link would leave a post nothing points to.
				return errors.New(
					"this entry's frontmatter can't be edited (it is JSON), so a link to the post could not be saved; nothing was posted",
				)
			}
			pend, err := s.pendingFor(siteID, e.path, false)
			if err != nil {
				return err
			}
			if pend.Post != nil {
				// The server has the post already; only its link is missing.
				out = *pend.Post
			} else {
				switch {
				case text == "":
					return errors.New("write something to post")
				case !utf8.ValidString(text):
					return errors.New("the post is not valid text")
				}
				vis := in.Visibility
				if vis == "" {
					vis = e.coll.Visibility
				}
				if vis != schema.VisibilityPublic && vis != schema.VisibilityUnlisted {
					return fmt.Errorf("the visibility must be %s or %s", schema.VisibilityPublic, schema.VisibilityUnlisted)
				}
				x, p, err := s.fediverseProvider(e.settings.Acct)
				if err != nil {
					return err
				}
				info, err := p.Instance(ctx)
				if err != nil {
					return s.fediverseUnauthorized(e.settings.Acct, err)
				}
				if used := fediverse.CountChars(text, info.URLChars); used > info.MaxChars {
					return fmt.Errorf("the post is too long: %d of %d characters", used, info.MaxChars)
				}
				// The key is saved before the request: a retry after a lost response reuses it, and removing the link later starts a new one.
				pend, err = s.pendingFor(siteID, e.path, true)
				if err != nil {
					return err
				}
				post, err := p.Post(ctx, fediverse.PostInput{Text: text, Visibility: vis, Language: e.lang, IdempotencyKey: pend.Key, MediaIDs: mediaIDs})
				if err != nil {
					return fmt.Errorf("post to the fediverse: %w", s.fediverseUnauthorized(e.settings.Acct, err))
				}
				out = FediversePost{URL: post.URL, ID: post.ID, Instance: x.Instance, LeftOut: leftOut(skipped)}
				pend.Post = &out
				if err := s.setPending(siteID, e.path, &pend); err != nil {
					return fmt.Errorf("posted (%s), but the app could not remember it: %w", out.URL, err)
				}
			}

			// The post stands even if the link cannot be written: it is remembered, and saving again writes only the link.
			doc, err := frontmatter.Parse(e.data)
			if err != nil {
				return err
			}
			if err := doc.Set(e.settings.Key, map[string]any{"url": out.URL, "id": out.ID, "instance": out.Instance}); err != nil {
				return fmt.Errorf(
					"posted (%s), but the entry could not be updated: %w",
					out.URL,
					err,
				)
			}
			if _, err := repo.CommitToMain(ctx, gitsync.Change{Quiet: true, Base: mainRev, Files: map[string][]byte{e.path: doc.Bytes()}, Message: "Post " + e.path + " to the fediverse", Author: author}); err != nil {
				return fmt.Errorf(
					"posted (%s), but the entry could not be updated: %w",
					out.URL,
					authErr(err),
				)
			}
			return s.setPending(siteID, e.path, nil)
		},
	)
	if err != nil {
		return FediversePost{}, err
	}
	return out, nil
}

// GetEntryFediverse reports an entry's fediverse state, asking the server for
// the post's replies and counts once it has one.
func (s *Service) GetEntryFediverse(
	ctx context.Context,
	siteID string,
	ref EntryRef,
) (EntryFediverse, error) {
	var e *fediverseEntry
	err := s.withSiteRepo(
		siteID,
		"fediverse state",
		func(repo *gitsync.Repo, _ string, site fs.FS) error {
			var err error
			e, err = s.loadFediverseEntry(site, repo, ref, false)
			return err
		},
	)
	if errors.Is(err, ErrFediverseOff) || errors.Is(err, ErrFediverseCollectionOff) {
		return EntryFediverse{State: "off"}, nil
	}
	if err != nil {
		return EntryFediverse{}, err
	}
	if e.readOnly && e.link.URL == "" {
		return EntryFediverse{State: "off"}, nil // JSON frontmatter can't take the link
	}
	out := EntryFediverse{State: "ready"}
	if e.link.URL != "" {
		l := e.link
		out.State, out.Post = "posted", &l
	} else if pend, _ := s.pendingFor(siteID, e.path, false); pend.Post != nil {
		l := *pend.Post
		out.State, out.Post, out.LinkPending = "posted", &l, true
	}
	x, p, err := s.fediverseProvider(e.settings.Acct)
	if err != nil {
		out.State = "signedout"
		return out, nil
	}
	if out.Post == nil {
		return out, nil
	}
	if out.Post.Instance != "" && out.Post.Instance != x.Instance {
		// A post ID only means something on its own server: asking the new one could show another post's replies.
		out.Elsewhere = true
		return out, nil
	}
	th, err := p.Replies(ctx, out.Post.ID)
	switch {
	case errors.Is(err, fediverse.ErrUnauthorized):
		_ = s.fediverseUnauthorized(e.settings.Acct, err)
		out.State = "signedout"
	case errors.Is(err, fediverse.ErrNotFound):
		out.Gone = true
	case err != nil:
		out.Error = err.Error()
	default:
		out.Counts = FediverseCounts{
			Replies:    th.ReplyCount,
			Favourites: th.Favourites,
			Boosts:     th.Boosts,
		}
		for _, r := range th.Replies {
			out.Replies = append(
				out.Replies,
				FediverseReply{
					ID:         r.ID,
					URL:        r.URL,
					AuthorAcct: r.AuthorAcct,
					AuthorName: r.AuthorName,
					Avatar:     r.Avatar,
					HTML:       r.HTML,
					At:         r.At,
				},
			)
		}
	}
	return out, nil
}
