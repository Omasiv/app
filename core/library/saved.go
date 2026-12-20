package library

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/Omasiv/app/core/clip"
	"github.com/Omasiv/app/core/repo"
	"gopkg.in/yaml.v3"
)

// savedDir holds one folder per saved item: item.yml, and copy.md when the item has a copy (ADR 0074).
const savedDir = "saved"

// Copy states of a saved item.
const (
	CopyFetched = "fetched"
	CopyPasted  = "pasted"
	CopyNone    = "none"
)

// Errors the caller can tell apart.
var (
	ErrSavedNotFound = errors.New("library: saved item not found")
	ErrSavedURL      = errors.New("library: not an http or https link")
)

// Highlight is a passage kept from a saved item, with what the reader thought of it.
type Highlight struct {
	Text  string    `yaml:"text"`
	Added time.Time `yaml:"added"`
	Note  string    `yaml:"note,omitempty"`
}

// Quote is a passage to keep, with an optional note.
type Quote struct {
	Text, Note string
}

// SavedSummary is a saved item without its copy.
type SavedSummary struct {
	ID         string
	URL        string
	Title      string
	Site       string
	Discussion string // a Hacker News discussion; "" = none
	Note       string
	Saved      time.Time
	Copy       string // CopyFetched, CopyPasted or CopyNone
	Highlights int
}

// Saved is a saved item with its copy and highlights. CopyError says why there is no copy, when a fetch failed.
type Saved struct {
	SavedSummary
	CopyError     string
	CopyText      string
	HighlightList []Highlight
}

// SaveInput is a link to save, with an optional note and passages to keep.
type SaveInput struct {
	URL        string
	Note       string
	Highlights []string
	Quotes     []Quote
}

// SavedEdit changes a saved item. A nil field stays as it is. CopyText "" removes the copy; other text is a pasted copy.
type SavedEdit struct {
	Note       *string
	Highlights *[]Highlight
	CopyText   *string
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

func itemPath(id string) string { return savedDir + "/" + id + "/item.yml" }
func copyPath(id string) string { return savedDir + "/" + id + "/copy.md" }

// grabbed is what the network gave for a link. It is resolved before the library is locked.
type grabbed struct {
	url, title, site, discussion string
	copy, copyErr                string
	ok                           bool
}

// grab resolves a Hacker News item and fetches the article's copy. A post with no article is copied as its own text. A
// failed fetch is recorded, never returned: the link is saved anyway.
func grab(ctx context.Context, c *http.Client, raw string) (grabbed, error) {
	raw = strings.TrimSpace(raw)
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return grabbed{}, fmt.Errorf("%w: %q", ErrSavedURL, raw)
	}
	g := grabbed{url: u.String(), site: strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")}
	if id, ok := clip.HNItemID(g.url); ok {
		hn, err := clip.ResolveHN(ctx, c, "", id)
		if err != nil {
			// The page itself is the discussion. A copy of it would pass a comment off as the article.
			g.copyErr = err.Error()
			return g, nil
		}
		g.url, g.title, g.discussion = hn.URL, hn.Title, hn.Discussion
		if pu, err := url.Parse(hn.URL); err == nil {
			g.site = strings.TrimPrefix(strings.ToLower(pu.Hostname()), "www.")
		}
		if g.discussion == "" {
			md, err := clip.HTMLToMarkdown(hn.Text)
			switch {
			case err != nil:
				g.copyErr = err.Error()
			case md == "":
				g.copyErr = "this post has no text of its own"
			default:
				g.copy, g.ok = md, true
			}
			return g, nil
		}
	}
	md, err := FetchCopy(ctx, c, g.url)
	if err != nil {
		g.copyErr = err.Error()
		return g, nil
	}
	g.copy, g.ok = md, true
	return g, nil
}

// FetchCopy fetches a page and returns its readable copy as Markdown. It is the network half of a copy, so it runs
// before the library is locked.
func FetchCopy(ctx context.Context, c *http.Client, pageURL string) (string, error) {
	page, err := clip.Fetch(ctx, c, pageURL)
	if err != nil {
		return "", err
	}
	art, err := clip.Extract(page)
	if err != nil {
		return "", err
	}
	return art.Markdown, nil
}

// slugify is the lowercase words of s joined by dashes, keeping a-z, 0-9 and underscores. It is "" when nothing is left.
func slugify(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(s) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '_' {
			b.WriteRune(r)
			dash = false
		} else if !dash {
			b.WriteByte('-')
			dash = true
		}
	}
	return strings.Trim(b.String(), "-")
}

// newItemID is YYYYMMDD-<slug>-<4 hex>, the slug at most 48 characters.
func newItemID(title string, when time.Time) (string, error) {
	slug := slugify(title)
	if slug == "" || slug == "entry" {
		slug = "item"
	}
	if len(slug) > 48 {
		slug = strings.TrimRight(slug[:48], "-")
	}
	var b [2]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("library: item id: %w", err)
	}
	return when.UTC().Format("20060102") + "-" + slug + "-" + hex.EncodeToString(b[:]), nil
}

