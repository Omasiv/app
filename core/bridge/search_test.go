package bridge

import (
	"encoding/json"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/wire"
)

func searchSite(t *testing.T, title string) string {
	t.Helper()
	return cloneFor(t, readSite(t, testgit.New(t), fstest.MapFS{
		"omasiv.yml":         {Data: []byte(strings.Replace(bulkConfig, "name: posts\n", "name: posts\n    label: Articles\n", 1))},
		"content/posts/a.md": {Data: []byte("---\ntitle: " + title + "\ntags: [packing]\n---\nText.\n")},
		"content/notes/n.md": {Data: []byte("---\ntitle: Note\n---\nAbout packing.\n")},
	}))
}

func TestSearchFindsPostsAndRefusesBadQueries(t *testing.T) {
	dir := searchSite(t, "Packing list")
	search := func(collection string) (p wire.SearchPage) {
		mustValue(t, Search(dir, "main", "omasiv", "", "", "packing", collection, 0), &p)
		return p
	}
	all := search("")
	if len(all.Hits) != 2 || all.Hits[0].Title != "Packing list" || all.Hits[0].Ref.Collection != "posts" || all.Hits[0].Tags[0] != "packing" {
		t.Fatalf("hits = %+v", all.Hits)
	}
	if one := search("notes"); len(one.Hits) != 1 || one.Hits[0].Title != "Note" {
		t.Fatalf("in one collection = %+v", one.Hits)
	}
	if r := Search(dir, "main", "omasiv", "", "", strings.Repeat("a", 201), "", 0); r.Code != "invalid" {
		t.Fatalf("a long query: code = %q, want invalid", r.Code)
	}
}

func TestSearchSitesReadsOnlyThisDevice(t *testing.T) {
	read := searchSite(t, "Packing list")
	// A clone that holds the settings and no posts, as one from before full clones can.
	srv := testgit.New(t)
	url, fresh := readSite(t, srv, fstest.MapFS{
		"omasiv.yml": {Data: []byte(bulkConfig)}, "content/posts/a.md": {Data: []byte("---\ntitle: Packing\n---\n")},
	}), filepath.Join(t.TempDir(), "clone.git")
	for _, args := range [][]string{
		{"clone", "-q", "--bare", "--filter=blob:none", url, fresh},
		{"-C", fresh, "fetch", "-q", "--filter=blob:none", "origin", "+refs/heads/*:refs/remotes/origin/*"},
	} {
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	if r := Collections(fresh, "main", "omasiv", "", ""); r.Code != "" {
		t.Fatal(r.Message)
	}
	before := srv.Requests()
	sites, err := json.Marshal([]wire.SearchSite{
		{ID: "read", Dir: read, Branch: "main", Prefix: "omasiv"}, {ID: "fresh", Dir: fresh, Branch: "main", Prefix: "omasiv"},
		{ID: "none", Dir: t.TempDir(), Branch: "main", Prefix: "omasiv"},
	})
	if err != nil {
		t.Fatal(err)
	}
	var got wire.SitesSearchPage
	mustValue(t, SearchSites(string(sites), "packing", 0), &got)
	if len(got.Hits) != 2 || got.Hits[0].SiteID != "read" || got.Hits[0].Collection != "Articles" || got.Hits[1].Hit.Title != "Note" {
		t.Fatalf("hits = %+v", got.Hits)
	}
	if len(got.Gaps) != 2 || got.Gaps[0].SiteID != "fresh" || got.Gaps[0].Reason != "notLocal" || got.Gaps[0].Skipped != 1 || got.Gaps[1].Reason != "failed" {
		t.Fatalf("gaps = %+v", got.Gaps)
	}
	if n := srv.Requests() - before; n != 0 {
		t.Errorf("%d network requests, want none", n)
	}
	if r := SearchSites("nonsense", "x", 0); r.Code != "invalid" {
		t.Fatalf("bad sites: code = %q", r.Code)
	}
}
