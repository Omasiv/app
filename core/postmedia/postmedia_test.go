package postmedia

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

// png is the start of a PNG file: enough for the content type to be image/png.
var png = []byte("\x89PNG\r\n\x1a\n" + strings.Repeat("x", 64))

func TestImagesKeepsTheFirstFourInOrderOnce(t *testing.T) {
	body := []byte("![A](a.png) text ![A again](a.png)\n![B](b.jpg \"title\") ![C](c.png)\n![D](d.png)\n![E](e.png) ![data](data:image/png;base64,xx)")
	got := Images(body)
	if len(got) != MaxImages {
		t.Fatalf("images = %+v, want %d", got, MaxImages)
	}
	want := []string{"a.png", "b.jpg", "c.png", "d.png"}
	for i, im := range got {
		if im.Src != want[i] {
			t.Fatalf("image %d = %q, want %q", i, im.Src, want[i])
		}
	}
}

func TestAltTextDropsAFileNameStandingInForIt(t *testing.T) {
	got := Images([]byte("![my_long_photo_name_2026](my_long_photo_name_2026.png) ![A lovely view](view.png) ![view](view.png)"))
	if got[0].Alt != "" || got[1].Alt != "A lovely view" {
		t.Fatalf("alt texts = %+v", got)
	}
}

func TestAltTextDropsAFileNameWrittenAsWords(t *testing.T) {
	got := Images([]byte("![screenshot 2026 12 30 at 13 23 26](/images/screenshot-2026-12-30-at-13-23-26.png) ![A red door](/images/door.png)"))
	if got[0].Alt != "" || got[1].Alt != "A red door" {
		t.Fatalf("alt texts = %+v", got)
	}
}

func TestProblemsSayWhichImagesWillBeLeftOut(t *testing.T) {
	site := fstest.MapFS{
		"ok.png":  {Data: png},
		"big.png": {Data: []byte(strings.Repeat("x", 2000))},
	}
	imgs := []Image{{Src: "ok.png"}, {Src: "missing.png"}, {Src: "big.png"}, {Src: "https://example.com/x.png"}}
	got, err := Problems(site, nil, "content/posts/a.md", imgs, 1000)
	if err != nil {
		t.Fatal(err)
	}
	if got[0] != "" || !strings.Contains(got[1], "isn't in the site") || !strings.Contains(got[2], "over") || got[3] != "" {
		t.Fatalf("problems = %q", got)
	}
}

func TestFetchReadsFromTheSiteAndSkipsWhatItCannotUse(t *testing.T) {
	site := fstest.MapFS{
		"content/posts/pic.png":   {Data: png},
		"static/shared.png":       {Data: png},
		"content/posts/notes.txt": {Data: []byte("plain text")},
	}
	imgs := []Image{{Src: "pic.png", Alt: "A"}, {Src: "shared.png"}, {Src: "notes.txt"}, {Src: "gone.png"}}
	out, skipped, err := Fetch(context.Background(), nil, site, nil, "content/posts/a.md", imgs, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 2 || out[0].MIME != "image/png" || out[0].Alt != "A" {
		t.Fatalf("fetched = %+v", out)
	}
	if len(skipped) != 2 || !strings.Contains(LeftOut(skipped), "2 images were left out") {
		t.Fatalf("skipped = %q", skipped)
	}
}

func TestFetchReadsAnImageAtAWebAddress(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(png)
	}))
	defer srv.Close()
	out, skipped, err := Fetch(context.Background(), srv.Client(), nil, nil, "content/posts/a.md",
		[]Image{{Src: srv.URL + "/p.png"}}, 1<<20)
	if err != nil || len(skipped) != 0 || len(out) != 1 || out[0].MIME != "image/png" {
		t.Fatalf("remote fetch = %+v, skipped %q, %v", out, skipped, err)
	}
}

func TestFetchRefusesOtherSchemesAndHugeDownloads(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(png)
	}))
	defer srv.Close()
	_, skipped, err := Fetch(context.Background(), srv.Client(), nil, nil, "a.md",
		[]Image{{Src: "file:///etc/passwd"}, {Src: srv.URL + "/p.png"}}, 16)
	if err != nil || len(skipped) != 2 {
		t.Fatalf("skipped = %q, %v; want the scheme and the size refused", skipped, err)
	}
}

func TestThumbIsTheFirstImageFieldInTheSite(t *testing.T) {
	site := fstest.MapFS{"static/cover.png": {Data: png}, "hero.png": {Data: png}}
	got, err := Thumb(site, nil, map[string]any{"cover": "cover.png", "image": "https://x/y.png"}, 1<<20)
	if err != nil || got != "static/cover.png" {
		t.Fatalf("thumb = %q, %v", got, err)
	}
	if got, _ := Thumb(site, nil, map[string]any{"image": "missing.png"}, 1<<20); got != "" {
		t.Fatalf("a missing thumb = %q", got)
	}
}

func TestEnsureRunsBeforeAFileIsRead(t *testing.T) {
	site := fstest.MapFS{"pic.png": {Data: png}}
	var asked []string
	ensure := func(paths ...string) error {
		asked = append(asked, paths...)
		return nil
	}
	if _, _, err := Fetch(context.Background(), nil, site, ensure, "a.md", []Image{{Src: "pic.png"}}, 1<<20); err != nil {
		t.Fatal(err)
	}
	if len(asked) == 0 {
		t.Fatal("the files were read without being ensured")
	}
}

func TestImagesReadsAPathInAngleBracketsWithItsSpaces(t *testing.T) {
	got := Images([]byte("![Two people](</images/Two Words/a.png>) ![A red door](</images/b.png> \"title\") ![The sea](c<d.png)"))
	want := []Image{{Src: "/images/Two Words/a.png", Alt: "Two people"}, {Src: "/images/b.png", Alt: "A red door"}, {Src: "c<d.png", Alt: "The sea"}}
	if !slices.Equal(got, want) {
		t.Fatalf("images = %+v, want %+v", got, want)
	}
}
