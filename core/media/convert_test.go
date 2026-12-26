package media

import (
	"context"
	"io/fs"
	"strings"
	"testing"
	"time"

	"github.com/Omasiv/app/core/repo"
)

// entryWithLogo is a post whose cover and body use a PNG logo.
const entryWithLogo = "---\ntitle: Hello\ncover: /images/logo.png\n---\nSee ![logo](/images/logo.png) and [the page](/blog/other/).\n"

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

func TestConvertWritesEachFormatAndRefusesOthers(t *testing.T) {
	s := baseSite(t, map[string][]byte{"static/images/logo.png": pngFile(t), "static/images/photo.jpeg": jpegOf(t, 6, 4)})
	ctx := context.Background()
	for _, ext := range []string{".jpg", ".webp", ".avif"} {
		res, err := Convert(ctx, Target{Site: s}, liveSnap(t, s), "static/images/logo.png", ext, author, time.Now())
		if err != nil {
			t.Fatalf("to %s: %v", ext, err)
		}
		data, err := fs.ReadFile(liveSnap(t, s).Main, "static/images/logo"+ext)
		if err != nil || !sameFormat("."+Sniff(data), ext) || res.Ref.Width != 3 {
			t.Fatalf("to %s: %s, %+v, err %v", ext, Sniff(data), res.Ref, err)
		}
	}
	for p, ext := range map[string]string{"static/images/logo.png": ".gif", "static/images/photo.jpeg": ".jpg"} {
		if _, err := Convert(ctx, Target{Site: s}, liveSnap(t, s), p, ext, author, time.Now()); err == nil {
			t.Fatalf("%s to %s was accepted", p, ext)
		}
	}
}

func TestConvertFollowsEveryFormOfReference(t *testing.T) {
	s := baseSite(t, map[string][]byte{
		"omasiv.yml": []byte(mediaYAML +
			"      - {name: cover, type: image}\n      - {name: photos, type: list, of: image}\n"),
		"static/images/a (1).png": pngFile(t),
		"content/posts/hello.md": []byte("---\ntitle: Hello\ncover: /images/a (1).png?w=9\nphotos: [/images/b.png, /images/a%20(1).png]\n---\n" +
			"![a](</images/a (1).png>) ![b](/images/a%20%281%29.png \"T\") ![c](/images/b.png)\n"),
	})
	res, err := Convert(context.Background(), Target{Site: s}, liveSnap(t, s), "static/images/a (1).png", ".jpg", author, time.Now())
	if err != nil || len(res.Entries) != 1 {
		t.Fatalf("entries = %+v, err %v", res.Entries, err)
	}
	var text string
	for _, d := range liveSnap(t, s).Drafts {
		if d.Name == res.Entries[0].Draft {
			b, _ := fs.ReadFile(d.FS, "content/posts/hello.md")
			text = string(b)
		}
	}
	if strings.Contains(text, "a%20(1)") {
		t.Errorf("the list keeps the original:\n%s", text)
	}
	for _, want := range []string{"cover: /images/a-1.jpg?w=9", "/images/b.png", "![a](</images/a-1.jpg>)", "![b](/images/a-1.jpg \"T\")", "![c](/images/b.png)"} {
		if !strings.Contains(text, want) {
			t.Errorf("no %s in:\n%s", want, text)
		}
	}
}

func TestAReferenceIsRenamedInItsPlace(t *testing.T) {
	for ref, want := range map[string]string{
		"logo.png": "new.webp", "./img/logo.png#x/y": "./img/new.webp#x/y", "/images/logo.png?v=a/b": "/images/new.webp?v=a/b",
	} {
		if got := renamed(ref, "new.webp"); got != want {
			t.Errorf("%s = %s, want %s", ref, got, want)
		}
	}
}
