package api

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"path"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/webxsid/pressroom/core/clip"
	"github.com/webxsid/pressroom/core/gitsync"
)

// savedDir holds one folder per saved item in the library: item.yml and copy.md.
const savedDir = "saved"

// Copy states of a saved item.
const (
	CopyFetched = "fetched"
	CopyPasted  = "pasted"
	CopyNone    = "none"
)

// Highlight is a passage kept from a saved item.
type Highlight struct {
	Text  string    `json:"text"  yaml:"text"`
	Added time.Time `json:"added" yaml:"added"`
	// Note is what the reader thought of it; "" = none.
	Note string `json:"note"  yaml:"note,omitempty"`
}

// QuoteInput is a passage to keep, with an optional note.
type QuoteInput struct {
	Text string `json:"text"`
	Note string `json:"note"`
}

// SavedItemSummary is a saved item without its copy.
type SavedItemSummary struct {
	ID         string    `json:"id"`
	URL        string    `json:"url"`
	Title      string    `json:"title"`
	Site       string    `json:"site"`
	Discussion string    `json:"discussion"` // Hacker News discussion; "" = none
	Note       string    `json:"note"`
	Saved      time.Time `json:"saved"`
	Copy       string    `json:"copy"` // CopyFetched, CopyPasted or CopyNone
	Highlights int       `json:"highlights"`
}

// SavedItem is a saved item with its copy and highlights.
type SavedItem struct {
	SavedItemSummary
	CopyError     string      `json:"copyError"` // why there is no copy
	CopyText      string      `json:"copyText"`
	HighlightList []Highlight `json:"highlightList"`
}

// SaveItemInput is a link to save.
type SaveItemInput struct {
	URL        string   `json:"url"`
	Note       string   `json:"note"`
	Highlights []string `json:"highlights"`
	// Quotes are highlights with notes; added after Highlights.
	Quotes []QuoteInput `json:"quotes"`
}

// SavedItemEdit changes a saved item; nil fields stay as they are. CopyText
// "" removes the copy; any other text is a pasted copy.
type SavedItemEdit struct {
	Note       *string      `json:"note"`
	Highlights *[]Highlight `json:"highlights"`
	CopyText   *string      `json:"copyText"`
}

// itemFile is item.yml.
type itemFile struct {
	URL        string      `yaml:"url"`
	Title      string      `yaml:"title"`
	Site       string      `yaml:"site"`
	Discussion string      `yaml:"discussion,omitempty"`
	Note       string      `yaml:"note,omitempty"`
	Saved      time.Time   `yaml:"saved"`
	Copy       string      `yaml:"copy"`
	CopyError  string      `yaml:"copyError,omitempty"`
	Highlights []Highlight `yaml:"highlights,omitempty"`
}

func itemPath(id string) string { return path.Join(savedDir, id, "item.yml") }
func copyPath(id string) string { return path.Join(savedDir, id, "copy.md") }

// grabbed is what the network gave for a link: resolved before taking the library lock.
type grabbed struct {
	url, title, site, discussion string
	copy, copyErr                string
	ok                           bool // copy fetched
}

// grab resolves Hacker News items and fetches the article's copy. A failed
// fetch is recorded, never returned: the link is saved anyway.
func (s *Service) grab(ctx context.Context, raw string) (grabbed, error) {
	raw = strings.TrimSpace(raw)
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return grabbed{}, fmt.Errorf("api: save: %q is not an http or https link", raw)
	}
	g := grabbed{url: u.String(), site: strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")}
	if id, ok := clip.HNItemID(g.url); ok {
		hn, err := clip.ResolveHN(ctx, s.httpc, s.hnBase, id)
		if err == nil {
			g.url, g.title, g.discussion = hn.URL, hn.Title, hn.Discussion
			if pu, err := url.Parse(hn.URL); err == nil {
				g.site = strings.TrimPrefix(strings.ToLower(pu.Hostname()), "www.")
			}
		}
		if g.discussion == "" && err == nil { // Ask HN: the discussion is the item
			return g, nil
		}
	}
	page, err := clip.Fetch(ctx, s.httpc, g.url)
	var art clip.Article
	if err == nil {
		art, err = clip.Extract(page)
	}
	if err != nil {
		g.copyErr = err.Error()
		return g, nil
	}
	g.copy, g.ok = art.Markdown, true
	if g.title == "" {
		g.title = art.Title
	}
	return g, nil
}

