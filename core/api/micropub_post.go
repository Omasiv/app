package api

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"
	"unicode/utf8"

	"github.com/webxsid/pressroom/core/fediverse"
	"github.com/webxsid/pressroom/core/frontmatter"
	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/micropub"
	"github.com/webxsid/pressroom/core/schema"
)

// ErrMicropubAlreadyPosted: the entry already has its Micropub post.
var ErrMicropubAlreadyPosted = errors.New("this entry is already posted to Micropub")

// MicropubPreview is the suggested post for an entry.
type MicropubPreview struct {
	Text  string `json:"text"`  // the collection's text filled in for the entry
	Link  string `json:"link"`  // the entry's address on the site
	Title string `json:"title"` // sent as the post's name when the collection asks for it
	// Name and Tags say what else will be sent: the title as the post's name, the tags as categories.
	Name  bool     `json:"name"`
	Tags  []string `json:"tags,omitempty"`
	Limit int      `json:"limit"` // 0: the server sets none
	// Images are the body's images, sent by address for the server to fetch.
	Images []PostImage `json:"images,omitempty"`
}

// MicropubPostInput is what the user posts.
type MicropubPostInput struct {
	Text string `json:"text"`
	// NoImages posts the text alone, without the body's images.
	NoImages bool `json:"noImages,omitempty"`
}

// MicropubPost is a post the server made.
type MicropubPost struct {
	URL string `json:"url"`
}

type micropubEntry struct {
	settings *schema.Micropub
	coll     schema.MicropubCollection
	path     string
	data     []byte
	fields   map[string]any
	link     string
	title    string
	tags     []string
	preview  MicropubPreview
	readOnly bool
}

// A Micropub post in progress: the address the server gave a new post, kept on
// this device (in the same file as the fediverse's pending posts) until the
// entry has its link. A retry then writes only the link and never posts again.
func micropubPendingID(
	siteID, path string,
) string {
	return "micropub\x00" + siteID + "\x00" + path
}

func (s *Service) micropubPendingURL(siteID, path string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	p := s.fediversePending[micropubPendingID(siteID, path)]
	if p.Post == nil {
		return ""
	}
	return p.Post.URL
}

// setMicropubPending saves (or, with "", drops) the address of a post the server has.
func (s *Service) setMicropubPending(siteID, path, url string) error {
	id := micropubPendingID(siteID, path)
	if url == "" {
		return s.setPendingID(id, nil)
	}
	return s.setPendingID(id, &fediversePending{Post: &FediversePost{URL: url}})
}

func readMicropubLink(f map[string]any, key string) string {
	m, _ := f[key].(map[string]any)
	u, _ := m["url"].(string)
	return u
}

