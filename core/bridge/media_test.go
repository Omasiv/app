package bridge

import (
	"testing"
	"testing/fstest"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/wire"
)

const mediaConfig = `version: 1
media:
  - name: default
    input: static/images
    output: /images
collections:
  - name: posts
    path: content/posts
    filename: "{slug}.md"
    url: /blog/{slug}/
    fields:
      - {name: title, type: string}
      - {name: cover, type: image}
`

// mediaSite is a site with two images, one of them the cover of hello.
func mediaSite(t *testing.T) string {
	t.Helper()
	files := fstest.MapFS{
		"omasiv.yml":              {Data: []byte(mediaConfig)},
		"static/images/cover.jpg": {Data: []byte("c")},
		"static/images/spare.png": {Data: []byte("s")},
		"content/posts/hello.md":  {Data: []byte("---\ntitle: Hello\ncover: /images/cover.jpg\n---\nText.\n")},
	}
	return cloneFor(t, readSite(t, testgit.New(t), files))
}

func TestMediaLibraryListsTheSiteWithItsUsage(t *testing.T) {
	dir := mediaSite(t)
	var p wire.MediaLibraryPage
	mustValue(t, MediaLibrary(dir, "main", "omasiv", "", "", "", "", "", "", 0), &p)
	if len(p.Assets) != 2 {
		t.Fatalf("assets = %+v", p.Assets)
	}
	var cover, spare wire.MediaAsset
	for _, a := range p.Assets {
		switch a.Path {
		case "static/images/cover.jpg":
			cover = a
		case "static/images/spare.png":
			spare = a
		}
	}
	if cover.URL != "/images/cover.jpg" || cover.Kind != "image" || len(cover.Usage) != 1 || cover.Usage[0].Path != "content/posts/hello.md" {
		t.Fatalf("cover = %+v", cover)
	}
	if len(spare.Usage) != 0 {
		t.Fatalf("spare = %+v; nothing uses it", spare)
	}
	if len(p.Statuses) != 0 {
		t.Fatalf("statuses = %+v; a site with only repository media has no S3 targets", p.Statuses)
	}
}

func TestMediaLibraryPagesAndFiltersOverTheBridge(t *testing.T) {
	dir := mediaSite(t)
	var first wire.MediaLibraryPage
	mustValue(t, MediaLibrary(dir, "main", "omasiv", "", "", "", "", "", "", 1), &first)
	if len(first.Assets) != 1 || first.NextCursor == "" {
		t.Fatalf("first page = %+v", first)
	}
	var second wire.MediaLibraryPage
	mustValue(t, MediaLibrary(dir, "main", "omasiv", "", "", "", "", "", first.NextCursor, 1), &second)
	if len(second.Assets) != 1 || second.Assets[0].ID == first.Assets[0].ID || second.NextCursor != "" {
		t.Fatalf("second page = %+v", second)
	}
	var none wire.MediaLibraryPage
	mustValue(t, MediaLibrary(dir, "main", "omasiv", "", "", "", "", "pdf", "", 0), &none)
	if len(none.Assets) != 0 {
		t.Fatalf("pdf filter = %+v", none.Assets)
	}
}

func TestMediaLibraryRefusesAMalformedIdentityList(t *testing.T) {
	dir := mediaSite(t)
	if r := MediaLibrary(dir, "main", "omasiv", "", "", "{not json", "", "", "", 0); r.Code != "invalid" {
		t.Fatalf("code = %q (%s), want invalid", r.Code, r.Message)
	}
}
