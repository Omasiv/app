package links

import (
	"context"
	"errors"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
	coresite "github.com/Omasiv/app/core/site"
	"github.com/go-git/go-git/v5/plumbing"
)

const tripPath = "content/posts/trip.md"

const tripPost = `---
title: Trip
---
See [packing](/blog/sping-packing/#lists) and [lists](/blog/spring-packing/#the-list).
Out: [gone](https://gone.example/a), [moved](https://moved.example/), [fine](https://fine.example/) and [odd](https://odd.example/).
Again [gone](https://gone.example/a).
`

func tripSite(drafts ...coresite.View) content.Snapshot {
	return content.Snapshot{Rev: "1111111111111111111111111111111111111111", Drafts: drafts, Main: fstest.MapFS{
		"omasiv.yml":                      {Data: []byte(siteYAML)},
		tripPath:                          {Data: []byte(tripPost)},
		"content/posts/spring-packing.md": {Data: []byte("---\ntitle: Spring packing\n---\n## The lists\n\nX.\n\n## Lists\n")},
		"content/posts/other.md":          {Data: []byte("---\ntitle: Other\n---\nX.\n")},
	}}
}

func draftOf(body string) coresite.View {
	return coresite.View{Name: "posts/trip", Tip: plumbing.NewHash("2222222222222222222222222222222222222222"), Touched: []string{tripPath},
		FS: fstest.MapFS{tripPath: {Data: []byte(body)}}}
}

var checkedAt = time.Date(2026, 12, 26, 9, 0, 0, 0, time.UTC)

func tripResults() map[string]Result {
	return map[string]Result{
		"https://gone.example/a": {Status: "broken", Detail: "404", Checked: checkedAt},
		"https://moved.example/": {Status: "moved", To: "https://new.example/", Checked: checkedAt},
		"https://fine.example/":  {Status: "ok", Checked: checkedAt},
		"https://odd.example/":   {Status: "unknown", Checked: checkedAt},
	}
}

func problems(t *testing.T, snap content.Snapshot, ignored map[string]bool) []Problem {
	t.Helper()
	idx, err := Scan(snap)
	if err != nil {
		t.Fatal(err)
	}
	sch, err := schema.Load(snap.Main)
	if err != nil {
		t.Fatal(err)
	}
	return idx.Problems(snap, sch, tripResults(), ignored, checkedAt)
}

func TestProblemsHaveTheirLikelyFix(t *testing.T) {
	got := problems(t, tripSite(), map[string]bool{"https://moved.example/": true})
	want := []struct{ url, status, fix, title string }{
		{"/blog/sping-packing/#lists", "broken", "/blog/spring-packing/#lists", "Spring packing"},
		{"/blog/spring-packing/#the-list", "anchor", "/blog/spring-packing/#the-lists", "#the-lists"},
		{"https://gone.example/a", "broken", "", ""},
		{"https://moved.example/", "moved", "https://new.example/", "https://new.example/"},
		{"https://gone.example/a", "broken", "", ""},
	}
	if len(got) != len(want) {
		t.Fatalf("problems = %+v", got)
	}
	for i, w := range want {
		g := got[i]
		if g.URL != w.url || g.Status != w.status || g.Fix != w.fix || g.FixTitle != w.title || g.Fixed || g.Ignored != (w.status == "moved") {
			t.Errorf("problem %d = %+v, want %+v", i, g, w)
		}
	}
}

func TestALinkTheDraftNoLongerHasIsFixed(t *testing.T) {
	body := strings.Replace(tripPost, "Again [gone](https://gone.example/a)", "Again [here](https://fine.example/)", 1)
	got := problems(t, tripSite(draftOf(body)), nil)
	if got[2].Fixed || !got[4].Fixed {
		t.Fatalf("fixed = %v, %v; want only the second", got[2].Fixed, got[4].Fixed)
	}
	moved := strings.Replace(tripPost, "See [", "First.\n\nSee [", 1)
	for _, p := range problems(t, tripSite(draftOf(moved)), nil) {
		if p.Fixed {
			t.Errorf("%s only moved, and is called fixed", p.URL)
		}
	}
}

