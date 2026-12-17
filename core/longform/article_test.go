package longform

import (
	"errors"
	"strings"
	"testing"
)

var opts = Options{SiteURL: "https://example.com/", EntryURL: "https://example.com/blog/hello/"}

func TestPrepareMakesLinksAbsoluteAndLeavesCodeAlone(t *testing.T) {
	body := "See [about](/about), [up](../up), ![cat](img/cat.jpg \"a cat\"), [ext](https://x.example/), [frag](#top).\n" +
		"Use `[not](/a-link)` inline.\n" +
		"```\n[in fence](/fenced)\n```\n" +
		"After [last](/last)."
	a, err := Prepare("Hello", body, nil, "", opts)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"(https://example.com/about)",
		"(https://example.com/blog/up)",
		`(https://example.com/blog/hello/img/cat.jpg "a cat")`,
		"(https://x.example/)",
		"(#top)",
		"`[not](/a-link)`",
		"[in fence](/fenced)",
		"(https://example.com/last)",
	} {
		if !strings.Contains(a.Markdown, want) {
			t.Fatalf("missing %q in:\n%s", want, a.Markdown)
		}
	}
	if a.CanonicalURL != opts.EntryURL {
		t.Fatalf("canonical = %q", a.CanonicalURL)
	}
}

func TestPrepareWarnsOnShortcodes(t *testing.T) {
	a, err := Prepare("Hello", "A {{< youtube abc >}} clip and {% note %}.", nil, "", opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Warnings) != 2 {
		t.Fatalf("warnings = %v", a.Warnings)
	}
}

func TestPrepareTrimsTagsAndAbsolutesTheCover(t *testing.T) {
	a, err := Prepare(" Hello ", " text ", []string{" go ", "go", "", "notes"}, "/img/hero.jpg", opts)
	if err != nil {
		t.Fatal(err)
	}
	if a.Title != "Hello" || strings.Join(a.Tags, ",") != "go,notes" || a.Cover != "https://example.com/img/hero.jpg" {
		t.Fatalf("article = %+v", a)
	}
}

func TestPrepareNeedsATitleAndText(t *testing.T) {
	if _, err := Prepare(" ", "text", nil, "", opts); !errors.Is(err, ErrEmptyTitle) {
		t.Fatalf("no title: %v", err)
	}
	if _, err := Prepare("Hello", " \n", nil, "", opts); !errors.Is(err, ErrEmptyBody) {
		t.Fatalf("no body: %v", err)
	}
}
