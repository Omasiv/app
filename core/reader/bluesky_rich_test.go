package reader

import (
	"encoding/json"
	"strings"
	"testing"
)

func facet(start, end int, typ, key, val string) bskyFacet {
	var f bskyFacet
	f.Index.ByteStart, f.Index.ByteEnd = start, end
	f.Features = append(f.Features, struct {
		Type string `json:"$type"`
		URI  string `json:"uri"`
		DID  string `json:"did"`
		Tag  string `json:"tag"`
	}{Type: typ})
	switch key {
	case "uri":
		f.Features[0].URI = val
	case "did":
		f.Features[0].DID = val
	case "tag":
		f.Features[0].Tag = val
	}
	return f
}

func TestRichTextTurnsFacetsIntoLinks(t *testing.T) {
	// "é" is two bytes, so the byte offsets are not character offsets.
	text := "Café with @jo.example see example.com #film_a *now*"
	b := []byte(text)
	at := func(s string) (int, int) { i := strings.Index(text, s); return i, i + len(s) }
	ms, me := at("@jo.example")
	ls, le := at("example.com")
	ts, te := at("#film_a")
	_ = b
	got := richText(text, []bskyFacet{
		facet(ts, te, "app.bsky.richtext.facet#tag", "tag", "film_a"),
		facet(ms, me, "app.bsky.richtext.facet#mention", "did", "did:plc:jo"),
		facet(ls, le, "app.bsky.richtext.facet#link", "uri", "https://example.com/x(1)"),
		facet(
			9999,
			10000,
			"app.bsky.richtext.facet#link",
			"uri",
			"https://bad.example",
		), // out of range: ignored
	})
	want := `Café with [@jo.example](https://bsky.app/profile/did:plc:jo) see [example.com](https://example.com/x(1%29) [\#film\_a](https://bsky.app/hashtag/film_a) \*now\*`
	if got != want {
		t.Fatalf("richText =\n%s\nwant\n%s", got, want)
	}
	if got := richText("a\nb", nil); got != "a  \nb" {
		t.Fatalf("line break = %q", got)
	}
}

func TestBlueskyEmbeds(t *testing.T) {
	const post = "https://bsky.app/profile/jo.example/post/3k"
	md := func(s string) string { return bskyEmbedMarkdown(json.RawMessage(s), post) }

	if got := md(`{"$type":"app.bsky.embed.images#view","images":[{"thumb":"https://cdn/t1.jpg","fullsize":"https://cdn/f1.jpg","alt":"A [level] darkroom"},{"thumb":"https://cdn/t2.jpg","alt":""}]}`); got != "\n\n![A \\[level\\] darkroom](https://cdn/f1.jpg)\n\n![](https://cdn/t2.jpg)" {
		t.Errorf("images = %q", got)
	}
	got := md(
		`{"$type":"app.bsky.embed.external#view","external":{"uri":"https://blog.example/p","title":"On owning","description":"Words","thumb":"https://cdn/c.jpg"}}`,
	)
	for _, w := range []string{"[![](https://cdn/c.jpg)](https://blog.example/p)", "**[On owning](https://blog.example/p)**", "Words"} {
		if !strings.Contains(got, w) {
			t.Errorf("link card %q lacks %q", got, w)
		}
	}
	if got := md(`{"$type":"app.bsky.embed.video#view","thumbnail":"https://cdn/v.jpg","alt":"Clip"}`); !strings.Contains(
		got,
		"![Clip](https://cdn/v.jpg)",
	) ||
		!strings.Contains(got, "Watch the video on Bluesky") {
		t.Errorf("video = %q", got)
	}
	quote := `{"$type":"app.bsky.embed.record#viewRecord","uri":"at://did:plc:x/app.bsky.feed.post/3kq","author":{"handle":"x.example","displayName":"Xi"},"value":{"text":"first\nsecond"}}`
	got = md(`{"$type":"app.bsky.embed.record#view","record":` + quote + `}`)
	if !strings.Contains(
		got,
		"> **[Xi](https://bsky.app/profile/x.example/post/3kq)** @x.example",
	) ||
		!strings.Contains(got, "> first  \n> second") {
		t.Errorf("quote = %q", got)
	}
	// A quote with an image: both appear.
	got = md(
		`{"$type":"app.bsky.embed.recordWithMedia#view","media":{"$type":"app.bsky.embed.images#view","images":[{"fullsize":"https://cdn/f.jpg","alt":"x"}]},"record":{"record":` + quote + `}}`,
	)
	if !strings.Contains(got, "![x](https://cdn/f.jpg)") || !strings.Contains(got, "> first") {
		t.Errorf("recordWithMedia = %q", got)
	}
	// A blocked or deleted quote, an unknown embed and nothing at all render nothing.
	for _, s := range []string{`{"$type":"app.bsky.embed.record#view","record":{"$type":"app.bsky.embed.record#viewNotFound"}}`, `{"$type":"app.bsky.embed.future#view"}`, `null`, ``} {
		if got := md(s); got != "" {
			t.Errorf("%q rendered %q", s, got)
		}
	}
}
