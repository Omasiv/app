package api

import (
	"reflect"
	"testing"
	"testing/fstest"

	"github.com/webxsid/pressroom/core/schema"
)

func TestImageRefs(t *testing.T) {
	c := postsCollection(
		schema.Field{Name: "cover", Type: schema.Image},
		schema.Field{Name: "gallery", Type: schema.List, Of: schema.Image},
	)
	fields := map[string]any{
		"cover":   "/img/cover.png",
		"gallery": []any{"/img/g1.png", "/img/g2.png"},
	}
	body := "![a](/img/a.png) text ![b](rel/b.jpg \"title\") <img src=\"/img/c.webp\" alt=\"\"> <img class='x' src='/img/d.gif'>\n" +
		"[link](/not-an-image) ![e](https://x.test/e.png) ![dup](/img/a.png) ![t]({{ .x }}/t.png) ![v](/img/$v.png)"
	want := []string{
		"/img/a.png",
		"rel/b.jpg",
		"/img/c.webp",
		"/img/d.gif",
		"/img/cover.png",
		"/img/g1.png",
		"/img/g2.png",
	}
	got := imageRefs(c, fields, body)
	// https refs are kept out by the scan, not here; drop it for the comparison.
	var local []string
	for _, r := range got {
		if r != "https://x.test/e.png" {
			local = append(local, r)
		}
	}
	if !reflect.DeepEqual(local, want) {
		t.Errorf("imageRefs = %v, want %v", local, want)
	}
}

func TestScanImageRefs(t *testing.T) {
	site := fstest.MapFS{
		"static/images/a.png":   {Data: []byte("x")},
		"static/img/my pic.png": {Data: []byte("x")},
		"content/posts/p1.md": {Data: []byte("---\ntitle: P\n---\n" +
			"![](/images/a.png) ![](/images/gone.png) ![](/img/my%20pic.png) ![](/images/a.png?v=2) ![](/cdn/remote.png) ![](https://x.test/y.png) ![](rel.png)\n")},
	}
	sch := schema.Schema{
		Collections: []schema.Collection{
			postsCollection(schema.Field{Name: "title", Type: schema.String}),
		},
		Media: []schema.Media{
			{Name: "m", Input: "static/images", Output: "/images", Storage: schema.StorageRepo},
			{Name: "cdn", Output: "/cdn", Storage: schema.StorageS3},
		},
	}
	scan := scanImageRefs(site, sch, listsOf(t, site, sch))
	var missing []string
	for _, m := range scan.Missing {
		if m.Check != "missingImage" || m.Ref == nil || m.Ref.Path != "content/posts/p1.md" {
			t.Errorf("issue = %+v", m)
		}
		missing = append(missing, m.Detail)
	}
	if !reflect.DeepEqual(missing, []string{"/images/gone.png", "rel.png"}) {
		t.Errorf("missing = %v", missing)
	}
	if n := len(scan.UsedBy["static/images/a.png"]); n != 1 {
		t.Errorf("UsedBy a.png = %d entries, want 1", n)
	}
	if n := len(scan.UsedBy["static/img/my pic.png"]); n != 1 {
		t.Errorf("UsedBy my pic.png = %d entries, want 1", n)
	}
}

func TestImageRefsIgnoresNonImages(t *testing.T) {
	c := postsCollection()
	body := "![real](/img/real.png)\n" +
		"```md\n![](example.png)\n```\n" +
		"~~~\n![](tilde.png)\n~~~\n" +
		"Use `![](inline.png)` like so. <!-- ![](old.png) -->\n" +
		"<!--\n![](multi.png)\n-->\n" +
		"![spaced](<my pic.png>) ![a](~/assets/x.png) ![b](@assets/y.png)\n"
	want := []string{"/img/real.png", "my pic.png"}
	if got := imageRefs(c, nil, body); !reflect.DeepEqual(got, want) {
		t.Errorf("imageRefs = %v, want %v", got, want)
	}
}

func listsOf(t *testing.T, site fstest.MapFS, sch schema.Schema) []EntryList {
	t.Helper()
	var out []EntryList
	for _, c := range sch.Collections {
		l, err := listEntries(site, c, nil, maxEntries)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, l)
	}
	return out
}

func TestScanImageRefsCountsUnreadableEntries(t *testing.T) {
	site := fstest.MapFS{
		"content/posts/ok.md":  {Data: []byte("---\ntitle: A\n---\nbody\n")},
		"content/posts/bad.md": {Data: []byte("---\ntitle: [unclosed\n---\nbody\n")},
	}
	sch := schema.Schema{Collections: []schema.Collection{postsCollection()}}
	if got := scanImageRefs(site, sch, listsOf(t, site, sch)).Skipped; got != 1 {
		t.Errorf("Skipped = %d, want 1", got)
	}
}
