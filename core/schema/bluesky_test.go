package schema

import (
	"strings"
	"testing"
	"testing/fstest"
)

const blueskyOK = `did: did:plc:abcdefghijklmnopqrstuvwx
url: https://example.com/
collections:
  posts: {post: explicit, url: "/blog/{slug}/", template: "{title}\n\n{url}", linkCard: true}
  notes: {post: "off"}
`

func blueskySite(cfg string) fstest.MapFS {
	return fstest.MapFS{
		"content/posts/a.md":     {Data: []byte("---\ntitle: A\n---\n")},
		"content/notes/b.md":     {Data: []byte("---\ntitle: B\n---\n")},
		".pressroom/bluesky.yml": {Data: []byte(cfg)},
	}
}

func TestParseBluesky(t *testing.T) {
	s, err := Load(blueskySite(blueskyOK))
	if err != nil {
		t.Fatal(err)
	}
	b := s.Bluesky
	if b == nil || b.DID != "did:plc:abcdefghijklmnopqrstuvwx" || b.Key != "bluesky" ||
		b.URL != "https://example.com" {
		t.Fatalf("bluesky = %+v (error %q)", b, s.BlueskyError)
	}
	if c := b.Collections["posts"]; c.Post != "explicit" || c.URL != "/blog/{slug}/" ||
		!c.LinkCard ||
		c.Template != "{title}\n\n{url}" {
		t.Errorf("posts = %+v", c)
	}
	if n := b.Collections["notes"]; n.Post != "off" || n.Template != DefaultBlueskyTemplate ||
		n.LinkCard {
		t.Errorf("notes = %+v", n)
	}
	if s, _ := Load(fstest.MapFS{"content/posts/a.md": {Data: []byte("---\ntitle: A\n---\n")}}); s.Bluesky != nil ||
		s.BlueskyError != "" {
		t.Error("bluesky on without a file")
	}
}

func TestInvalidBlueskyNeverBlocksLoad(t *testing.T) {
	for name, cfg := range map[string]string{
		"did":        strings.Replace(blueskyOK, "did:plc:abcdefghijklmnopqrstuvwx", "alice", 1),
		"collection": strings.Replace(blueskyOK, "notes:", "nope:", 1),
		"post mode":  strings.Replace(blueskyOK, "explicit", "all", 1),
		"http":       strings.Replace(blueskyOK, "https://example", "http://example", 1),
		"key":        blueskyOK + "key: \"bad key\"\n",
		"no url":     strings.Replace(blueskyOK, "url: https://example.com/\n", "", 1),
		"template":   strings.Replace(blueskyOK, `"{title}\n\n{url}"`, `"{title} {nope}"`, 1),
	} {
		s, err := Load(blueskySite(cfg))
		if err != nil {
			t.Errorf("%s: Load failed: %v", name, err)
		}
		if s.Bluesky != nil || s.BlueskyError == "" {
			t.Errorf(
				"%s: want an error and no settings, got %+v / %q",
				name,
				s.Bluesky,
				s.BlueskyError,
			)
		}
	}
}

func TestBlueskyKeyCannotBeAnotherServicesKey(t *testing.T) {
	fs := blueskySite(blueskyOK + "key: shared\n")
	fs[".pressroom/fediverse.yml"] = &fstest.MapFile{Data: []byte(fediverseOK + "key: shared\n")}
	s, _ := Load(fs)
	if s.Bluesky != nil || !strings.Contains(s.BlueskyError, "already") {
		t.Errorf("bluesky = %+v, error %q", s.Bluesky, s.BlueskyError)
	}
}

func TestBlueskyRoundTrip(t *testing.T) {
	s, _ := Load(blueskySite(blueskyOK))
	b, err := MarshalBluesky(*s.Bluesky)
	if err != nil {
		t.Fatal(err)
	}
	again, err := ParseBluesky(b)
	if err != nil || again.DID != s.Bluesky.DID ||
		again.Collections["posts"] != s.Bluesky.Collections["posts"] ||
		again.Collections["notes"].Post != "off" {
		t.Fatalf("round trip = %+v, %v\n%s", again, err, b)
	}
}