// readItems reads every item.yml at rev, keyed by ID.
func readItems(site fs.FS) (map[string]itemFile, error) {
	ents, err := fs.ReadDir(site, savedDir)
	if errors.Is(err, fs.ErrNotExist) {
		return map[string]itemFile{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("api: read saved items: %w", err)
	}
	items := map[string]itemFile{}
	for _, e := range ents {
		if !e.IsDir() {
			continue
		}
		b, err := fs.ReadFile(site, itemPath(e.Name()))
		if err != nil {
			continue // not an item folder
		}
		var it itemFile
		if err := yaml.Unmarshal(b, &it); err != nil {
			continue // a broken file must not hide the rest
		}
		items[e.Name()] = it
	}
	return items, nil
}

func summary(id string, it itemFile) SavedItemSummary {
	return SavedItemSummary{
		ID: id, URL: it.URL, Title: it.Title, Site: it.Site, Discussion: it.Discussion, Note: it.Note,
		Saved: it.Saved, Copy: it.Copy, Highlights: len(it.Highlights),
	}
}

func fullItem(id string, it itemFile, copyText string) SavedItem {
	hl := it.Highlights
	if hl == nil {
		hl = []Highlight{}
	}
	return SavedItem{
		SavedItemSummary: summary(id, it),
		CopyError:        it.CopyError,
		CopyText:         copyText,
		HighlightList:    hl,
	}
}

// newItemID is YYYYMMDD-<slug>-<4 hex>, the slug at most 48 characters.
func newItemID(title string, when time.Time) (string, error) {
	slug := slugify(title)
	if slug == "entry" {
		slug = "item"
	}
	if len(slug) > 48 {
		slug = strings.TrimRight(slug[:48], "-")
	}
	var b [2]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("api: item id: %w", err)
	}
	return when.UTC().Format("20060102") + "-" + slug + "-" + hex.EncodeToString(b[:]), nil
}

func (s *Service) libraryAuthor(lib *library) gitsync.Author {
	s.mu.Lock()
	defer s.mu.Unlock()
	var acc *Account
	if a, ok := s.accounts[lib.cfg.AccountID]; ok {
		acc = &a
	}
	return commitAuthor(acc, s.now())
}

// libraryWrite fetches the library, lets fn build a change from the latest
// tree, and commits it. fn returns nil files for "nothing to do".
func (s *Service) libraryWrite(
	ctx context.Context,
	fn func(site fs.FS, readCopy func(id string) string) (files map[string][]byte, msg string, err error),
) error {
	return s.withLibrary(func(lib *library) error {
		if err := s.fetchLibrary(ctx, lib); err != nil {
			return err
		}
		rev, err := lib.repo.MainRev()
		if err != nil {
			return fmt.Errorf("api: library: %w", err)
		}
		site, err := lib.repo.FS(rev)
		if err != nil {
			return fmt.Errorf("api: library: %w", err)
		}
		files, msg, err := fn(
			site,
			func(id string) string { return readCopy(ctx, lib.repo, rev, id) },
		)
		if err != nil || files == nil {
			return err
		}
		_, err = lib.repo.CommitToMain(
			ctx,
			gitsync.Change{Base: rev, Files: files, Message: msg, Author: s.libraryAuthor(lib)},
		)
		if err != nil {
			return fmt.Errorf("api: library: %w", authErr(err))
		}
		return nil
	})
}

func encodeItem(it itemFile) ([]byte, error) {
	b, err := yaml.Marshal(it)
	if err != nil {
		return nil, fmt.Errorf("api: encode item: %w", err)
	}
	return b, nil
}

