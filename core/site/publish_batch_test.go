package site

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/repo"
	"github.com/go-git/go-git/v5/plumbing"
)

func TestPublishBatchSendsOneCommitPerDraftInOnePush(t *testing.T) {
	srv := testgit.New(t)
	s := device(t, seedSite(t, srv))
	if _, err := s.Save("posts/hello", []repo.Change{put("posts/hello.md", "hello v2")}, who); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Save("pages/about", []repo.Change{put("about.md", "about v2")}, who); err != nil {
		t.Fatal(err)
	}
	if err := s.Sync(context.Background(), SyncOptions{Author: who}); err != nil {
		t.Fatal(err) // the drafts are on origin too, so the batch deletes them there
	}
	before := originMain(t, srv)
	got, err := s.PublishBatch(context.Background(), []string{"posts/hello", "pages/about"},
		[]PublishOptions{{Author: who}, {Author: who, Message: "About, again"}})
	if err != nil {
		t.Fatalf("PublishBatch: %v", err)
	}
	if len(got) != 2 || originMain(t, srv) != got[1].String() {
		t.Fatalf("commits %v, origin main %s", got, originMain(t, srv))
	}
	log := gitCLI(t, srv.Dir("site"), "log", "--format=%s", before+".."+got[1].String())
	if log != "About, again\nPublish posts/hello" {
		t.Fatalf("one commit per draft, in order:\n%s", log)
	}
	if originShow(t, srv, "posts/hello.md") != "hello v2" || originShow(t, srv, "about.md") != "about v2" {
		t.Fatal("the drafts' files are not on the publish branch")
	}
	for _, n := range []string{"posts/hello", "pages/about"} {
		if originDraft(t, srv, n) != "" {
			t.Fatalf("draft %s is still on origin", n)
		}
		if _, ok, _ := s.localTip(n); ok {
			t.Fatalf("draft %s is still here", n)
		}
	}
}

func TestPublishBatchIsAllOrNothing(t *testing.T) {
	cases := []struct {
		name  string
		setup func(t *testing.T, s *Site, url string) []PublishOptions
		check func(error) bool
	}{
		{"two drafts change one file", func(t *testing.T, s *Site, _ string) []PublishOptions {
			if _, err := s.Save("pages/about", []repo.Change{put("posts/hello.md", "from about")}, who); err != nil {
				t.Fatal(err)
			}
			return []PublishOptions{{Author: who}, {Author: who}}
		}, func(err error) bool {
			var c *Conflict
			return errors.As(err, &c) && c.Draft == "pages/about"
		}},
		{"the host changed a file", func(t *testing.T, s *Site, url string) []PublishOptions {
			if _, err := s.Save("pages/about", []repo.Change{put("about.md", "about v2")}, who); err != nil {
				t.Fatal(err)
			}
			upstream(t, url, "about.md", "about elsewhere")
			return []PublishOptions{{Author: who}, {Author: who}}
		}, func(err error) bool {
			var c *Conflict
			return errors.As(err, &c) && c.Draft == "pages/about"
		}},
		{"a draft moved", func(t *testing.T, s *Site, _ string) []PublishOptions {
			if _, err := s.Save("pages/about", []repo.Change{put("about.md", "about v2")}, who); err != nil {
				t.Fatal(err)
			}
			stale := plumbing.NewHash("5555555555555555555555555555555555555555")
			return []PublishOptions{{Author: who}, {Author: who, ExpectTip: stale}}
		}, func(err error) bool { return errors.Is(err, ErrDraftMoved) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := testgit.New(t)
			url := seedSite(t, srv)
			s := device(t, url)
			if _, err := s.Save("posts/hello", []repo.Change{put("posts/hello.md", "hello v2")}, who); err != nil {
				t.Fatal(err)
			}
			opts := tc.setup(t, s, url)
			before := originMain(t, srv)
			_, err := s.PublishBatch(context.Background(), []string{"posts/hello", "pages/about"}, opts)
			if !tc.check(err) {
				t.Fatalf("PublishBatch = %v", err)
			}
			if originMain(t, srv) != before {
				t.Fatal("a refused batch moved the publish branch")
			}
			if _, ok, _ := s.localTip("posts/hello"); !ok {
				t.Fatal("a refused batch dropped a draft")
			}
		})
	}
}

func TestPublishBatchRefusesABadList(t *testing.T) {
	s := device(t, seedSite(t, testgit.New(t)))
	for _, names := range [][]string{nil, {"posts/hello", "posts/hello"}} {
		opts := make([]PublishOptions, len(names))
		if _, err := s.PublishBatch(context.Background(), names, opts); !errors.Is(err, repo.ErrInvalid) {
			t.Fatalf("%v: %v", names, err)
		}
	}
	if _, err := s.PublishBatch(context.Background(), []string{"posts/hello"}, nil); err == nil || !strings.Contains(err.Error(), "options") {
		t.Fatalf("no options: %v", err)
	}
}
