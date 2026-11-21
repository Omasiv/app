package schema

import (
	"os"
	"strings"
	"testing"
	"testing/fstest"
)

const fediverseOK = `acct: alice@masto.example.com
instance: https://masto.example.com/
url: https://example.com/
collections:
  posts: {post: explicit, url: "/blog/{slug}/", template: "{title}\n\n{url}", visibility: unlisted}
  notes: {post: off}
`

func fediverseSite(cfg string) fstest.MapFS {
	return fstest.MapFS{
		"content/posts/a.md":       {Data: []byte("---\ntitle: A\n---\n")},
		"content/notes/b.md":       {Data: []byte("---\ntitle: B\n---\n")},
		".pressroom/fediverse.yml": {Data: []byte(cfg)},
	}
}

func TestParseFediverse(t *testing.T) {
	s, err := Load(fediverseSite(fediverseOK))
	if err != nil {
		t.Fatal(err)
	}
	f := s.Fediverse
	if f == nil || f.Instance != "https://masto.example.com" ||
		f.Acct != "alice@masto.example.com" ||
		f.Key != "fediverse" {
		t.Fatalf("fediverse = %+v (error %q)", f, s.FediverseError)
	}
	if f.URL != "https://example.com" || f.Collections["posts"].URL != "/blog/{slug}/" {
		t.Errorf("url = %q, posts url = %q", f.URL, f.Collections["posts"].URL)
	}
	if c := f.Collections["posts"]; c.Post != "explicit" || c.Visibility != "unlisted" ||
		c.Template != "{title}\n\n{url}" {
		t.Errorf("posts = %+v", c)
	}
	// Defaults are filled in.
	n := f.Collections["notes"]
	if n.Post != "off" || n.Visibility != "public" || n.Template != DefaultFediverseTemplate {
		t.Errorf("notes = %+v", n)
	}
	// No file: off.
	if s, _ := Load(fstest.MapFS{"content/posts/a.md": {Data: []byte("---\ntitle: A\n---\n")}}); s.Fediverse != nil ||
		s.FediverseError != "" {
		t.Error("fediverse on without a file")
	}
}

func TestInvalidFediverseNeverBlocksLoad(t *testing.T) {
	atproto := "did: did:plc:abcdefghijklmnopqrstuvwx\nurl: https://example.com\nkey: shared\ncollections:\n  posts: {publish: all, url: \"/{slug}/\"}\n"
	for name, cfg := range map[string]string{
		"visibility":           strings.Replace(fediverseOK, "unlisted", "followers", 1),
		"collection":           strings.Replace(fediverseOK, "notes:", "nope:", 1),
		"post mode":            strings.Replace(fediverseOK, "explicit", "all", 1),
		"http":                 strings.Replace(fediverseOK, "https://masto", "http://masto", 1),
		"no acct":              strings.Replace(fediverseOK, "acct: alice@masto.example.com\n", "", 1),
		"key":                  fediverseOK + "key: \"bad key\"\n",
		"no url":               strings.Replace(fediverseOK, `"{title}\n\n{url}"`, `"{title}"`, 1),
		"bad token":            strings.Replace(fediverseOK, "{title}", "{nope}", 1),
		"key clashes":          fediverseOK + "key: shared\n",
		"no site url":          strings.Replace(fediverseOK, "url: https://example.com/\n", "", 1),
		"http site":            strings.Replace(fediverseOK, "url: https://example.com/", "url: http://example.com/", 1),
		"no slug":              strings.Replace(fediverseOK, "/blog/{slug}/", "/blog/", 1),
		"explicit without url": strings.Replace(fediverseOK, `url: "/blog/{slug}/", `, "", 1),
	} {
		site := fediverseSite(cfg)
		if name == "key clashes" {
			site[".pressroom/atproto.yml"] = &fstest.MapFile{Data: []byte(atproto)}
		}
		s, err := Load(site)
		if err != nil || s.Fediverse != nil ||
			!strings.Contains(s.FediverseError, "invalid config") {
			t.Errorf(
				"%s: fediverse %+v, error %q, load %v",
				name,
				s.Fediverse,
				s.FediverseError,
				err,
			)
		}
	}
}

func TestMarshalFediverseRoundTrip(t *testing.T) {
	s, err := Load(fediverseSite(fediverseOK))
	if err != nil {
		t.Fatal(err)
	}
	b, err := MarshalFediverse(*s.Fediverse)
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("testdata/fediverse/settings.yml")
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != string(want) {
		t.Errorf("settings file =\n%s\nwant\n%s", b, want)
	}
	again, err := ParseFediverse(b)
	if err != nil || again.Collections["posts"] != s.Fediverse.Collections["posts"] ||
		again.Acct != s.Fediverse.Acct {
		t.Fatalf("round trip: %+v, %v", again, err)
	}
}