func TestToCheckSkipsFreshAndIgnoredAddresses(t *testing.T) {
	idx, err := Scan(tripSite())
	if err != nil {
		t.Fatal(err)
	}
	results := tripResults()
	delete(results, "https://odd.example/")
	old := results["https://fine.example/"]
	old.Checked = checkedAt.Add(-StaleAfter - time.Hour)
	results["https://fine.example/"] = old
	got := idx.ToCheck(results, map[string]bool{"https://odd.example/": true}, checkedAt)
	if len(got) != 1 || got[0] != "https://fine.example/" {
		t.Fatalf("to check = %v", got)
	}
}

// oneStore keeps the last saved body.
type oneStore struct{ body string }

func (s *oneStore) Save(_ string, changes []repo.Change, _ repo.Signature) (plumbing.Hash, error) {
	s.body = string(changes[0].Content)
	return plumbing.NewHash("3333333333333333333333333333333333333333"), nil
}

func (s *oneStore) Revision(string) (fs.FS, error) { return nil, errors.New("not needed") }

func TestFixChangesOnlyTheAddress(t *testing.T) {
	fix := func(snap content.Snapshot, line, col int, old, to string) (string, error) {
		c, err := content.FindCollection(snap.Main, "posts")
		if err != nil {
			t.Fatal(err)
		}
		s := &oneStore{}
		_, err = Fix(s, snap, c, Edit{Ref: content.Ref{Collection: "posts", Path: tripPath}, BodyLine: line, Col: col, Old: old, New: to}, repo.Signature{})
		return s.body, err
	}
	again := problems(t, tripSite(), nil)[4]
	got, err := fix(tripSite(), again.BodyLine, again.Col, again.URL, "https://web.example/(x)")
	if want := strings.Replace(tripPost, "Again [gone](https://gone.example/a)", "Again [gone](https://web.example/%28x%29)", 1); err != nil || got != want {
		t.Fatalf("fixed = %q, %v", got, err)
	}
	// The draft moved the link: the only one of its address is taken, and two are not guessed between.
	moved := tripSite(draftOf(strings.Replace(tripPost, "See [", "First.\n\nSee [", 1)))
	if got, err := fix(moved, 1, 14, "/blog/sping-packing/#lists", "/blog/x/"); err != nil || !strings.Contains(got, "First.\n\nSee [packing](/blog/x/) and") {
		t.Fatalf("moved = %q, %v", got, err)
	}
	var conflict *content.ConflictError
	if _, err := fix(moved, 9, 9, "https://gone.example/a", "/x/"); !errors.As(err, &conflict) || conflict.Kind != content.ConflictStale {
		t.Fatalf("two of one address: err = %v, want stale", err)
	}
	if _, err := fix(tripSite(), again.BodyLine, again.Col, again.URL, "two words"); !errors.Is(err, repo.ErrInvalid) {
		t.Fatalf("a space: err = %v, want invalid", err)
	}
}

func TestAFailedCheckNamesItsLink(t *testing.T) {
	closed := httptest.NewServer(http.NotFoundHandler())
	closed.Close()
	got := checkAll(t, []string{closed.URL + "/a", "//127.0.0.1/b"}, false)
	if got["//127.0.0.1/b"].Status != "unknown" {
		t.Fatalf("an address without a scheme lost its result: %+v", got)
	}
	if got := checkAll(t, []string{closed.URL + "/a"}, true); got[closed.URL+"/a"].Status != "unreachable" {
		t.Fatalf("a link that does not answer lost its result: %+v", got)
	}
}

func TestArchivedCopy(t *testing.T) {
	answer := `{"archived_snapshots":{"closest":{"available":true,"url":"http://web.archive.org/web/2020/https://gone.example/a?x=1"}}}`
	var asked string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = r.URL.Query().Get("url")
		_, _ = w.Write([]byte(answer))
	}))
	t.Cleanup(srv.Close)
	got, err := ArchivedCopy(context.Background(), srv.Client(), srv.URL, "https://gone.example/a?x=1")
	if err != nil || got != "https://web.archive.org/web/2020/https://gone.example/a?x=1" || asked != "https://gone.example/a?x=1" {
		t.Fatalf("copy = %q, %v; asked for %q", got, err, asked)
	}
	answer = `{"archived_snapshots":{}}`
	if _, err := ArchivedCopy(context.Background(), srv.Client(), srv.URL, "https://gone.example/a"); !errors.Is(err, repo.ErrNotFound) {
		t.Fatalf("none: err = %v, want notFound", err)
	}
}
