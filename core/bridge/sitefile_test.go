package bridge

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/wire"
)

const siteFilesConfig = readConfig + `media:
  - {name: images, input: public/images, output: /images}
files:
  - {name: about, label: About, path: content/about.md, fields: [{name: title, type: string}, {name: body, type: markdown}]}
  - {name: nav, label: Navigation, path: data/nav.yml}
`

func siteFileSite() fstest.MapFS {
	files := readFiles()
	files["omasiv.yml"] = &fstest.MapFile{Data: []byte(siteFilesConfig)}
	files["content/about.md"] = &fstest.MapFile{Data: []byte("---\ntitle: About\n---\nMe.\n")}
	files["data/nav.yml"] = &fstest.MapFile{Data: []byte("title: Menu\nnav:\n  - title: Home\n    href: /\nsocial:\n  # mine\n  a: b\n")}
	return files
}

func TestSiteFilesAreListedOpenedAndSaved(t *testing.T) {
	dir := cloneFor(t, readSite(t, testgit.New(t), siteFileSite()))
	var list []wire.SiteFile
	mustValue(t, SiteFiles(dir, "main", "omasiv", "", ""), &list)
	if len(list) != 2 || list[0].Name != "about" || list[0].IsData || list[1].Label != "Navigation" || !list[1].IsData {
		t.Fatalf("files = %+v", list)
	}
	var nav wire.SiteFileContent
	mustValue(t, SiteFile(dir, "main", "omasiv", "", "", "nav"), &nav)
	if !strings.Contains(nav.Fields, `"href"`) || len(nav.Entry.Locked) != 1 || nav.Entry.Locked[0] != (wire.Locked{Key: "social", Why: "comments"}) {
		t.Fatalf("nav = %+v", nav)
	}
	saved := savedOf(t, SaveSiteFile(dir, "main", "omasiv", "", "", "nav", nav.Entry.Base,
		`{"nav":[{"title":"Home","href":"/"},{"title":"Blog","href":"/blog"}]}`, "", "", false, writeName, writeEmail))
	if saved.Draft != "_files/nav" {
		t.Fatalf("saved = %+v", saved)
	}
	mustValue(t, SiteFile(dir, "main", "omasiv", "", "", "nav"), &nav)
	if nav.Entry.Source != "draft" || nav.Entry.Base != saved.Rev || !strings.Contains(nav.Entry.FieldsJSON, "/blog") {
		t.Fatalf("after the save: %+v", nav.Entry)
	}
	var drafts []wire.Draft
	mustValue(t, Drafts(dir, "main", "omasiv", "", ""), &drafts)
	if len(drafts) != 1 || len(drafts[0].Touched) != 1 || drafts[0].Touched[0] != "data/nav.yml" {
		t.Fatalf("drafts = %+v", drafts)
	}
	for _, name := range []string{"", "none", "../x"} {
		if r := SiteFile(dir, "main", "omasiv", "", "", name); r.Code != wire.CodeNotFound {
			t.Errorf("%q: code = %q", name, r.Code)
		}
	}
}

func TestMediaAddToEntryTakesASiteFile(t *testing.T) {
	dir := cloneFor(t, readSite(t, testgit.New(t), siteFileSite()))
	var about wire.SiteFileContent
	mustValue(t, SiteFile(dir, "main", "omasiv", "", "", "about"), &about)
	root, file := uploadFolder(t)
	var added wire.MediaAdded
	mustValue(t, MediaAddToEntry(dir, "main", "omasiv", "", "", "", root, file, "", "", "", "", "about", about.Entry.Base, false,
		writeName, writeEmail), &added)
	if added.Draft != "_files/about" || added.Rev == "" {
		t.Fatalf("added = %+v", added)
	}
	mustValue(t, SiteFile(dir, "main", "omasiv", "", "", "about"), &about)
	if about.Entry.Source != "draft" || about.Entry.Base != added.Rev {
		t.Fatalf("after the picture: %+v", about.Entry)
	}
}

// Files found from the generator are listed from a clone that has none of their contents yet.
func TestSiteFilesAreFetchedToBeFound(t *testing.T) {
	url := readSite(t, testgit.New(t), fstest.MapFS{
		"_config.yml":                {Data: []byte("title: Blog\n")},
		"_data/nav.yml":              {Data: []byte("main:\n  - a\n")},
		"_posts/2026-01-01-hello.md": {Data: []byte("---\ntitle: Hello\n---\n")},
	})
	dir := filepath.Join(t.TempDir(), "clone.git")
	for _, args := range [][]string{
		{"clone", "-q", "--bare", "--filter=blob:none", url, dir},
		{"-C", dir, "fetch", "-q", "--filter=blob:none", "origin", "+refs/heads/*:refs/remotes/origin/*"},
	} {
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	var list []wire.SiteFile
	mustValue(t, SiteFiles(dir, "main", "omasiv", "", ""), &list)
	if len(list) != 2 || list[0].Path != "_config.yml" || list[1].Path != "_data/nav.yml" {
		t.Fatalf("files = %+v", list)
	}
}

// A file the config names and the site does not have is made by its first save, and is on the site once published.
func TestAMissingSiteFileIsMadeAndPublished(t *testing.T) {
	files := siteFileSite()
	delete(files, "content/about.md")
	dir := cloneFor(t, readSite(t, testgit.New(t), files))
	var about wire.SiteFileContent
	mustValue(t, SiteFile(dir, "main", "omasiv", "", "", "about"), &about)
	if about.Entry.ReadOnly || about.Entry.Source != "" || len(about.Notes) != 1 {
		t.Fatalf("about = %+v", about)
	}
	saved := savedOf(t, SaveSiteFile(dir, "main", "omasiv", "", "", "about", about.Entry.Base, `{"title":"About"}`, "", "Me.\n", true, writeName, writeEmail))
	saved = savedOf(t, SaveSiteFile(dir, "main", "omasiv", "", "", "about", saved.Rev, "", "", "You.\n", true, writeName, writeEmail))
	if p := Publish(dir, "main", "omasiv", "", "", "", "", saved.Draft, "Add the page", "", "", writeName, writeEmail); p.Code != "" {
		t.Fatalf("publish: %s %s", p.Code, p.Message)
	}
	mustValue(t, SiteFile(dir, "main", "omasiv", "", "", "about"), &about)
	if about.Entry.Source != "main" || about.Entry.Body != "You.\n" || !strings.Contains(about.Entry.FieldsJSON, "About") {
		t.Fatalf("after publishing: %+v", about.Entry)
	}
}
