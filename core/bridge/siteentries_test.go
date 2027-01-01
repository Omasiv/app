package bridge

import (
	"os/exec"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/wire"
)

func TestSiteEntries(t *testing.T) {
	var got []wire.CollectionEntries
	mustValue(t, SiteEntries(searchSite(t, "Packing list"), "main", "omasiv"), &got)
	byName := map[string]wire.CollectionEntries{}
	for _, c := range got {
		byName[c.Collection.Name] = c
	}
	posts := byName["posts"]
	if posts.Collection.Label != "Articles" || len(posts.Entries) != 1 || posts.Entries[0].Title != "Packing list" {
		t.Fatalf("posts = %+v", posts)
	}
	if len(posts.TagFields) != 1 || posts.TagFields[0] != "tags" {
		t.Fatalf("tag fields = %v, want tags", posts.TagFields)
	}
	if len(byName["notes"].Entries) != 1 {
		t.Fatalf("notes = %+v", byName["notes"])
	}
	if r := SiteEntries(t.TempDir(), "main", "omasiv"); r.Code == "" {
		t.Fatal("a folder without a clone: want a failure")
	}
}

func TestSiteEntriesNeverUsesTheNetwork(t *testing.T) {
	srv := testgit.New(t)
	url, dir := readSite(t, srv, fstest.MapFS{
		"omasiv.yml": {Data: []byte(bulkConfig)}, "content/posts/a.md": {Data: []byte("---\ntitle: Packing\n---\n")},
	}), filepath.Join(t.TempDir(), "clone.git")
	for _, args := range [][]string{
		{"clone", "-q", "--bare", "--filter=blob:none", url, dir},
		{"-C", dir, "fetch", "-q", "--filter=blob:none", "origin", "+refs/heads/*:refs/remotes/origin/*"},
	} {
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	// The settings are fetched, and the post is not.
	if r := Collections(dir, "main", "omasiv", "", ""); r.Code != "" {
		t.Fatal(r.Message)
	}
	before := srv.Requests()
	var got []wire.CollectionEntries
	mustValue(t, SiteEntries(dir, "main", "omasiv"), &got)
	for _, c := range got {
		if c.Collection.Name == "posts" && (len(c.Entries) != 1 || c.Entries[0].Title != "a") {
			t.Fatalf("posts = %+v, want the slug for a title", c.Entries)
		}
	}
	if n := srv.Requests() - before; n != 0 {
		t.Errorf("%d network requests, want none", n)
	}
}
