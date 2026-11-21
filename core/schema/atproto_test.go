package schema

import (
	"strings"
	"testing"
	"testing/fstest"
)

const atprotoOK = `did: did:plc:abcdefghijklmnopqrstuvwx
publication: at://did:plc:abcdefghijklmnopqrstuvwx/site.standard.publication/3lxyz
url: https://example.com/
collections:
  posts: {publish: all, url: "/blog/{year}/{slug}/"}
`

func atprotoSite(cfg string) fstest.MapFS {
	return fstest.MapFS{
		"content/posts/a.md":     {Data: []byte("---\ntitle: A\n---\n")},
		"static/robots.txt":      {Data: []byte("")},
		".pressroom/atproto.yml": {Data: []byte(cfg)},
	}
}

func TestAtprotoSettings(t *testing.T) {
	s, err := Load(atprotoSite(atprotoOK))
	if err != nil {
		t.Fatal(err)
	}
	a := s.Atproto
	if a == nil || a.URL != "https://example.com" || a.Key != "atproto" ||
		a.Collections["posts"].URL != "/blog/{year}/{slug}/" {
		t.Fatalf("atproto = %+v", a)
	}
	if got := EntryURLPath(a.Collections["posts"].URL, "hello", "2026", "11", "17"); got != "/blog/2026/hello/" {
		t.Errorf("url path = %q", got)
	}
	// Round trip through the writer.
	b, err := MarshalAtproto(*a)
	if err != nil {
		t.Fatal(err)
	}
	again, err := ParseAtproto(b)
	if err != nil || again.Collections["posts"] != a.Collections["posts"] || again.DID != a.DID {
		t.Fatalf("round trip: %+v, %v\n%s", again, err, b)
	}
	// No file: off.
	if s, _ := Load(fstest.MapFS{"content/posts/a.md": {Data: []byte("---\ntitle: A\n---\n")}}); s.Atproto != nil {
		t.Error("atproto on without a file")
	}
}

func TestAtprotoSettingsInvalid(t *testing.T) {
	for name, cfg := range map[string]string{
		"did":        strings.Replace(atprotoOK, "did:plc:abcdefghijklmnopqrstuvwx\n", "did:key:zz\n", 1),
		"http url":   strings.Replace(atprotoOK, "https://example.com/", "http://example.com", 1),
		"collection": strings.Replace(atprotoOK, "posts:", "nope:", 1),
		"no slug":    strings.Replace(atprotoOK, "/blog/{year}/{slug}/", "/blog/{year}/", 1),
		"token":      strings.Replace(atprotoOK, "{year}", "{hour}", 1),
		"publish":    strings.Replace(atprotoOK, "publish: all", "publish: some", 1),
		"other did":  strings.Replace(atprotoOK, "at://did:plc:abcdefghijklmnopqrstuvwx/", "at://did:plc:zzzzzzzzzzzzzzzzzzzzzzzz/", 1),
		"key":        atprotoOK + "key: \"bad key\"\n",
		"well-known": atprotoOK + "wellKnown: ../x/.well-known/site.standard.publication\n",
	} {
		// An invalid file turns atproto off and says why; content still loads.
		s, err := Load(atprotoSite(cfg))
		if err != nil || s.Atproto != nil || !strings.Contains(s.AtprotoError, "invalid config") {
			t.Errorf("%s: atproto %+v, error %q, load %v", name, s.Atproto, s.AtprotoError, err)
		}
	}
}

func TestSuggestAtproto(t *testing.T) {
	site := atprotoSite("")
	delete(site, ".pressroom/atproto.yml")
	s, err := Load(site)
	if err != nil {
		t.Fatal(err)
	}
	a := SuggestAtproto(site, s)
	if a.WellKnown != "static/.well-known/site.standard.publication" ||
		a.Collections[s.Collections[0].Name].URL != "/posts/{slug}/" {
		t.Fatalf("suggested %+v", a)
	}
}
