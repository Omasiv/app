package api

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"strconv"
	"strings"

	"github.com/webxsid/pressroom/core/devto"
	"github.com/webxsid/pressroom/core/frontmatter"
	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/longform"
	"github.com/webxsid/pressroom/core/schema"
)

// ErrDevtoAlreadyPosted: the entry already has its dev.to article.
var ErrDevtoAlreadyPosted = errors.New("this entry is already posted to dev.to")

// DevtoPreview is the article an entry would post.
type DevtoPreview struct {
	Title        string   `json:"title"`
	Markdown     string   `json:"markdown"`     // the body, with links and images made absolute
	CanonicalURL string   `json:"canonicalUrl"` // the entry's address on the site
	Tags         []string `json:"tags,omitempty"`
	Cover        string   `json:"cover,omitempty"`
	Publish      bool     `json:"publish"` // false: saved as a draft on dev.to
	// Warnings name what dev.to will probably not render (site shortcodes).
	Warnings []string `json:"warnings,omitempty"`
}

// DevtoPost is an article dev.to made.
type DevtoPost struct {
	URL string `json:"url"`
	ID  int64  `json:"id"`
}

type devtoEntry struct {
	settings *schema.Devto
	coll     schema.DevtoCollection
	path     string
	data     []byte
	link     string
	article  longform.Article
	readOnly bool
}

// A dev.to article in progress: the address and ID dev.to gave a new article,
// kept on this device (in the same file as the fediverse's pending posts)
// until the entry has its link. A retry then writes only the link.
func devtoPendingID(siteID, path string) string { return "devto\x00" + siteID + "\x00" + path }

func (s *Service) devtoPending(siteID, path string) (string, int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p := s.fediversePending[devtoPendingID(siteID, path)]
	if p.Post == nil {
		return "", 0
	}
	id, _ := strconv.ParseInt(p.Post.ID, 10, 64)
	return p.Post.URL, id
}

// setDevtoPending saves (or, with "", drops) the address of an article dev.to has.
func (s *Service) setDevtoPending(siteID, path, url string, id int64) error {
	k := devtoPendingID(siteID, path)
	if url == "" {
		return s.setPendingID(k, nil)
	}
	return s.setPendingID(k, &fediversePending{
		Post: &FediversePost{URL: url, ID: strconv.FormatInt(id, 10)},
	})
}

// loadDevtoEntry reads a published entry and prepares its article. forPost
// also refuses an entry with a draft: it is not published yet.
func (s *Service) loadDevtoEntry(
	site fs.FS,
	repo *gitsync.Repo,
	ref EntryRef,
	forPost bool,
) (*devtoEntry, error) {
	sc, coll, p, err := entryContext(site, ref)
	if err != nil {
		return nil, err
	}
	d := sc.Devto
	if d == nil {
		return nil, ErrDevtoOff
	}
	c, ok := d.Collections[ref.Collection]
	if !ok || !postsOn(c.Post) {
		return nil, ErrDevtoCollectionOff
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
	entryURL := d.URL + schema.EntryURLPath(
		c.URL,
		slug,
		when.Format("2006"),
		when.Format("01"),
		when.Format("02"),
	)
	var tags []string
	if c.Tags {
		tags = devto.CleanTags(stringList(fields["tags"]))
	}
	cover := ""
	if c.Cover {
		cover = devtoCover(coll, fields)
	}
	art, err := longform.Prepare(title, string(doc.Body()), tags, cover,
		longform.Options{SiteURL: d.URL, EntryURL: entryURL})
	if err != nil {
		return nil, err
	}
	e := &devtoEntry{
		settings: d, coll: c, path: p, data: data,
		link:    readMicropubLink(fields, d.Key),
		article: art,
	}
	e.readOnly = doc.Set(d.Key, map[string]any{"url": ""}) != nil // in memory only
	return e, nil
}

// devtoCover is the entry's first image field with a value, as a path on the site.
func devtoCover(c schema.Collection, fields map[string]any) string {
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

// PreviewDevtoArticle prepares the article a published entry would post.
func (s *Service) PreviewDevtoArticle(
	_ context.Context,
	siteID string,
	ref EntryRef,
) (DevtoPreview, error) {
	var out DevtoPreview
	err := s.withSiteRepo(
		siteID,
		"preview dev.to article",
		func(repo *gitsync.Repo, _ string, site fs.FS) error {
			e, err := s.loadDevtoEntry(site, repo, ref, false)
			if err != nil {
				return err
			}
			out = DevtoPreview{
				Title:        e.article.Title,
				Markdown:     e.article.Markdown,
				CanonicalURL: e.article.CanonicalURL,
				Tags:         e.article.Tags,
				Cover:        e.article.Cover,
				Publish:      e.coll.Publish,
				Warnings:     e.article.Warnings,
			}
			return nil
		},
	)
	return out, err
}

// PostEntryToDevto posts a published entry to dev.to and saves the link to the
// article in the entry. dev.to has no way to tell it an article was made
// already, so the address it returns is remembered before the link is written;
// a retry after a failed write posts nothing.
func (s *Service) PostEntryToDevto(
	ctx context.Context,
	siteID string,
	ref EntryRef,
) (DevtoPost, error) {
	release, cerr := s.claimFor(ctx, siteID, ref, "devto")
	if cerr != nil {
		return DevtoPost{}, cerr
	}
	defer release()
	author, ok := s.siteAuthor(siteID)
	if !ok {
		return DevtoPost{}, ErrNotFound
	}
	var out DevtoPost
	err := s.withSiteRepo(
		siteID,
		"post to dev.to",
		func(repo *gitsync.Repo, mainRev string, site fs.FS) error {
			e, err := s.loadDevtoEntry(site, repo, ref, true)
			if err != nil {
				return err
			}
			if e.link != "" {
				_ = s.setDevtoPending(siteID, e.path, "", 0)
				return ErrDevtoAlreadyPosted
			}
			if e.readOnly {
				return errors.New(
					"this entry's frontmatter can't be edited (it is JSON), so a link to the article could not be saved; nothing was posted",
				)
			}
			if url, id := s.devtoPending(siteID, e.path); url != "" {
				out = DevtoPost{
					URL: url,
					ID:  id,
				} // dev.to has the article; only its link is missing
			} else {
				c, acct, err := s.devtoClient(e.settings.Account)
				if err != nil {
					return err
				}
				made, err := c.Create(ctx, e.article, e.coll.Publish)
				if err != nil {
					if errors.Is(err, devto.ErrNoURL) {
						return fmt.Errorf("posted, but %w", err)
					}
					return fmt.Errorf("post to dev.to: %w", s.devtoUnauthorized(acct, err))
				}
				out = DevtoPost{URL: made.URL, ID: made.ID}
				if err := s.setDevtoPending(siteID, e.path, out.URL, out.ID); err != nil {
					return fmt.Errorf("posted (%s), but the app could not remember it: %w", out.URL, err)
				}
			}
			// The article stands even if the link cannot be written: it is remembered, and saving again writes only the link.
			doc, err := frontmatter.Parse(e.data)
			if err != nil {
				return err
			}
			if err := doc.Set(e.settings.Key, map[string]any{"url": out.URL, "id": out.ID}); err != nil {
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
				Message: "Post " + e.path + " to dev.to",
				Author:  author,
			}); err != nil {
				return fmt.Errorf(
					"posted (%s), but the entry could not be updated: %w",
					out.URL,
					authErr(err),
				)
			}
			return s.setDevtoPending(siteID, e.path, "", 0)
		},
	)
	if err != nil {
		return DevtoPost{}, err
	}
	return out, nil
}
