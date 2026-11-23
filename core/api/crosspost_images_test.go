package api

import (
	"context"
	"maps"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/webxsid/pressroom/core/internal/fakemasto"
)

func TestPostImages(t *testing.T) {
	data := []byte("---\ntitle: T\n---\n\nText.\n\n" +
		"![img_6967-20261123t023406-959695ec](https://cdn.example.com/2026/img_6967-20261123t023406-959695ec.webp)\n\n" +
		"![The Thar desert](/images/desert.png \"title\")\n\n" +
		"![The Thar desert](/images/desert.png)\n\n" +
		"![](a.png) ![](b.png) ![](c.png)\n")
	got := postImages(data)
	want := []postImage{
		{Src: "https://cdn.example.com/2026/img_6967-20261123t023406-959695ec.webp"},
		{Src: "/images/desert.png", Alt: "The Thar desert"},
		{Src: "a.png"},
		{Src: "b.png"},
	}
	if len(got) != len(want) {
		t.Fatalf("images = %+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("image %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestPostBodyTextDropsImages(t *testing.T) {
	got := postBodyText(
		[]byte("Before.\n\n![img_1-abc](https://x.example/img_1-abc.webp)\n\nAfter."),
	)
	if got != "Before.\n\nAfter." {
		t.Fatalf("text = %q", got)
	}
}

// A PNG's magic bytes are enough for content sniffing.
const tinyPNG = "\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01\x00\x00\x00\x01\x08\x06\x00\x00\x00"

func TestFediversePostAttachesImages(t *testing.T) {
	files := maps.Clone(contentFiles)
	files[helloPath] = "---\ntitle: Hello\ndate: 2026-01-05\n---\n\nHello body.\n\n![A dune at dusk](/images/dune.png)\n\n![missing](/images/gone.png)\n"
	files["static/images/dune.png"] = tinyPNG
	srv, url := seedFiles(t, files)
	_ = srv
	f := fakemasto.New()
	s := fediverseService(t, f, t.TempDir(), newFakeStore())
	ctx := context.Background()
	site, err := s.AddSite(ctx, url, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	x := signInFediverse(t, s, f)
	if _, err := s.SaveFediverseSettings(ctx, site.ID, fediverseInput(x)); err != nil {
		t.Fatal(err)
	}
	pushHeld(t, s, site.ID)
	prev, err := s.PreviewFediversePost(ctx, site.ID, helloRef)
	if err != nil {
		t.Fatal(err)
	}
	post, err := s.PostEntryToFediverse(ctx, site.ID, helloRef, FediversePostInput{Text: prev.Text})
	if err != nil {
		t.Fatal(err)
	}
	if post.LeftOut != "1 image was left out: gone.png (not found in the site)." {
		t.Fatalf("left out = %q", post.LeftOut)
	}
	ps := f.Posts()
	if len(ps) != 1 || len(ps[0].Media) != 1 || ps[0].Media[0] != "A dune at dusk" {
		t.Fatalf("posts = %+v", ps)
	}
}

func TestImageWarnings(t *testing.T) {
	site := fstest.MapFS{
		"static/images/dune.png": {Data: []byte(tinyPNG)},
		"static/images/big.png":  {Data: make([]byte, maxBlueskyImage+1)},
	}
	got := imageWarnings(site, "content/posts/hello.md", []postImage{
		{Src: "/images/dune.png"},
		{Src: "/images/big.png"},
		{Src: "/images/gone.png"},
		{Src: "https://cdn.example.com/x.webp"},
	}, maxBlueskyImage)
	want := []string{
		"big.png is over 1 MB and will be left out",
		"gone.png isn't in the site and will be left out",
	}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("warnings = %q", got)
	}
}

func TestPhotoURL(t *testing.T) {
	site, entry := "https://blog.example.com/", "https://blog.example.com/notes/081029/"
	for src, want := range map[string]string{
		"https://cdn.example.com/a.webp": "https://cdn.example.com/a.webp",
		"/images/b.png":                  "https://blog.example.com/images/b.png",
		"/static/images/b.png":           "https://blog.example.com/images/b.png",
		"c.png":                          "https://blog.example.com/notes/081029/c.png",
		"../d.png":                       "https://blog.example.com/notes/d.png",
		"ftp://x/e.png":                  "",
	} {
		if got := photoURL(site, entry, src); got != want {
			t.Errorf("photoURL(%q) = %q, want %q", src, got, want)
		}
	}
	if got := photoURL("", entry, "/images/b.png"); got != "" {
		t.Errorf("no site address: %q", got)
	}
}
