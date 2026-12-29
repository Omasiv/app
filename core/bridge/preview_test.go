package bridge

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/wire"
)

func previewPlan(t *testing.T, dir, folder, collection, path string) wire.PreviewPlan {
	t.Helper()
	var p wire.PreviewPlan
	mustValue(t, PreviewPrepare(dir, "main", "omasiv", "", "", folder, collection, path), &p)
	return p
}

func previewSite(generator string) fstest.MapFS {
	files := readFiles()
	files[generator] = &fstest.MapFile{Data: []byte("\n")}
	return files
}

func TestPreviewFollowsTheOpenPostsDraft(t *testing.T) {
	dir := cloneFor(t, readSite(t, testgit.New(t), previewSite("hugo.toml")))
	folder := filepath.Join(t.TempDir(), "preview")
	const hello, other = "content/posts/hello.md", "content/posts/other.md"

	p := previewPlan(t, dir, folder, "posts", hello)
	if !p.Supported || p.Generator != "hugo" || p.Argv[0] != "hugo" || len(p.Needs) != 1 || p.Needs[0].Program != "hugo" || p.Page != "/blog/hello/" {
		t.Fatalf("plan = %+v", p)
	}
	for _, post := range []string{hello, other} {
		var e wire.Entry
		mustValue(t, Entry(dir, "main", "omasiv", "", "", "posts", post), &e)
		if r := SaveEntry(dir, "main", "omasiv", "", "", "posts", post, e.Base, "", "", "Typed.\n", true, writeName, writeEmail); r.Code != "" {
			t.Fatalf("save: %s (%s)", r.Code, r.Message)
		}
	}
	typed := func(post string) bool {
		b, err := os.ReadFile(filepath.Join(folder, post))
		if err != nil {
			t.Fatal(err)
		}
		return strings.Contains(string(b), "Typed.")
	}
	previewPlan(t, dir, folder, "posts", hello)
	if !typed(hello) || typed(other) {
		t.Errorf("hello open: hello typed %v, other typed %v", typed(hello), typed(other))
	}
	if p := previewPlan(t, dir, folder, "posts", other); typed(hello) || !typed(other) || p.Page != "/blog/other/" {
		t.Errorf("other open: hello typed %v, other typed %v, page %q", typed(hello), typed(other), p.Page)
	}
	if p := previewPlan(t, dir, folder, "", ""); typed(hello) || typed(other) || p.Page != "" {
		t.Errorf("no post open: %+v", p)
	}
}

// A single file of the site has no collection (ADR 0248), so no address is known for it.
func TestPreviewOfASingleFileOpensTheFrontPage(t *testing.T) {
	files := previewSite("hugo.toml")
	files["data/nav.yml"] = &fstest.MapFile{Data: []byte("a: 1\n")}
	dir := cloneFor(t, readSite(t, testgit.New(t), files))
	if p := previewPlan(t, dir, filepath.Join(t.TempDir(), "p"), "", "data/nav.yml"); !p.Supported || p.Page != "" {
		t.Errorf("plan = %+v", p)
	}
}

func TestPreviewSaysWhatItCannotDo(t *testing.T) {
	srv := testgit.New(t)
	dir := cloneFor(t, readSite(t, srv, previewSite(".eleventy.js")))
	p := previewPlan(t, dir, filepath.Join(t.TempDir(), "p"), "", "")
	if !p.Supported || len(p.Argv) != 0 || len(p.Needs) != 2 || len(p.Limits) != 1 || p.Limits[0].Kind != "network" {
		t.Errorf("Eleventy without its packages: %+v", p)
	}
	if r := PreviewPrepare(dir, "main", "omasiv", "", "", "not/absolute", "", ""); r.Code != wire.CodeInvalid {
		t.Errorf("a relative folder: code %q", r.Code)
	}
}

func TestPreviewOfAnUnknownGeneratorWritesNothing(t *testing.T) {
	dir := cloneFor(t, readSite(t, testgit.New(t), readFiles()))
	folder := filepath.Join(t.TempDir(), "p")
	if p := previewPlan(t, dir, folder, "", ""); p.Supported || p.Generator != "" {
		t.Errorf("plan = %+v", p)
	}
	if _, err := os.Stat(folder); !os.IsNotExist(err) {
		t.Errorf("the folder was made: %v", err)
	}
}
