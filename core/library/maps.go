package library

import (
	"context"
	"io/fs"
	"regexp"
	"strings"
	"time"

	"github.com/Omasiv/app/core/links"
	"github.com/Omasiv/app/core/maps"
	"github.com/Omasiv/app/core/repo"
)

// noteLinkRef matches a relative link whose target ends in a note's file name.
var noteLinkRef = regexp.MustCompile(`(?:^|/)([0-9a-f]{32})\.md$`)

// mapStore is the Library as package maps reads and writes it (ADR 0141).
type mapStore struct {
	r     *repo.Repo
	now   time.Time
	sites maps.SiteEntries
}

// SiteReader reads the entries of the sites with these ids. A site that it cannot read is in Skipped.
type SiteReader func(ctx context.Context, ids []string) maps.SiteEntries

// readSites reads the sites of scope. It can use the network, so the caller does not hold writeMu.
func readSites(ctx context.Context, read SiteReader, scope maps.Scope) maps.SiteEntries {
	if len(scope.Sites) == 0 {
		return maps.SiteEntries{}
	}
	ids := make([]string, 0, len(scope.Sites))
	for _, s := range scope.Sites {
		ids = append(ids, s.SiteID)
	}
	return read(ctx, ids)
}

func (s mapStore) Sites() maps.SiteEntries { return s.sites }

func (s mapStore) Root() (fs.FS, error) { return s.r.FS(ref) }

func (s mapStore) Read(ctx context.Context, p string) ([]byte, error) {
	data, err := s.r.FetchFile(ctx, ref, p)
	if repo.CodeOf(err) == repo.CodeNotFound {
		return nil, nil
	}
	return data, err
}

// Commit applies changes. The caller holds writeMu.
func (s mapStore) Commit(changes []repo.Change, message string) error {
	return commit(s.r, changes, message, s.now)
}

// Library is every note and saved item. One that cannot be read is left out, as it is from their lists.
func (s mapStore) Library(ctx context.Context) (maps.Inputs, error) {
	var in maps.Inputs
	list, err := ListNotes(ctx, s.r)
	if err != nil {
		return in, err
	}
	known := make(map[string]bool, len(list.Notes))
	for _, n := range list.Notes {
		known[n.ID] = true
	}
	for _, sum := range list.Notes {
		note, err := GetNote(ctx, s.r, sum.ID)
		if err != nil {
			return in, err
		}
		toNotes, urls := noteRefs(note.Body, known)
		in.Notes = append(in.Notes, maps.NoteInput{ID: note.ID, Title: note.Title, Tags: note.Tags, Links: toNotes, URLs: urls})
	}
	saved, err := ListSaved(ctx, s.r)
	if err != nil {
		return in, err
	}
	for _, it := range saved {
		in.Saved = append(in.Saved, maps.SavedInput{ID: it.ID, Title: it.Title, URL: it.URL})
	}
	return in, nil
}

// noteRefs reads a note's links: the ids of the known notes it links to, and the web addresses it cites.
func noteRefs(body string, known map[string]bool) (toNotes, urls []string) {
	for _, u := range links.URLs(body) {
		u = strings.TrimSpace(u)
		if l := strings.ToLower(u); strings.HasPrefix(l, "http://") || strings.HasPrefix(l, "https://") {
			urls = append(urls, u)
			continue
		}
		p, _, _ := strings.Cut(u, "#")
		p, _, _ = strings.Cut(p, "?")
		if m := noteLinkRef.FindStringSubmatch(p); m != nil && known[m[1]] {
			toNotes = append(toNotes, m[1])
		}
	}
	return toNotes, urls
}

// ListMaps returns the maps, newest first, and the folders that could not be read.
func ListMaps(ctx context.Context, r *repo.Repo) (maps.Listing, error) {
	return maps.List(ctx, mapStore{r: r})
}

// GetMap returns one map as drawn.
func GetMap(ctx context.Context, r *repo.Repo, id string) (maps.View, error) {
	return maps.Get(ctx, mapStore{r: r}, id)
}

// CreateMap makes a map and finds its first lines.
func CreateMap(ctx context.Context, r *repo.Repo, in maps.NewMap, read SiteReader, now time.Time) (maps.View, error) {
	sites := readSites(ctx, read, in.Scope)
	writeMu.Lock()
	defer writeMu.Unlock()
	return maps.Create(ctx, mapStore{r, now, sites}, in, now)
}

// DeleteMap removes a map, when its revision still matches. Notes and saved items are not touched.
func DeleteMap(ctx context.Context, r *repo.Repo, id, revision string, now time.Time) error {
	writeMu.Lock()
	defer writeMu.Unlock()
	return maps.Delete(ctx, mapStore{r: r, now: now}, id, revision)
}

// SaveMapLayout saves where things are on a map.
func SaveMapLayout(ctx context.Context, r *repo.Repo, id, revision string, l maps.CanvasLayout, now time.Time) (maps.View, error) {
	writeMu.Lock()
	defer writeMu.Unlock()
	return maps.SaveLayout(ctx, mapStore{r: r, now: now}, id, revision, l)
}

// RefreshMap finds a map's lines again.
func RefreshMap(ctx context.Context, r *repo.Repo, id string, read SiteReader, now time.Time) (maps.View, error) {
	scope, err := maps.ScopeOf(ctx, mapStore{r: r}, id)
	if err != nil {
		return maps.View{}, err
	}
	sites := readSites(ctx, read, scope)
	writeMu.Lock()
	defer writeMu.Unlock()
	return maps.Refresh(ctx, mapStore{r, now, sites}, id)
}

// UpdateMapScope changes what a map is drawn from.
func UpdateMapScope(ctx context.Context, r *repo.Repo, id, revision string, scope maps.Scope, read SiteReader, now time.Time) (maps.View, error) {
	sites := readSites(ctx, read, scope)
	writeMu.Lock()
	defer writeMu.Unlock()
	return maps.UpdateScope(ctx, mapStore{r, now, sites}, id, revision, scope, now)
}

// EditMap applies the author's changes to a map, all or none.
func EditMap(ctx context.Context, r *repo.Repo, id, revision string, ops []maps.Op, now time.Time) (maps.View, error) {
	writeMu.Lock()
	defer writeMu.Unlock()
	return maps.Edit(ctx, mapStore{r: r, now: now}, id, revision, ops, now)
}

// RenderMap draws a map for a copy outside the Library. It writes nothing.
func RenderMap(ctx context.Context, r *repo.Repo, id string) (maps.Renders, error) {
	return maps.RenderOf(ctx, mapStore{r: r}, id)
}

// ExportMap stores a map's renders beside it.
func ExportMap(ctx context.Context, r *repo.Repo, id string, now time.Time) (maps.Export, error) {
	writeMu.Lock()
	defer writeMu.Unlock()
	return maps.ExportMap(ctx, mapStore{r: r, now: now}, id)
}
