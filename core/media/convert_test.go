package media

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"io/fs"
	"strings"
	"testing"
	"time"

	"github.com/Omasiv/app/core/repo"
)

// entryWithLogo is a post whose cover and body use a PNG logo.
const entryWithLogo = "---\ntitle: Hello\ncover: /images/logo.png\n---\nSee ![logo](/images/logo.png) and [the page](/blog/other/).\n"

func TestTranscodeWritesJPEGAndPNG(t *testing.T) {
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 5, 3))); err != nil {
		t.Fatal(err)
	}
	out, w, h, err := Transcode(b.Bytes(), ".jpg")
	if err != nil || w != 5 || h != 3 || Sniff(out) != "jpeg" {
		t.Fatalf("jpeg: sniff %q, %dx%d, err %v", Sniff(out), w, h, err)
	}
	out, _, _, err = Transcode(out, ".png")
	if err != nil || Sniff(out) != "png" {
		t.Fatalf("png: sniff %q, err %v", Sniff(out), err)
	}
	if _, _, _, err := Transcode([]byte("not an image"), ".jpg"); err == nil {
		t.Fatal("text was transcoded")
	}
	if _, _, _, err := Transcode(b.Bytes(), ".gif"); err != ErrConvertTo {
		t.Fatalf("to gif: err = %v, want ErrConvertTo", err)
	}
}

func TestConvertKeepsTheOriginalAndDraftsTheEntriesThatUseIt(t *testing.T) {
	s := baseSite(t, map[string][]byte{
		"static/images/logo.png": pngFile(t),
		"content/posts/hello.md": []byte(entryWithLogo),
	})
	res, err := Convert(context.Background(), Target{Site: s}, liveSnap(t, s), "static/images/logo.png", ".jpg", author, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if res.Ref.Path != "static/images/logo.jpg" || res.Ref.URL != "/images/logo.jpg" {
		t.Fatalf("ref = %+v", res.Ref)
	}
	snap := liveSnap(t, s)
	if _, err := fs.Stat(snap.Main, "static/images/logo.png"); err != nil {
		t.Fatalf("the original was removed: %v", err)
	}
	if _, err := fs.Stat(snap.Main, "static/images/logo.jpg"); err != nil {
		t.Fatalf("the copy is not on the publish branch: %v", err)
	}
	if len(res.Entries) != 1 || res.Entries[0].Path != "content/posts/hello.md" || res.Entries[0].Draft == "" {
		t.Fatalf("entries = %+v; the entry is drafted, not changed on the branch", res.Entries)
	}
	pub, _ := fs.ReadFile(snap.Main, "content/posts/hello.md")
	if !strings.Contains(string(pub), "/images/logo.png") {
		t.Fatalf("the publish branch's entry changed:\n%s", pub)
	}
	var drafted []byte
	for _, d := range snap.Drafts {
		if d.Name == res.Entries[0].Draft {
			drafted, _ = fs.ReadFile(d.FS, "content/posts/hello.md")
		}
	}
	text := string(drafted)
	if !strings.Contains(text, "cover: /images/logo.jpg") || !strings.Contains(text, "![logo](/images/logo.jpg)") {
		t.Fatalf("the draft does not point at the copy:\n%s", text)
	}
	if !strings.Contains(text, "[the page](/blog/other/)") || !strings.Contains(text, "title: Hello") {
		t.Fatalf("the draft lost other content:\n%s", text)
	}
}

func TestConvertLeavesAnEntryThatHasADraftAlone(t *testing.T) {
	s := baseSite(t, map[string][]byte{
		"static/images/logo.png": pngFile(t),
		"content/posts/hello.md": []byte(entryWithLogo),
	})
	// The author has a draft of hello that still uses the logo.
	if _, err := s.Save("posts/hello", []repo.Change{{Path: "content/posts/hello.md", Content: []byte(entryWithLogo + "Draft.\n")}}, author); err != nil {
		t.Fatal(err)
	}
	res, err := Convert(context.Background(), Target{Site: s}, liveSnap(t, s), "static/images/logo.png", ".jpg", author, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Entries) != 0 || len(res.Skipped) != 1 || res.Skipped[0].Path != "content/posts/hello.md" {
		t.Fatalf("entries = %+v, skipped = %+v; an entry with a draft is reported, not written", res.Entries, res.Skipped)
	}
}

func TestConvertRefusesAnotherFormatAndTheSameOne(t *testing.T) {
	s := baseSite(t, map[string][]byte{"static/images/logo.png": pngFile(t)})
	ctx := context.Background()
	if _, err := Convert(ctx, Target{Site: s}, liveSnap(t, s), "static/images/logo.png", ".webp", author, time.Now()); err == nil {
		t.Fatal("a conversion to WebP was accepted; the app cannot write WebP")
	}
	if _, err := Convert(ctx, Target{Site: s}, liveSnap(t, s), "static/images/logo.png", ".png", author, time.Now()); err == nil {
		t.Fatal("a conversion to the same format was accepted")
	}
}
