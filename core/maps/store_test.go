package maps

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/Omasiv/app/core/repo"
)

var storeAt = time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)

const helloID = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa01"

// postScope draws from the notes, of which the store has one.
var postScope = Scope{Library: LibraryScope{Notes: true}}

// fakeStore keeps a Library in memory and counts its commits.
type fakeStore struct {
	sites   SiteEntries
	files   fstest.MapFS
	lib     Inputs
	commits int
}

func (s *fakeStore) Root() (fs.FS, error) { return s.files, nil }
func (s *fakeStore) Read(_ context.Context, p string) ([]byte, error) {
	data, err := fs.ReadFile(s.files, p)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	return data, err
}
func (s *fakeStore) Library(context.Context) (Inputs, error) { return s.lib, nil }
func (s *fakeStore) Sites() SiteEntries                      { return s.sites }
func (s *fakeStore) Commit(changes []repo.Change, _ string) error {
	s.commits++
	for _, c := range changes {
		if c.Delete {
			delete(s.files, c.Path)
		} else {
			s.files[c.Path] = &fstest.MapFile{Data: c.Content}
		}
	}
	return nil
}

// newStore is a Library with one note that has a tag, and the given files.
func newStore(files map[string][]byte) *fakeStore {
	s := &fakeStore{files: fstest.MapFS{}, lib: Inputs{Notes: []NoteInput{{ID: helloID, Title: "Hello", Tags: []string{"go"}}}}}
	for p, data := range files {
		s.files[p] = &fstest.MapFile{Data: data}
	}
	return s
}

// fixtureMap is the map.yml fixture, placed at the folder of its own id.
const fixtureID = "0123456789abcdef0123456789abcdef"

func fixtureFiles(t *testing.T) map[string][]byte {
	t.Helper()
	src, err := os.ReadFile("testdata/map_commented.yml")
	if err != nil {
		t.Fatal(err)
	}
	return map[string][]byte{"maps/" + fixtureID + "/map.yml": src}
}

func TestCreateWritesOneMapFileAndTheListShowsIt(t *testing.T) {
	ctx := context.Background()
	s := newStore(nil)
	view, err := Create(ctx, s, NewMap{Title: "Ideas", Purpose: "Loose"}, storeAt)
	if err != nil {
		t.Fatal(err)
	}
	if view.Title != "Ideas" || view.Purpose != "Loose" || len(view.Revision) != 64 || len(view.ID) != 32 {
		t.Fatalf("view = %+v", view)
	}
	if _, err := fs.Stat(s.files, "maps/"+view.ID+"/map.yml"); err != nil {
		t.Fatalf("map.yml not written: %v", err)
	}
	for _, p := range []string{"maps/" + view.ID + "/layout.yml", "maps/" + view.ID + "/discovered.yml"} {
		if _, err := fs.Stat(s.files, p); err != nil {
			t.Fatalf("%s not written: %v", p, err)
		}
	}
	if _, err := fs.Stat(s.files, "maps/"+view.ID+"/index.md"); err != nil {
		t.Fatalf("index.md not written: %v", err)
	}
	list, err := List(ctx, s)
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Maps) != 1 || list.Maps[0].ID != view.ID || list.Maps[0].Title != "Ideas" || len(list.Diagnostics) != 0 {
		t.Fatalf("list = %+v", list)
	}
	got, err := Get(ctx, s, view.ID)
	if err != nil || got.Revision != view.Revision {
		t.Fatalf("get = %+v, %v", got, err)
	}
}

func TestListDiagnosesDamagedFolders(t *testing.T) {
	files := fixtureFiles(t)
	files["maps/not-an-id/map.yml"] = []byte("version: 1\n")
	files["maps/aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa/map.yml"] = []byte("version: 2\nid: aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa\n")
	files["maps/bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb/map.yml"] = []byte("version: 1\nid: cccccccccccccccccccccccccccccccc\ncreated: 2026-11-27T10:30:00Z\n")
	files["maps/dddddddddddddddddddddddddddddddd/notes.txt"] = []byte("no map file here")
	s := newStore(files)
	list, err := List(context.Background(), s)
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Maps) != 1 || list.Maps[0].ID != fixtureID {
		t.Fatalf("maps = %+v", list.Maps)
	}
	msgs := map[string]string{}
	for _, d := range list.Diagnostics {
		msgs[d.Path] = d.Message
	}
	for _, want := range []string{"folder name is not a map id", "unsupported map version", "does not match its folder name", "map.yml is missing"} {
		found := false
		for _, m := range msgs {
			if strings.Contains(m, want) {
				found = true
			}
		}
		if !found {
			t.Fatalf("no diagnostic containing %q in %v", want, msgs)
		}
	}
}

func TestGetOfAnUnsupportedMapIsReadOnly(t *testing.T) {
	files := map[string][]byte{"maps/bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb/map.yml": []byte("version: 2\nid: bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb\n")}
	s := newStore(files)
	_, err := Get(context.Background(), s, "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb")
	if !errors.Is(err, ErrReadOnly) {
		t.Fatalf("err = %v, want ErrReadOnly", err)
	}
}

