package site

import (
	"context"
	"reflect"
	"testing"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/repo"
)

func TestChangesSaysWhatAPublishWouldDo(t *testing.T) {
	srv := testgit.New(t)
	url := seedSite(t, srv)
	s := device(t, url)
	if _, err := s.Save(draft, []repo.Change{
		put("posts/hello.md", "hello v2"), put("new.md", "new"), put("omasiv.yml", "name: Site\n"), {Path: "about.md", Delete: true},
	}, who); err != nil {
		t.Fatal(err)
	}
	changes := func() []FileChange {
		t.Helper()
		v, ok, err := s.Draft(draft)
		if err != nil || !ok {
			t.Fatalf("draft: %v %v", ok, err)
		}
		out, err := s.Changes(v)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	want := []FileChange{
		{Path: "about.md", Kind: Deleted}, {Path: "new.md", Kind: Added, Size: 3}, {Path: "posts/hello.md", Kind: Changed, Size: 8},
	}
	if got := changes(); !reflect.DeepEqual(got, want) {
		t.Fatalf("changes = %+v\nwant %+v; a file as it is published is no change", got, want)
	}
	upstream(t, url, "posts/hello.md", "from elsewhere")
	if err := s.r.Fetch(context.Background()); err != nil {
		t.Fatal(err)
	}
	want[2].Clashes = true
	if got := changes(); !reflect.DeepEqual(got, want) {
		t.Fatalf("after a change on the site = %+v", got)
	}
}
