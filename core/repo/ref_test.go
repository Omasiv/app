package repo

import (
	"testing"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/go-git/go-git/v5/plumbing"
)

func TestRefFindsOnlyThatRef(t *testing.T) {
	r, _ := cloneSite(t, testgit.New(t), "site")
	tip := plumbing.NewHash("1111111111111111111111111111111111111111")
	if err := r.SetRef("refs/heads/drafts/posts/hello", tip); err != nil {
		t.Fatal(err)
	}
	// A longer name, a folder of refs, and none at all are not the ref.
	for name, want := range map[string]bool{
		"refs/heads/drafts/posts/hello": true, "refs/heads/drafts/posts/hell": false, "refs/heads/drafts/posts": false,
		"refs/heads/drafts/posts/hello/more": false, "refs/heads/nope": false,
	} {
		h, ok, err := r.Ref(name)
		if err != nil || ok != want || ok && h != tip {
			t.Errorf("%s = %v, %v, %v; want found %v", name, h, ok, err, want)
		}
	}
	// A ref that only the packed file has.
	r2, _ := cloneSite(t, testgit.New(t), "packed")
	all, err := r2.Refs("refs/remotes/origin/")
	if err != nil || len(all) == 0 {
		t.Fatalf("refs = %v, %v", all, err)
	}
	if err := r2.git.Storer.PackRefs(); err != nil {
		t.Fatal(err)
	}
	for name, want := range all {
		if h, ok, err := r2.Ref(name); err != nil || !ok || h != want {
			t.Errorf("packed %s = %v, %v, %v", name, h, ok, err)
		}
	}
}
