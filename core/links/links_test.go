package links

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/schema"
)

const siteYAML = `version: 1
collections:
  - name: posts
    path: content/posts
    filename: "{slug}.md"
    url: /blog/{slug}/
    fields:
      - {name: title, type: string}
      - {name: body, type: markdown}
`

const helloBody = `---
title: Hello
---
Read [the other one](/blog/other/) and [its intro](/blog/other/#intro) and [missing](/blog/nope/).
A photo [cat](img/cat.jpg) and a missing [file](img/nope.pdf).
[Bad anchor](/blog/other/#nothere) and [outside](https://example.org/).

` + "```" + `
[in code](/blog/other/)
` + "```" + `
`

const otherBody = `---
title: Other
---
## Intro

Back to [hello](/blog/hello/).
`

func site() content.Snapshot {
	return content.Snapshot{Rev: "rev", Main: fstest.MapFS{
		"omasiv.yml":                {Data: []byte(siteYAML)},
		"content/posts/hello.md":    {Data: []byte(helloBody)},
		"content/posts/other.md":    {Data: []byte(otherBody)},
		"content/posts/img/cat.jpg": {Data: []byte("x")},
	}}
}

func find(ls []Link, url string) (Link, bool) {
	for _, l := range ls {
		if l.URL == url {
			return l, true
		}
	}
	return Link{}, false
}

func TestOutgoingLinksAreJudged(t *testing.T) {
	idx, err := Scan(site())
	if err != nil {
		t.Fatal(err)
	}
	out := idx.Outgoing("content/posts/hello.md")
	if len(out) != 7 {
		t.Fatalf("links = %d, want 7 (the one in code is not a link)", len(out))
	}
	check := func(url, status, detail string) {
		t.Helper()
		l, ok := find(out, url)
		if !ok {
			t.Fatalf("no link %s", url)
		}
		if l.Status != status || l.Detail != detail {
			t.Fatalf("%s: status %q (%q), want %q (%q)", url, l.Status, l.Detail, status, detail)
		}
	}
	check("/blog/other/", "ok", "")
	check("/blog/other/#intro", "ok", "")
	check("/blog/nope/", "broken", "Entry not found")
	check("img/cat.jpg", "ok", "")
	check("img/nope.pdf", "broken", "File not found")
	check("/blog/other/#nothere", "anchor", "Heading #nothere not found")
	ext, _ := find(out, "https://example.org/")
	if ext.Kind != "external" || ext.Status != "" {
		t.Fatalf("external = %+v", ext)
	}
	if first := out[0]; first.Line != 4 || first.Text != "the other one" {
		t.Fatalf("first link at line %d, text %q", first.Line, first.Text)
	}
}

func TestIncomingLinksFindTheirEntries(t *testing.T) {
	idx, err := Scan(site())
	if err != nil {
		t.Fatal(err)
	}
	in := idx.Incoming("content/posts/other.md")
	if len(in) != 3 {
		t.Fatalf("incoming to other = %d, want 3 (two good links and one with a bad anchor)", len(in))
	}
	for _, l := range in {
		if l.Ref.Path != "content/posts/hello.md" || l.Target == nil || l.Target.Path != "content/posts/other.md" {
			t.Fatalf("incoming link = %+v", l)
		}
	}
	back := idx.Incoming("content/posts/hello.md")
	if len(back) != 1 || back[0].Ref.Path != "content/posts/other.md" {
		t.Fatalf("incoming to hello = %+v", back)
	}
	if got := len(idx.Incoming("content/posts/nothing.md")); got != 0 {
		t.Fatalf("an unknown entry has %d incoming links", got)
	}
}

func TestBrokenLinksAreListed(t *testing.T) {
	idx, err := Scan(site())
	if err != nil {
		t.Fatal(err)
	}
	var urls []string
	for _, l := range idx.Broken() {
		urls = append(urls, l.URL)
	}
	got := strings.Join(urls, " ")
	if got != "/blog/nope/ img/nope.pdf /blog/other/#nothere" {
		t.Fatalf("broken = %q", got)
	}
	if !idx.Known("content/posts/hello.md") || idx.Known("content/posts/gone.md") {
		t.Fatal("Known is wrong")
	}
}

func TestAddressesFollowTheRule(t *testing.T) {
	sch, err := schema.Load(site().Main)
	if err != nil {
		t.Fatal(err)
	}
	// A dated file name reaches the entry both without its date and with it, so a link written either way resolves.
	addrs := entryAddresses(sch.Collections[0], "content/posts/2026-05-01-trip.md", map[string]any{"date": "2026-05-01"})
	if strings.Join(addrs, " ") != "/blog/trip/ /blog/2026-05-01-trip/" {
		t.Fatalf("addresses = %v", addrs)
	}
}
