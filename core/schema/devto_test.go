package schema

import (
	"strings"
	"testing"
	"testing/fstest"
)

const devtoOK = `url: https://example.com/
collections:
  posts: {post: auto, url: "/blog/{slug}/", publish: true, tags: true, cover: true}
  notes: {post: "off"}
`

func devtoSite(cfg string) fstest.MapFS {
	return fstest.MapFS{
		"content/posts/a.md":   {Data: []byte("---\ntitle: A\n---\n")},
		"content/notes/b.md":   {Data: []byte("---\ntitle: B\n---\n")},
		".pressroom/devto.yml": {Data: []byte(cfg)},
	}
}

func TestParseDevto(t *testing.T) {
	s, err := Load(devtoSite(devtoOK))
	if err != nil {
		t.Fatal(err)
	}
	d := s.Devto
	if d == nil || d.URL != "https://example.com" || d.Key != "devto" {
		t.Fatalf("devto = %+v (error %q)", d, s.DevtoError)
	}
	if c := d.Collections["posts"]; c.Post != "auto" || c.URL != "/blog/{slug}/" ||
		!c.Publish || !c.Tags || !c.Cover {
		t.Errorf("posts = %+v", c)
	}
	// Nothing is sent that wasn't asked for: a draft, without tags or a cover.
	if n := d.Collections["notes"]; n.Post != "off" || n.Publish || n.Tags || n.Cover {
		t.Errorf("notes = %+v", n)
	}
	if s.CrossKeys()["devto"] != "devto" {
		t.Errorf("CrossKeys = %v", s.CrossKeys())
	}
	if s, _ := Load(fstest.MapFS{"content/posts/a.md": {Data: []byte("---\ntitle: A\n---\n")}}); s.Devto != nil ||
		s.DevtoError != "" {
		t.Error("dev.to on without a file")
	}
}

func TestDevtoRoundTrip(t *testing.T) {
	s, _ := Load(devtoSite(devtoOK))
	out, err := MarshalDevto(*s.Devto)
	if err != nil {
		t.Fatal(err)
	}
	back, err := ParseDevto(out)
	if err != nil || back.Collections["posts"] != s.Devto.Collections["posts"] ||
		back.URL != s.Devto.URL {
		t.Fatalf("round trip: %+v, %v\n%s", back, err, out)
	}
	if !strings.Contains(string(out), `"off"`) {
		t.Errorf("a bare off is a boolean in YAML 1.1:\n%s", out)
	}
}

func TestDevtoRefusals(t *testing.T) {
	cases := map[string]string{
		"http site": strings.Replace(
			devtoOK,
			"url: https://example.com/",
			"url: http://example.com/",
			1,
		),
		"no site url":  strings.Replace(devtoOK, "url: https://example.com/\n", "", 1),
		"post mode":    strings.Replace(devtoOK, "post: auto", "post: always", 1),
		"collection":   strings.Replace(devtoOK, "notes:", "nope:", 1),
		"no pattern":   strings.Replace(devtoOK, `url: "/blog/{slug}/", `, "", 1),
		"reserved key": devtoOK + "key: crosspost\n",
		"bad key":      devtoOK + "key: \"bad key\"\n",
		"flag":         strings.Replace(devtoOK, "publish: true", "publish: maybe", 1),
	}
	for name, cfg := range cases {
		if s, _ := Load(devtoSite(cfg)); s.Devto != nil || s.DevtoError == "" {
			t.Errorf("%s accepted: %+v", name, s.Devto)
		}
	}
}

func TestDevtoKeyClash(t *testing.T) {
	fs := devtoSite(devtoOK + "key: shared\n")
	fs[".pressroom/micropub.yml"] = &fstest.MapFile{Data: []byte(micropubOK + "key: shared\n")}
	s, _ := Load(fs)
	if (s.Devto == nil) == (s.Micropub == nil) {
		t.Fatalf("devto %v, micropub %v: exactly one should have lost", s.Devto, s.Micropub)
	}
}