// validItemID refuses an id that could name something outside the item's folder.
func validItemID(id string) bool {
	return id != "" && !strings.ContainsAny(id, "/\\") && id != "." && id != ".."
}

// readItems reads every item.yml at the tip, keyed by id. A broken item is left out rather than hiding the rest.
func readItems(ctx context.Context, r *repo.Repo) (map[string]itemFile, error) {
	root, err := r.FS(ref)
	if err != nil {
		return nil, err
	}
	ents, err := fs.ReadDir(root, savedDir)
	if errors.Is(err, fs.ErrNotExist) {
		return map[string]itemFile{}, nil
	}
	if err != nil {
		return nil, err
	}
	items := map[string]itemFile{}
	for _, e := range ents {
		if !e.IsDir() {
			continue
		}
		it, err := readItem(ctx, r, e.Name())
		if err != nil {
			continue
		}
		items[e.Name()] = it
	}
	return items, nil
}

// readItem reads item.yml at the tip.
func readItem(ctx context.Context, r *repo.Repo, id string) (itemFile, error) {
	b, err := r.FetchFile(ctx, ref, itemPath(id))
	if repo.CodeOf(err) == repo.CodeNotFound {
		return itemFile{}, ErrSavedNotFound
	}
	if err != nil {
		return itemFile{}, err
	}
	var it itemFile
	if err := yaml.Unmarshal(b, &it); err != nil {
		return itemFile{}, fmt.Errorf("library: parse saved item %s: %w", id, err)
	}
	return it, nil
}

// readCopy reads an item's copy at the tip; "" when there is none or it cannot be read.
func readCopy(ctx context.Context, r *repo.Repo, id string) string {
	c, err := r.FetchFile(ctx, ref, copyPath(id))
	if err != nil {
		return ""
	}
	return string(c)
}

func savedSummaryOf(id string, it itemFile) SavedSummary {
	return SavedSummary{
		ID: id, URL: it.URL, Title: it.Title, Site: it.Site, Discussion: it.Discussion, Note: it.Note,
		Saved: it.Saved, Copy: it.Copy, Highlights: len(it.Highlights),
	}
}

func savedOf(id string, it itemFile, copyText string) Saved {
	hl := it.Highlights
	if hl == nil {
		hl = []Highlight{}
	}
	return Saved{SavedSummary: savedSummaryOf(id, it), CopyError: it.CopyError, CopyText: copyText, HighlightList: hl}
}

// encodeItem writes item.yml.
func encodeItem(it itemFile) ([]byte, error) {
	b, err := yaml.Marshal(it)
	if err != nil {
		return nil, fmt.Errorf("library: encode item: %w", err)
	}
	return b, nil
}

// ListSaved returns the saved items, newest first.
func ListSaved(ctx context.Context, r *repo.Repo) ([]SavedSummary, error) {
	items, err := readItems(ctx, r)
	if err != nil {
		return nil, err
	}
	out := make([]SavedSummary, 0, len(items))
	for id, it := range items {
		out = append(out, savedSummaryOf(id, it))
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].Saved.Equal(out[j].Saved) {
			return out[i].Saved.After(out[j].Saved)
		}
		return out[i].ID > out[j].ID
	})
	return out, nil
}

// GetSaved returns one saved item with its copy.
func GetSaved(ctx context.Context, r *repo.Repo, id string) (Saved, error) {
	if !validItemID(id) {
		return Saved{}, ErrSavedNotFound
	}
	it, err := readItem(ctx, r, id)
	if err != nil {
		return Saved{}, err
	}
	copyText := ""
	if it.Copy != CopyNone {
		copyText = readCopy(ctx, r, id)
	}
	return savedOf(id, it, copyText), nil
}

// SaveItem saves a link with a copy of its text when one can be fetched. A link already saved is updated instead: the
// note, when given, replaces the old one, and the highlights that are not there yet are added. The network is used before the library is
// locked.
func SaveItem(ctx context.Context, c *http.Client, r *repo.Repo, in SaveInput, now time.Time) (Saved, error) {
	g, err := grab(ctx, c, in.URL)
	if err != nil {
		return Saved{}, err
	}
	writeMu.Lock()
	defer writeMu.Unlock()
	items, err := readItems(ctx, r)
	if err != nil {
		return Saved{}, err
	}
	id, it := "", itemFile{}
	for k, v := range items {
		if v.URL == g.url {
			id, it = k, v
			break
		}
	}
	var changes []repo.Change
	msg := "Update " + it.Title
	copyText := ""
	if id == "" {
		if id, err = newItemID(g.title, now); err != nil {
			return Saved{}, err
		}
		title := g.title
		if title == "" {
			title = g.url
		}
		it = itemFile{URL: g.url, Title: title, Site: g.site, Discussion: g.discussion, Saved: now.UTC(), Copy: CopyNone, CopyError: g.copyErr}
		if g.ok {
			it.Copy, it.CopyError, copyText = CopyFetched, "", g.copy
			changes = append(changes, repo.Change{Path: copyPath(id), Content: []byte(g.copy)})
		}
		msg = "Save " + title
	} else {
		copyText = readCopy(ctx, r, id)
	}
	if n := strings.TrimSpace(in.Note); n != "" {
		it.Note = n
	}
	for _, h := range in.Highlights {
		if h = strings.TrimSpace(h); h != "" {
			it.Highlights = addHighlight(it.Highlights, Highlight{Text: h, Added: now.UTC()})
		}
	}
	for _, q := range in.Quotes {
		if t := strings.TrimSpace(q.Text); t != "" {
			it.Highlights = addHighlight(it.Highlights, Highlight{Text: t, Note: strings.TrimSpace(q.Note), Added: now.UTC()})
		}
	}
	b, err := encodeItem(it)
	if err != nil {
		return Saved{}, err
	}
	changes = append(changes, repo.Change{Path: itemPath(id), Content: b})
	if err := commit(r, changes, msg, now); err != nil {
		return Saved{}, err
	}
	return savedOf(id, it, copyText), nil
}