// SaveItem saves a link in the library with a copy of its text when one can
// be fetched. A link already saved is updated instead: the new note (if any)
// replaces the old one and the highlights are added.
func (s *Service) SaveItem(ctx context.Context, in SaveItemInput) (SavedItem, error) {
	if st, _ := s.GetLibrary(); !st.Set {
		return SavedItem{}, ErrNoLibrary
	}
	g, err := s.grab(ctx, in.URL)
	if err != nil {
		return SavedItem{}, err
	}
	now := s.now().UTC()
	var out SavedItem
	err = s.libraryWrite(
		ctx,
		func(site fs.FS, readCopy func(string) string) (map[string][]byte, string, error) {
			items, err := readItems(site)
			if err != nil {
				return nil, "", err
			}
			id, it := "", itemFile{}
			for k, v := range items {
				if v.URL == g.url {
					id, it = k, v
					break
				}
			}
			files := map[string][]byte{}
			msg := "Update " + it.Title
			copyText := ""
			if id == "" {
				if id, err = newItemID(g.title, now); err != nil {
					return nil, "", err
				}
				title := g.title
				if title == "" {
					title = g.url
				}
				it = itemFile{
					URL:        g.url,
					Title:      title,
					Site:       g.site,
					Discussion: g.discussion,
					Saved:      now,
					Copy:       CopyNone,
					CopyError:  g.copyErr,
				}
				if g.ok {
					it.Copy, it.CopyError, copyText = CopyFetched, "", g.copy
					files[copyPath(id)] = []byte(g.copy)
				}
				msg = "Save " + title
			} else {
				copyText = readCopy(id)
			}
			if n := strings.TrimSpace(in.Note); n != "" {
				it.Note = n
			}
			for _, h := range in.Highlights {
				if h = strings.TrimSpace(h); h != "" {
					it.Highlights = append(it.Highlights, Highlight{Text: h, Added: now})
				}
			}
			for _, q := range in.Quotes {
				if t := strings.TrimSpace(q.Text); t != "" {
					it.Highlights = append(
						it.Highlights,
						Highlight{Text: t, Note: strings.TrimSpace(q.Note), Added: now},
					)
				}
			}
			b, err := encodeItem(it)
			if err != nil {
				return nil, "", err
			}
			files[itemPath(id)] = b
			out = fullItem(id, it, copyText)
			return files, msg, nil
		},
	)
	return out, err
}

// ListSaved returns the saved items, newest first.
func (s *Service) ListSaved() ([]SavedItemSummary, error) {
	var out []SavedItemSummary
	err := s.withLibrary(func(lib *library) error {
		rev, err := lib.repo.MainRev()
		if err != nil {
			return fmt.Errorf("api: library: %w", err)
		}
		site, err := lib.repo.FS(rev)
		if err != nil {
			return fmt.Errorf("api: library: %w", err)
		}
		items, err := readItems(site)
		if err != nil {
			return err
		}
		out = make([]SavedItemSummary, 0, len(items))
		for id, it := range items {
			out = append(out, summary(id, it))
		}
		sort.Slice(out, func(i, j int) bool {
			if !out[i].Saved.Equal(out[j].Saved) {
				return out[i].Saved.After(out[j].Saved)
			}
			return out[i].ID > out[j].ID
		})
		return nil
	})
	return out, err
}

// readSaved reads item id and its copy at the library's current tip.
func readSaved(lib *library, id string) (SavedItem, error) {
	if id == "" || strings.ContainsAny(id, "/\\") || id == "." || id == ".." {
		return SavedItem{}, ErrNotFound
	}
	rev, err := lib.repo.MainRev()
	if err != nil {
		return SavedItem{}, fmt.Errorf("api: library: %w", err)
	}
	b, err := lib.repo.ReadFile(rev, itemPath(id))
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, gitsync.ErrNotFound) {
		return SavedItem{}, ErrNotFound
	}
	if err != nil {
		return SavedItem{}, fmt.Errorf("api: read saved item: %w", err)
	}
	var it itemFile
	if err := yaml.Unmarshal(b, &it); err != nil {
		return SavedItem{}, fmt.Errorf("api: parse saved item %s: %w", id, err)
	}
	copyText := ""
	if it.Copy != CopyNone {
		copyText = readCopy(context.Background(), lib.repo, rev, id)
	}
	return fullItem(id, it, copyText), nil
}