// loadMicropubEntry reads a published entry for posting. forPost also refuses
// an entry with a draft: it is not published yet.
func (s *Service) loadMicropubEntry(
	site fs.FS,
	repo *gitsync.Repo,
	ref EntryRef,
	forPost bool,
) (*micropubEntry, error) {
	sc, _, p, err := entryContext(site, ref)
	if err != nil {
		return nil, err
	}
	m := sc.Micropub
	if m == nil {
		return nil, ErrMicropubOff
	}
	c, ok := m.Collections[ref.Collection]
	if !ok || !postsOn(c.Post) {
		return nil, ErrMicropubCollectionOff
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
		return nil, fmt.Errorf("entry %s: %w", p, ErrNotFound)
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
	link := m.URL + schema.EntryURLPath(
		c.URL,
		slug,
		when.Format("2006"),
		when.Format("01"),
		when.Format("02"),
	)
	e := &micropubEntry{
		settings: m, coll: c, path: p, data: data, fields: fields,
		link:  readMicropubLink(fields, m.Key),
		title: title,
		tags:  stringList(fields["tags"]),
	}
	e.readOnly = doc.Set(m.Key, map[string]any{"url": ""}) != nil // in memory only
	e.preview = MicropubPreview{
		Link:  link,
		Title: title,
		Name:  c.Title,
		Text: fediverse.BuildText(
			c.Template,
			postFields(
				fields,
				data,
				title,
				link,
				firstText(fields, "description", "summary", "excerpt", "subtitle"),
				when,
				dated,
			),
			0,
			0,
		),
	}
	if c.Tags {
		e.preview.Tags = e.tags
	}
	for _, im := range postImages(data) {
		u := photoURL(m.URL, link, im.Src)
		pi := PostImage{Src: im.Src, Alt: im.Alt}
		if u == "" {
			pi.Problem = path.Base(im.Src) + " has no public address and will be left out"
		}
		e.preview.Images = append(e.preview.Images, pi)
	}
	return e, nil
}

// PreviewMicropubPost suggests a post for a published entry.
func (s *Service) PreviewMicropubPost(
	_ context.Context,
	siteID string,
	ref EntryRef,
) (MicropubPreview, error) {
	var out MicropubPreview
	err := s.withSiteRepo(
		siteID,
		"preview Micropub post",
		func(repo *gitsync.Repo, _ string, site fs.FS) error {
			e, err := s.loadMicropubEntry(site, repo, ref, false)
			if err != nil {
				return err
			}
			out = e.preview
			return nil
		},
	)
	return out, err
}

// PostEntryToMicropub posts a published entry and saves the link to the post in
// the entry. The server has no way to tell it a post was made already, so the
// address it returns is remembered before the link is written; a retry after a
// failed write posts nothing.
func (s *Service) PostEntryToMicropub(
	ctx context.Context,
	siteID string,
	ref EntryRef,
	in MicropubPostInput,
) (MicropubPost, error) {
	release, cerr := s.claimFor(ctx, siteID, ref, "micropub")
	if cerr != nil {
		return MicropubPost{}, cerr
	}
	defer release()
	author, ok := s.siteAuthor(siteID)
	if !ok {
		return MicropubPost{}, ErrNotFound
	}
	text := strings.TrimSpace(in.Text)
	var out MicropubPost
	err := s.withSiteRepo(
		siteID,
		"post to Micropub",
		func(repo *gitsync.Repo, mainRev string, site fs.FS) error {
			e, err := s.loadMicropubEntry(site, repo, ref, true)
			if err != nil {
				return err
			}
			if e.link != "" {
				_ = s.setMicropubPending(siteID, e.path, "")
				return ErrMicropubAlreadyPosted
			}
			if e.readOnly {
				return errors.New(
					"this entry's frontmatter can't be edited (it is JSON), so a link to the post could not be saved; nothing was posted",
				)
			}
			if loc := s.micropubPendingURL(siteID, e.path); loc != "" {
				out.URL = loc // the server has the post already; only its link is missing
			} else {
				switch {
				case text == "":
					return errors.New("write something to post")
				case !utf8.ValidString(text):
					return errors.New("the post is not valid text")
				}
				_, c, err := s.micropubClient(e.settings.Endpoint)
				if err != nil {
					return err
				}
				entry := micropub.Entry{Content: text}
				if e.coll.Title {
					entry.Name = e.title
				}
				if e.coll.Tags {
					entry.Categories = e.tags
				}
				if !in.NoImages {
					for _, im := range postImages(e.data) {
						if u := photoURL(e.settings.URL, e.preview.Link, im.Src); u != "" {
							entry.Photos = append(entry.Photos, micropub.Photo{URL: u, Alt: im.Alt})
						}
					}
				}
				loc, err := c.Create(ctx, entry)
				if err != nil {
					if errors.Is(err, micropub.ErrNoLocation) {
						return fmt.Errorf("posted, but %w", err)
					}
					return fmt.Errorf(
						"post to Micropub: %w",
						s.micropubUnauthorized(e.settings.Endpoint, err),
					)
				}
				out.URL = loc
				if err := s.setMicropubPending(siteID, e.path, loc); err != nil {
					return fmt.Errorf("posted (%s), but the app could not remember it: %w", loc, err)
				}
			}
			// The post stands even if the link cannot be written: it is remembered, and saving again writes only the link.
			doc, err := frontmatter.Parse(e.data)
			if err != nil {
				return err
			}
			if err := doc.Set(e.settings.Key, map[string]any{"url": out.URL}); err != nil {
				return fmt.Errorf(
					"posted (%s), but the entry could not be updated: %w",
					out.URL,
					err,
				)
			}
			if _, err := repo.CommitToMain(ctx, gitsync.Change{
				Quiet:   true,
				Base:    mainRev,
				Files:   map[string][]byte{e.path: doc.Bytes()},
				Message: "Post " + e.path + " to Micropub",
				Author:  author,
			}); err != nil {
				return fmt.Errorf(
					"posted (%s), but the entry could not be updated: %w",
					out.URL,
					authErr(err),
				)
			}
			return s.setMicropubPending(siteID, e.path, "")
		},
	)
	if err != nil {
		return MicropubPost{}, err
	}
	return out, nil
}