// addHighlight adds a highlight. One with the same text is kept as it is, with the new note if there is one (ADR 0140).
func addHighlight(list []Highlight, h Highlight) []Highlight {
	for i := range list {
		if list[i].Text == h.Text {
			if h.Note != "" {
				list[i].Note = h.Note
			}
			return list
		}
	}
	return append(list, h)
}

// setCopy changes an item's copy in the changes list: text "" removes it, anything else is a copy in state.
func setCopy(it *itemFile, id, text, state string, changes *[]repo.Change) {
	it.CopyError = ""
	if text == "" {
		it.Copy = CopyNone
		*changes = append(*changes, repo.Change{Path: copyPath(id), Delete: true})
		return
	}
	it.Copy = state
	*changes = append(*changes, repo.Change{Path: copyPath(id), Content: []byte(text)})
}

// UpdateSaved changes a saved item's note, highlights or copy.
func UpdateSaved(ctx context.Context, r *repo.Repo, id string, e SavedEdit, now time.Time) (Saved, error) {
	writeMu.Lock()
	defer writeMu.Unlock()
	if !validItemID(id) {
		return Saved{}, ErrSavedNotFound
	}
	it, err := readItem(ctx, r, id)
	if err != nil {
		return Saved{}, err
	}
	copyText := ""
	if it.Copy != CopyNone {
		copyText = readCopy(ctx, r, id)
	}
	var changes []repo.Change
	if e.Note != nil {
		it.Note = strings.TrimSpace(*e.Note)
	}
	if e.Highlights != nil {
		it.Highlights = *e.Highlights
	}
	if e.CopyText != nil {
		copyText = *e.CopyText
		setCopy(&it, id, copyText, CopyPasted, &changes)
	}
	b, err := encodeItem(it)
	if err != nil {
		return Saved{}, err
	}
	changes = append(changes, repo.Change{Path: itemPath(id), Content: b})
	if err := commit(r, changes, "Update "+it.Title, now); err != nil {
		return Saved{}, err
	}
	return savedOf(id, it, copyText), nil
}

// RefetchCopy fetches the item's page again and replaces its copy. A failed fetch keeps the old copy and records why. The
// fetch runs before the library is locked.
func RefetchCopy(ctx context.Context, c *http.Client, r *repo.Repo, id string, now time.Time) (Saved, error) {
	cur, err := GetSaved(ctx, r, id)
	if err != nil {
		return Saved{}, err
	}
	g, err := grab(ctx, c, cur.URL)
	if err != nil {
		return Saved{}, err
	}
	writeMu.Lock()
	defer writeMu.Unlock()
	it, err := readItem(ctx, r, id)
	if err != nil {
		return Saved{}, err
	}
	var changes []repo.Change
	copyText := readCopy(ctx, r, id)
	if g.discussion != "" {
		// The item was saved as a discussion because Hacker News did not answer. Now its article is known.
		if it.Title == it.URL {
			it.Title = g.title
		}
		it.URL, it.Site, it.Discussion = g.url, g.site, g.discussion
	} else if it.Title == it.URL && g.title != "" {
		it.Title = g.title
	}
	if !g.ok {
		it.CopyError = g.copyErr
	} else {
		copyText = g.copy
		setCopy(&it, id, g.copy, CopyFetched, &changes)
	}
	b, err := encodeItem(it)
	if err != nil {
		return Saved{}, err
	}
	changes = append(changes, repo.Change{Path: itemPath(id), Content: b})
	if err := commit(r, changes, "Refetch "+it.Title, now); err != nil {
		return Saved{}, err
	}
	return savedOf(id, it, copyText), nil
}

// DeleteSaved removes a saved item and its copy.
func DeleteSaved(ctx context.Context, r *repo.Repo, id string, now time.Time) error {
	writeMu.Lock()
	defer writeMu.Unlock()
	if !validItemID(id) {
		return ErrSavedNotFound
	}
	it, err := readItem(ctx, r, id)
	if err != nil {
		return err
	}
	changes := []repo.Change{{Path: itemPath(id), Delete: true}}
	if it.Copy != CopyNone {
		changes = append(changes, repo.Change{Path: copyPath(id), Delete: true})
	}
	return commit(r, changes, "Delete "+it.Title, now)
}