// readCopy reads item id's copy at rev, fetching it when its blob is larger
// than the clone's blob limit; "" = none.
func readCopy(ctx context.Context, repo *gitsync.Repo, rev, id string) string {
	c, err := repo.ReadFile(rev, copyPath(id))
	if err != nil && !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, gitsync.ErrNotFound) {
		c, err = repo.FetchFile(ctx, rev, copyPath(id))
	}
	if err != nil {
		return ""
	}
	return string(c)
}

// GetSaved returns one saved item with its copy.
func (s *Service) GetSaved(id string) (SavedItem, error) {
	var out SavedItem
	err := s.withLibrary(func(lib *library) error {
		var err error
		out, err = readSaved(lib, id)
		return err
	})
	return out, err
}

// editItem rewrites item id with change on the latest library tip.
func (s *Service) editItem(
	ctx context.Context,
	id string,
	change func(it *itemFile, copyText *string, files map[string][]byte) (del bool),
) (SavedItem, error) {
	var out SavedItem
	err := s.libraryWrite(
		ctx,
		func(site fs.FS, readCopy func(string) string) (map[string][]byte, string, error) {
			if id == "" || strings.ContainsAny(id, "/\\") {
				return nil, "", ErrNotFound
			}
			b, err := fs.ReadFile(site, itemPath(id))
			if errors.Is(err, fs.ErrNotExist) {
				return nil, "", ErrNotFound
			}
			if err != nil {
				return nil, "", fmt.Errorf("api: read saved item: %w", err)
			}
			var it itemFile
			if err := yaml.Unmarshal(b, &it); err != nil {
				return nil, "", fmt.Errorf("api: parse saved item %s: %w", id, err)
			}
			copyText := readCopy(id)
			files := map[string][]byte{}
			if change(&it, &copyText, files) {
				return map[string][]byte{
					itemPath(id): nil,
					copyPath(id): nil,
				}, "Delete " + it.Title, nil
			}
			nb, err := encodeItem(it)
			if err != nil {
				return nil, "", err
			}
			files[itemPath(id)] = nb
			out = fullItem(id, it, copyText)
			return files, "Update " + it.Title, nil
		},
	)
	return out, err
}

func setCopy(it *itemFile, copyText *string, files map[string][]byte, id, text, state string) {
	*copyText = text
	it.CopyError = ""
	if text == "" {
		it.Copy = CopyNone
		files[copyPath(id)] = nil
		return
	}
	it.Copy = state
	files[copyPath(id)] = []byte(text)
}

// UpdateSaved changes a saved item's note, highlights or copy.
func (s *Service) UpdateSaved(ctx context.Context, id string, e SavedItemEdit) (SavedItem, error) {
	return s.editItem(ctx, id, func(it *itemFile, copyText *string, files map[string][]byte) bool {
		if e.Note != nil {
			it.Note = strings.TrimSpace(*e.Note)
		}
		if e.Highlights != nil {
			it.Highlights = *e.Highlights
		}
		if e.CopyText != nil {
			setCopy(it, copyText, files, id, *e.CopyText, CopyPasted)
		}
		return false
	})
}

// RefetchCopy fetches the item's page again and replaces its copy. A failed
// fetch keeps the old copy and records why.
func (s *Service) RefetchCopy(ctx context.Context, id string) (SavedItem, error) {
	cur, err := s.GetSaved(id)
	if err != nil {
		return SavedItem{}, err
	}
	page, err := clip.Fetch(ctx, s.httpc, cur.URL)
	var art clip.Article
	if err == nil {
		art, err = clip.Extract(page)
	}
	return s.editItem(ctx, id, func(it *itemFile, copyText *string, files map[string][]byte) bool {
		if err != nil {
			it.CopyError = err.Error()
			return false
		}
		setCopy(it, copyText, files, id, art.Markdown, CopyFetched)
		return false
	})
}

// DeleteSaved removes a saved item from the library.
func (s *Service) DeleteSaved(ctx context.Context, id string) error {
	_, err := s.editItem(ctx, id, func(*itemFile, *string, map[string][]byte) bool { return true })
	return err
}
