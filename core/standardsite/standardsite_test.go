package standardsite

import (
	"strings"
	"testing"
	"time"

	"github.com/Omasiv/app/core/repo"
)

const testDID = "did:plc:alicetestuserabcdefghijk"

func goodSettings() Settings {
	return Settings{
		DID:         testDID,
		Publication: "at://" + testDID + "/site.standard.publication/3kpub",
		URL:         "https://example.com",
		Key:         DefaultKey,
		Collections: map[string]Collection{"posts": {Publish: PublishAll, URL: "/blog/{slug}/"}},
	}
}

func TestParseSettingsAppliesDefaults(t *testing.T) {
	s, err := ParseSettings([]byte(`
did: did:plc:alicetestuserabcdefghijk
url: https://example.com/
collections:
  posts:
    url: /blog/{slug}/
`))
	if err != nil {
		t.Fatal(err)
	}
	if s.Key != DefaultKey || s.URL != "https://example.com" || s.Collections["posts"].Publish != PublishAll {
		t.Fatalf("defaults not applied: %+v", s)
	}
}

func TestValidateSettings(t *testing.T) {
	ok := []string{"posts"}
	cases := []struct {
		name string
		edit func(*Settings)
		want bool
	}{
		{"good", func(*Settings) {}, true},
		{"bad DID", func(s *Settings) { s.DID = "alice" }, false},
		{"publication of another DID", func(s *Settings) { s.Publication = "at://did:plc:other/site.standard.publication/x" }, false},
		{"http site", func(s *Settings) { s.URL = "http://example.com" }, false},
		{"site with a query", func(s *Settings) { s.URL = "https://example.com?x=1" }, false},
		{"bad key", func(s *Settings) { s.Key = "1bad" }, false},
		{"well-known elsewhere", func(s *Settings) { s.WellKnown = "../x.json" }, false},
		{"well-known in static", func(s *Settings) { s.WellKnown = "static/.well-known/site.standard.publication" }, true},
		{"unknown collection", func(s *Settings) {
			s.Collections = map[string]Collection{"notes": {Publish: PublishAll, URL: "/n/{slug}/"}}
		}, false},
		{"bad publish mode", func(s *Settings) { s.Collections["posts"] = Collection{Publish: "some", URL: "/b/{slug}/"} }, false},
		{"url without slug", func(s *Settings) { s.Collections["posts"] = Collection{Publish: PublishAll, URL: "/blog/"} }, false},
	}
	for _, tc := range cases {
		s := goodSettings()
		tc.edit(&s)
		err := s.Validate(ok)
		if (err == nil) != tc.want {
			t.Errorf("%s: Validate = %v, want ok=%t", tc.name, err, tc.want)
		}
		if err != nil && repo.CodeOf(err) != repo.CodeInvalid {
			t.Errorf("%s: code = %q, want invalid", tc.name, repo.CodeOf(err))
		}
	}
}

func TestSettingsRoundTrip(t *testing.T) {
	s := goodSettings()
	s.WellKnown = "static/.well-known/site.standard.publication"
	data, err := MarshalSettings(s)
	if err != nil {
		t.Fatal(err)
	}
	back, err := ParseSettings(data)
	if err != nil {
		t.Fatal(err)
	}
	if back.Publication != s.Publication || back.WellKnown != s.WellKnown || back.Collections["posts"].URL != "/blog/{slug}/" {
		t.Fatalf("round trip lost a field: %+v", back)
	}
	if !strings.HasPrefix(string(data), "# atproto settings") {
		t.Fatal("the file lacks its header comment")
	}
}

func TestExpandPathUsesUTCDate(t *testing.T) {
	when := time.Date(2026, 3, 7, 23, 30, 0, 0, time.FixedZone("x", 3600*5))
	if got := ExpandPath("/{year}/{month}/{day}/{slug}/", "hello", when); got != "/2026/03/07/hello/" {
		t.Fatalf("ExpandPath = %q", got)
	}
}

