package maps

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/site"
)

var storeAuthor = repo.Signature{Name: "Test", Email: "t@example.com"}

var storeSeeds struct {
	sync.Mutex
	n int
}

var storeAt = time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)

// storeGit runs git in dir, failing the test on error.
func storeGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// storeSeed pushes files as one commit to a new bare repository and returns its URL.
func storeSeed(t *testing.T, srv *testgit.Server, files map[string][]byte) string {
	t.Helper()
	storeSeeds.Lock()
	storeSeeds.n++
	name := fmt.Sprintf("maps-%d", storeSeeds.n)
	storeSeeds.Unlock()
	url := srv.InitBare(name)
	src := t.TempDir()
	storeGit(t, src, "init", "-q", "-b", "main")
	for p, c := range files {
		full := filepath.Join(src, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, c, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	storeGit(t, src, "add", "-A")
	storeGit(t, src, "commit", "-q", "-m", "seed")
	storeGit(t, src, "push", "-q", url, "main")
	return url
}

// storeOpen clones url and opens its publish branch.
func storeOpen(t *testing.T, url string) *site.Site {
	t.Helper()
	r, err := repo.Clone(context.Background(), url, filepath.Join(t.TempDir(), "clone.git"), repo.Options{})
	if err != nil {
		t.Fatalf("Clone: %v", err)
	}
	s, err := site.New(r, site.Config{Branch: "main", Prefix: "omasiv"})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// storeSnap is the live publish branch of s.
func storeSnap(t *testing.T, s *site.Site) content.Snapshot {
	t.Helper()
	snap, err := content.Current(s)
	if err != nil {
		t.Fatal(err)
	}
	return snap
}

// storeSite is a site with the given map files, and the minimal site config.
func storeSite(t *testing.T, files map[string][]byte) *site.Site {
	t.Helper()
	all := map[string][]byte{"omasiv.yml": []byte(storeConfig), "content/posts/hello.md": []byte("---\ntitle: Hello\ntags: [go]\n---\nText.\n")}
	for k, v := range files {
		all[k] = v
	}
	return storeOpen(t, storeSeed(t, testgit.New(t), all))
}

// storeConfig is a site with one collection of posts, which carry tags.
const storeConfig = `version: 1
collections:
  - name: posts
    path: content/posts
    filename: "{slug}.md"
    fields:
      - {name: title, type: string}
      - {name: tags, type: list, of: string}
`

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
	s := storeSite(t, nil)
	view, err := Create(ctx, Target{Site: s}, storeSnap(t, s), NewMap{Title: "Ideas", Purpose: "Loose"}, storeAuthor, storeAt)
	if err != nil {
		t.Fatal(err)
	}
	if view.Title != "Ideas" || view.Purpose != "Loose" || len(view.Revision) != 64 || len(view.ID) != 32 {
		t.Fatalf("view = %+v", view)
	}
	snap := storeSnap(t, s)
	if _, err := fs.Stat(snap.Main, "maps/"+view.ID+"/map.yml"); err != nil {
		t.Fatalf("map.yml not written: %v", err)
	}
	for _, p := range []string{"maps/" + view.ID + "/layout.yml", "maps/" + view.ID + "/discovered.yml"} {
		if _, err := fs.Stat(snap.Main, p); err != nil {
			t.Fatalf("%s not written: %v", p, err)
		}
	}
	for _, p := range []string{"maps/" + view.ID + "/index.md"} {
		if _, err := fs.Stat(snap.Main, p); err == nil {
			t.Fatalf("%s written before its slice exists", p)
		}
	}
	list, err := List(ctx, snap)
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Maps) != 1 || list.Maps[0].ID != view.ID || list.Maps[0].Title != "Ideas" || len(list.Diagnostics) != 0 {
		t.Fatalf("list = %+v", list)
	}
	got, err := Get(ctx, snap, view.ID)
	if err != nil || got.Revision != view.Revision {
		t.Fatalf("get = %+v, %v", got, err)
	}
}

func TestCreateFromAStaleSnapshotIsRefused(t *testing.T) {
	ctx := context.Background()
	s := storeSite(t, nil)
	old := storeSnap(t, s)
	if _, err := Create(ctx, Target{Site: s}, storeSnap(t, s), NewMap{Title: "First"}, storeAuthor, storeAt); err != nil {
		t.Fatal(err)
	}
	if _, err := Create(ctx, Target{Site: s}, old, NewMap{Title: "Second"}, storeAuthor, storeAt); err == nil {
		t.Fatal("a create from an old snapshot was accepted")
	}
}

func TestListDiagnosesDamagedFolders(t *testing.T) {
	files := fixtureFiles(t)
	files["maps/not-an-id/map.yml"] = []byte("version: 1\n")
	files["maps/aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa/map.yml"] = []byte("version: 2\nid: aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa\n")
	files["maps/bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb/map.yml"] = []byte("version: 1\nid: cccccccccccccccccccccccccccccccc\ncreated: 2026-11-27T10:30:00Z\n")
	files["maps/dddddddddddddddddddddddddddddddd/notes.txt"] = []byte("no map file here")
	s := storeSite(t, files)
	list, err := List(context.Background(), storeSnap(t, s))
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
	s := storeSite(t, files)
	_, err := Get(context.Background(), storeSnap(t, s), "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb")
	if !errors.Is(err, ErrReadOnly) {
		t.Fatalf("err = %v, want ErrReadOnly", err)
	}
}

func TestGetReturnsTheFileAsItIs(t *testing.T) {
	s := storeSite(t, fixtureFiles(t))
	view, err := Get(context.Background(), storeSnap(t, s), fixtureID)
	if err != nil {
		t.Fatal(err)
	}
	if view.Title != "Spring series" || len(view.Graph.Nodes) != 1 || len(view.Graph.Edges) != 0 || view.Annotations["entry:posts/a.md|tag:go|manual"] != "a note" {
		t.Fatalf("view = %+v", view)
	}
	if n := view.Graph.Nodes[0]; !n.Missing || !n.Manual {
		t.Fatalf("the author's node for a deleted entry = %+v, want missing and manual", n)
	}
	if _, err := Get(context.Background(), storeSnap(t, s), "ffffffffffffffffffffffffffffffff"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing map: err = %v, want ErrNotFound", err)
	}
}

func TestDeleteWithAStaleRevisionRemovesNothing(t *testing.T) {
	ctx := context.Background()
	s := storeSite(t, fixtureFiles(t))
	err := Delete(ctx, Target{Site: s}, storeSnap(t, s), fixtureID, "not-the-revision", storeAuthor)
	if !errors.Is(err, ErrStale) {
		t.Fatalf("err = %v, want ErrStale", err)
	}
	if _, err := fs.Stat(storeSnap(t, s).Main, "maps/"+fixtureID+"/map.yml"); err != nil {
		t.Fatal("a stale delete removed the map")
	}
}

func TestDeleteWithTheCurrentRevisionRemovesTheFolder(t *testing.T) {
	ctx := context.Background()
	s := storeSite(t, fixtureFiles(t))
	snap := storeSnap(t, s)
	view, err := Get(ctx, snap, fixtureID)
	if err != nil {
		t.Fatal(err)
	}
	if err := Delete(ctx, Target{Site: s}, snap, fixtureID, view.Revision, storeAuthor); err != nil {
		t.Fatal(err)
	}
	if _, err := fs.Stat(storeSnap(t, s).Main, "maps/"+fixtureID); err == nil {
		t.Fatal("the map folder is still there")
	}
}

func TestDeleteOfAnUnreadableMapStillWorks(t *testing.T) {
	ctx := context.Background()
	files := map[string][]byte{"maps/bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb/map.yml": []byte("version: 2\nid: bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb\n")}
	s := storeSite(t, files)
	snap := storeSnap(t, s)
	rev := revisionOf(files["maps/bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb/map.yml"], nil)
	if err := Delete(ctx, Target{Site: s}, snap, "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", rev, storeAuthor); err != nil {
		t.Fatalf("delete of an unsupported map: %v", err)
	}
}

func TestIDsWithTraversalAreNotFound(t *testing.T) {
	s := storeSite(t, nil)
	snap := storeSnap(t, s)
	for _, id := range []string{"../../omasiv", "0123", "ABCDEF0123456789ABCDEF0123456789"} {
		if _, err := Get(context.Background(), snap, id); !errors.Is(err, ErrNotFound) {
			t.Fatalf("Get(%q): err = %v, want ErrNotFound", id, err)
		}
		if err := Delete(context.Background(), Target{Site: s}, snap, id, "x", storeAuthor); !errors.Is(err, ErrNotFound) {
			t.Fatalf("Delete(%q): err = %v, want ErrNotFound", id, err)
		}
	}
}
