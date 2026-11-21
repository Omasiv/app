package longform

import (
	"errors"
	"strings"
	"testing"
)

var opts = Options{
	SiteURL:  "https://blog.example.com",
	EntryURL: "https://blog.example.com/posts/hello/",
}

func prep(t *testing.T, body string) Article {
	t.Helper()
	a, err := Prepare("Hello", body, nil, "", opts)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestPrepareRewritesRelativeLinks(t *testing.T) {
	cases := map[string]string{
		"![a](/img/a.png)":              "![a](https://blog.example.com/img/a.png)",
		"![a](../img/a.png)":            "![a](https://blog.example.com/posts/img/a.png)",
		"![a](pic.png)":                 "![a](https://blog.example.com/posts/hello/pic.png)",
		"[more](/about/)":               "[more](https://blog.example.com/about/)",
		"[t](/a.png \"Title\")":         "[t](https://blog.example.com/a.png \"Title\")",
		"![a](https://cdn.x/a.png)":     "![a](https://cdn.x/a.png)",
		"![a](//cdn.x/a.png)":           "![a](//cdn.x/a.png)",
		"[top](#section)":               "[top](#section)",
		"[m](mailto:a@b.c)":             "[m](mailto:a@b.c)",
		"two [a](/x) and [b](/y)":       "two [a](https://blog.example.com/x) and [b](https://blog.example.com/y)",
		"![a](/img/a.png) ![b](/b.png)": "![a](https://blog.example.com/img/a.png) ![b](https://blog.example.com/b.png)",
	}
	for in, want := range cases {
		if got := prep(t, in).Markdown; got != want {
			t.Errorf("%q\n got %q\nwant %q", in, got, want)
		}
	}
}

func TestPrepareKeepsCode(t *testing.T) {
	body := "```md\n![a](/img/a.png)\n{{< x >}}\n```\n\nuse `[a](/b)` here\n\n~~~\n[c](/c)\n~~~\n"
	a := prep(t, body)
	if a.Markdown != strings.TrimSpace(body) {
		t.Errorf("code changed:\n%s", a.Markdown)
	}
	if len(a.Warnings) != 0 {
		t.Errorf("shortcode inside code warned: %v", a.Warnings)
	}
}

func TestPrepareWarnsOnShortcodes(t *testing.T) {
	body := "intro\n\n{{< youtube abc >}}\n\nand {% include foo.html %} here"
	a := prep(t, body)
	if a.Markdown != body {
		t.Errorf("shortcodes must stay as written: %q", a.Markdown)
	}
	if len(a.Warnings) != 2 ||
		!strings.Contains(a.Warnings[0], "{{< youtube abc >}}") ||
		!strings.Contains(a.Warnings[1], "{% include foo.html %}") {
		t.Errorf("warnings = %q", a.Warnings)
	}
}

func TestPrepareRefusesEmpty(t *testing.T) {
	if _, err := Prepare("  ", "text", nil, "", opts); !errors.Is(err, ErrEmptyTitle) {
		t.Errorf("empty title: %v", err)
	}
	if _, err := Prepare("T", " \n ", nil, "", opts); !errors.Is(err, ErrEmptyBody) {
		t.Errorf("empty body: %v", err)
	}
}

func TestPrepareFields(t *testing.T) {
	a, err := Prepare(" Hello ", "text", []string{" go ", "", "go", "film"}, "/img/cover.png", opts)
	if err != nil {
		t.Fatal(err)
	}
	if a.Title != "Hello" || a.CanonicalURL != opts.EntryURL ||
		a.Cover != "https://blog.example.com/img/cover.png" ||
		strings.Join(a.Tags, ",") != "go,film" {
		t.Errorf("article = %+v", a)
	}
	if b, _ := Prepare("T", "x", nil, "", opts); b.Cover != "" {
		t.Errorf("no cover must stay empty: %q", b.Cover)
	}
}