func TestGetReturnsTheFileAsItIs(t *testing.T) {
	s := newStore(fixtureFiles(t))
	view, err := Get(context.Background(), s, fixtureID)
	if err != nil {
		t.Fatal(err)
	}
	if view.Title != "Spring series" || len(view.Graph.Nodes) != 1 || len(view.Graph.Edges) != 0 || view.Annotations["entry:blog:posts/a.md|tag:go|manual"] != "a note" {
		t.Fatalf("view = %+v", view)
	}
	if n := view.Graph.Nodes[0]; n.Missing || !n.Manual || n.Title != "First post" {
		t.Fatalf("the author's node for an entry = %+v, want its stored title, and not missing", n)
	}
	if _, err := Get(context.Background(), s, "ffffffffffffffffffffffffffffffff"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing map: err = %v, want ErrNotFound", err)
	}
}

func TestDeleteWithAStaleRevisionRemovesNothing(t *testing.T) {
	ctx := context.Background()
	s := newStore(fixtureFiles(t))
	err := Delete(ctx, s, fixtureID, "not-the-revision")
	if !errors.Is(err, ErrStale) {
		t.Fatalf("err = %v, want ErrStale", err)
	}
	if _, err := fs.Stat(s.files, "maps/"+fixtureID+"/map.yml"); err != nil {
		t.Fatal("a stale delete removed the map")
	}
}

func TestDeleteWithTheCurrentRevisionRemovesTheFolder(t *testing.T) {
	ctx := context.Background()
	s := newStore(fixtureFiles(t))
	view, err := Get(ctx, s, fixtureID)
	if err != nil {
		t.Fatal(err)
	}
	if err := Delete(ctx, s, fixtureID, view.Revision); err != nil {
		t.Fatal(err)
	}
	if _, err := fs.Stat(s.files, "maps/"+fixtureID); err == nil {
		t.Fatal("the map folder is still there")
	}
}

func TestDeleteOfAnUnreadableMapStillWorks(t *testing.T) {
	ctx := context.Background()
	files := map[string][]byte{"maps/bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb/map.yml": []byte("version: 2\nid: bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb\n")}
	s := newStore(files)
	rev := revisionOf(files["maps/bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb/map.yml"], nil)
	if err := Delete(ctx, s, "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", rev); err != nil {
		t.Fatalf("delete of an unsupported map: %v", err)
	}
}

func TestIDsWithTraversalAreNotFound(t *testing.T) {
	s := newStore(nil)
	for _, id := range []string{"../../omasiv", "0123", "ABCDEF0123456789ABCDEF0123456789"} {
		if _, err := Get(context.Background(), s, id); !errors.Is(err, ErrNotFound) {
			t.Fatalf("Get(%q): err = %v, want ErrNotFound", id, err)
		}
		if err := Delete(context.Background(), s, id, "x"); !errors.Is(err, ErrNotFound) {
			t.Fatalf("Delete(%q): err = %v, want ErrNotFound", id, err)
		}
	}
}

// Two sites that are missing for the same reason are one notice.
func TestAReasonForSkippingSitesIsSaidOnce(t *testing.T) {
	ctx := context.Background()
	s := newStore(fixtureFiles(t))
	scope, err := ScopeOf(ctx, s, fixtureID)
	if err != nil || len(scope.Sites) == 0 {
		t.Fatalf("scope = %+v, %v", scope, err)
	}
	first, second, third := scope.Sites[0], scope.Sites[0], scope.Sites[0]
	first.SiteID, second.SiteID, third.SiteID = "a", "b", "c"
	scope.Sites = append(scope.Sites[:0:0], first, second, third)
	s.sites.Skipped = map[string]string{"a": "Not in the app", "b": "Can't be read", "c": "Not in the app"}
	_, skipped, err := inputs(ctx, s, scope)
	if err != nil || strings.Join(skipped, "|") != "Not in the app|Can't be read" {
		t.Fatalf("skipped = %q, %v", skipped, err)
	}
}

// A map keeps what was found on a site that cannot be read, and is refreshed when all of them can.
func TestAMapKeepsASiteThatCannotBeRead(t *testing.T) {
	ctx := context.Background()
	s := newStore(fixtureFiles(t))
	scope, err := ScopeOf(ctx, s, fixtureID)
	if err != nil || len(scope.Sites) == 0 {
		t.Fatalf("scope = %+v, %v", scope, err)
	}
	if _, err := Refresh(ctx, s, fixtureID); !errors.Is(err, ErrStale) {
		t.Fatalf("a site nobody tried to read: err = %v, want ErrStale", err)
	}
	s.sites.Skipped = map[string]string{}
	for _, site := range scope.Sites {
		s.sites.Skipped[site.SiteID] = "It can't be read now"
	}
	view, err := Refresh(ctx, s, fixtureID)
	if err != nil || s.commits != 0 {
		t.Fatalf("refresh: %v, %d commits", err, s.commits)
	}
	if len(view.Diagnostics) != 1 || !strings.Contains(view.Diagnostics[0], "found before") {
		t.Fatalf("diagnostics = %v", view.Diagnostics)
	}
	if _, err := UpdateScope(ctx, s, fixtureID, view.Revision, scope, storeAt); !errors.Is(err, ErrInvalid) || s.commits != 0 {
		t.Fatalf("scope update: err = %v, %d commits", err, s.commits)
	}
	// The site can be taken off without being read.
	if _, err := UpdateScope(ctx, s, fixtureID, view.Revision, postScope, storeAt); err != nil || s.commits != 1 {
		t.Fatalf("without its sites: err = %v, %d commits", err, s.commits)
	}
}
