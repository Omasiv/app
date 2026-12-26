package site

import (
	"context"
	"errors"
	"io/fs"
	"reflect"
	"testing"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/repo"
)

func TestDraftViewShowsTipBaseTouchedAndFiles(t *testing.T) {
	srv := testgit.New(t)
	s := device(t, seedSite(t, srv))
	host := originMain(t, srv)

	if _, ok, err := s.Draft(draft); err != nil || ok {
		t.Fatalf("Draft before any save = ok %t, %v", ok, err)
	}
	tip, err := s.Save(draft, []repo.Change{put("posts/hello.md", "v2")}, who)
	if err != nil {
		t.Fatal(err)
	}
	v, ok, err := s.Draft(draft)
	if err != nil || !ok {
		t.Fatalf("Draft = ok %t, %v", ok, err)
	}
	if v.Tip != tip || v.Base.String() != host || !reflect.DeepEqual(v.Touched, []string{"posts/hello.md"}) {
		t.Fatalf("view = %+v", v)
	}
	if v.When.IsZero() {
		t.Fatal("the draft's save time is missing")
	}
	got, err := fs.ReadFile(v.FS, "posts/hello.md")
	if err != nil || string(got) != "v2" {
		t.Fatalf("draft file = %q, %v", got, err)
	}
}

func TestDraftsListsEveryDraftAndPublishedReadsMain(t *testing.T) {
	srv := testgit.New(t)
	s := device(t, seedSite(t, srv))
	if _, err := s.Save(draft, []repo.Change{put("posts/hello.md", "v2")}, who); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Save("posts/about", []repo.Change{put("about.md", "new about")}, who); err != nil {
		t.Fatal(err)
	}
	drafts, err := s.Drafts()
	if err != nil {
		t.Fatal(err)
	}
	if len(drafts) != 2 || drafts[0].Name != "posts/about" || drafts[1].Name != draft {
		t.Fatalf("drafts = %+v", drafts)
	}

	rev, _, err := s.Published()
	if err != nil {
		t.Fatal(err)
	}
	if rev.String() != originMain(t, srv) {
		t.Fatalf("published rev = %s", rev)
	}
	// The clone is blob-free: the published file is fetched before it can be read.
	if _, err := s.r.FetchFile(context.Background(), rev.String(), "posts/hello.md"); err != nil {
		t.Fatal(err)
	}
	files, err := s.r.FS(rev.String())
	if err != nil {
		t.Fatal(err)
	}
	got, err := fs.ReadFile(files, "posts/hello.md")
	if err != nil || string(got) != "hello" {
		t.Fatalf("published file = %q, %v; the draft must not show here", got, err)
	}
	old, err := s.Revision(rev.String())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fs.Stat(old, "about.md"); err != nil {
		t.Fatalf("revision view: %v", err)
	}
}

func TestPublishedNeedsAPublishBranch(t *testing.T) {
	srv := testgit.New(t)
	s := device(t, seedSite(t, srv))
	// A site device with no branch to track: a different branch name in the config.
	other, err := New(s.r, Config{Branch: "missing", Prefix: "omasiv"})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := other.Published(); !errors.Is(err, ErrNoPublishBranch) {
		t.Fatalf("Published on a missing branch = %v", err)
	}
}

func TestDraftsAfterSeesWhatChanged(t *testing.T) {
	s := device(t, seedSite(t, testgit.New(t)))
	save := func(name, path, text string) {
		t.Helper()
		if _, err := s.Save(name, []repo.Change{put(path, text)}, who); err != nil {
			t.Fatal(err)
		}
	}
	save(draft, "posts/hello.md", "v2")
	save("posts/about", "about.md", "new about")
	save("posts/gone", "gone.md", "x")
	before, err := s.Drafts()
	if err != nil {
		t.Fatal(err)
	}
	save(draft, "posts/hello.md", "v3")
	save("posts/new", "new.md", "new")
	if err := s.Discard(context.Background(), "posts/gone"); err != nil {
		t.Fatal(err)
	}
	got, err := s.DraftsAfter(before)
	if err != nil {
		t.Fatal(err)
	}
	want, err := s.Drafts()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || len(want) != 3 {
		t.Fatalf("drafts = %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i].Name != want[i].Name || got[i].Tip != want[i].Tip || !reflect.DeepEqual(got[i].Touched, want[i].Touched) {
			t.Errorf("draft %d = %+v, want %+v", i, got[i], want[i])
		}
	}
	for _, v := range got {
		if v.Name == draft {
			if b, err := fs.ReadFile(v.FS, "posts/hello.md"); err != nil || string(b) != "v3" {
				t.Errorf("the changed draft reads %q, %v", b, err)
			}
		}
	}
}