func TestWellKnownBodyIsThePublicationURI(t *testing.T) {
	if got := goodSettings().WellKnownBody(); !strings.HasPrefix(got, "at://"+testDID+"/site.standard.publication/") {
		t.Fatalf("WellKnownBody = %q", got)
	}
}

func TestPublicationRecordShape(t *testing.T) {
	r := PublicationRecord("https://example.com", "My Site", "")
	if r["$type"] != CollectionPublication || r["url"] != "https://example.com" || r["name"] != "My Site" {
		t.Fatalf("record = %v", r)
	}
	if _, has := r["description"]; has {
		t.Fatal("an empty description must be left out")
	}
}

func TestDocumentRecordFields(t *testing.T) {
	when := time.Date(2026, 5, 1, 9, 0, 0, 0, time.UTC)
	ref := &StrongRef{URI: "at://x/app.bsky.feed.post/1", CID: "bafy"}
	r, err := DocumentRecord(goodSettings(), "posts", Document{
		Slug: "hello", Title: "  Hello  ", Description: "A post", Text: "Body text",
		Tags: []string{"go", "", "  swift "}, Published: when, Updated: when.Add(time.Hour), BskyPost: ref,
	})
	if err != nil {
		t.Fatal(err)
	}
	if r["title"] != "Hello" || r["path"] != "/blog/hello/" || r["site"] != goodSettings().Publication {
		t.Fatalf("title, path or site wrong: %v", r)
	}
	if r["publishedAt"] != "2026-05-01T09:00:00Z" || r["updatedAt"] != "2026-05-01T10:00:00Z" {
		t.Fatalf("dates wrong: %v %v", r["publishedAt"], r["updatedAt"])
	}
	if tags, _ := r["tags"].([]string); len(tags) != 2 || tags[1] != "swift" {
		t.Fatalf("tags = %v", r["tags"])
	}
	if r["bskyPostRef"] != *ref {
		t.Fatalf("bskyPostRef = %v", r["bskyPostRef"])
	}
}

func TestDocumentRecordFallsBackToSlugAndLimitsLength(t *testing.T) {
	r, err := DocumentRecord(goodSettings(), "posts", Document{
		Slug: "untitled-slug", Title: "   ", Description: strings.Repeat("d", 4000), Published: time.Now(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if r["title"] != "untitled-slug" {
		t.Fatalf("empty title should fall back to the slug, got %v", r["title"])
	}
	if d := r["description"].(string); len([]rune(d)) != maxDescription {
		t.Fatalf("description not truncated: %d runes", len([]rune(d)))
	}
	if _, has := r["bskyPostRef"]; has {
		t.Fatal("no bskyPostRef without a post")
	}
}

func TestDocumentRecordNeedsAPublicationAndCollection(t *testing.T) {
	s := goodSettings()
	s.Publication = ""
	if _, err := DocumentRecord(s, "posts", Document{Slug: "a"}); err == nil {
		t.Fatal("a document without a publication was built")
	}
	if _, err := DocumentRecord(goodSettings(), "notes", Document{Slug: "a"}); err == nil {
		t.Fatal("a document for an unpublished collection was built")
	}
}

func TestMarkdownText(t *testing.T) {
	body := "# Title\n\nSome **bold** and a [link](https://x.example) and ![pic](a.png).\n\n```go\ncode()\n```\n\n- item\n{{< youtube id >}}"
	got := MarkdownText(body)
	for _, want := range []string{"Title", "bold", "link", "pic"} {
		if !strings.Contains(got, want) {
			t.Errorf("MarkdownText lost %q: %q", want, got)
		}
	}
	for _, gone := range []string{"**", "](", "youtube", "```"} {
		if strings.Contains(got, gone) {
			t.Errorf("MarkdownText kept %q: %q", gone, got)
		}
	}
}
