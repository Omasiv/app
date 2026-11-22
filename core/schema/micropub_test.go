package schema

import (
	"strings"
	"testing"
	"testing/fstest"
)

const micropubOK = `endpoint: https://micro.example.com/micropub
url: https://example.com/
collections:
  posts: {post: auto, url: "/blog/{slug}/", template: "{body}", title: true, tags: true}
  notes: {post: "off"}
`

func micropubSite(cfg string) fstest.MapFS {
	return fstest.MapFS{
		"content/posts/a.md":      {Data: []byte("---\ntitle: A\nauthor: Ana\n---\n")},
		"content/notes/b.md":      {Data: []byte("---\ntitle: B\n---\n")},
		".pressroom/micropub.yml": {Data: []byte(cfg)},
	}
}

func TestParseMicropub(t *testing.T) {
	s, err := Load(micropubSite(micropubOK))
	if err != nil {
		t.Fatal(err)
	}
	m := s.Micropub
	if m == nil || m.Endpoint != "https://micro.example.com/micropub" || m.Key != "micropub" ||
		m.URL != "https://example.com" {
		t.Fatalf("micropub = %+v (error %q)", m, s.MicropubError)
	}
	if c := m.Collections["posts"]; c.Post != "auto" || c.URL != "/blog/{slug}/" ||
		c.Template != "{body}" || !c.Title || !c.Tags {
		t.Errorf("posts = %+v", c)
	}
	if n := m.Collections["notes"]; n.Post != "off" || n.Template != DefaultMicropubTemplate ||
		n.Title || n.Tags {
		t.Errorf("notes = %+v", n)
	}
	if s.CrossKeys()["micropub"] != "micropub" {
		t.Errorf("CrossKeys = %v", s.CrossKeys())
	}
}

func TestMicropubRoundTrip(t *testing.T) {
	s, _ := Load(micropubSite(micropubOK))
	out, err := MarshalMicropub(*s.Micropub)
	if err != nil {
		t.Fatal(err)
	}
	back, err := ParseMicropub(out)
	if err != nil || back.Collections["posts"] != s.Micropub.Collections["posts"] ||
		back.Endpoint != s.Micropub.Endpoint {
		t.Fatalf("round trip: %+v, %v\n%s", back, err, out)
	}
	if !strings.Contains(string(out), `"off"`) {
		t.Errorf("a bare off is a boolean in YAML 1.1:\n%s", out)
	}
}

func TestMicropubRefusals(t *testing.T) {
	cases := map[string]string{
		"http endpoint": strings.Replace(micropubOK, "https://micro", "http://micro", 1),
		"no endpoint": strings.Replace(
			micropubOK,
			"endpoint: https://micro.example.com/micropub\n",
			"",
			1,
		),
		"http site": strings.Replace(
			micropubOK,
			"url: https://example.com/",
			"url: http://example.com/",
			1,
		),
		"no site url":  strings.Replace(micropubOK, "url: https://example.com/\n", "", 1),
		"post mode":    strings.Replace(micropubOK, "post: auto", "post: always", 1),
		"collection":   strings.Replace(micropubOK, "notes:", "nope:", 1),
		"bad token":    strings.Replace(micropubOK, "{body}", "{nope}", 1),
		"no pattern":   strings.Replace(micropubOK, `url: "/blog/{slug}/", `, "", 1),
		"reserved key": micropubOK + "key: crosspost\n",
		"bad key":      micropubOK + "key: \"bad key\"\n",
		"title flag":   strings.Replace(micropubOK, "title: true", "title: maybe", 1),
	}
	for name, cfg := range cases {
		if s, _ := Load(micropubSite(cfg)); s.Micropub != nil || s.MicropubError == "" {
			t.Errorf("%s accepted: %+v", name, s.Micropub)
		}
	}
	if s, _ := Load(micropubSite(micropubOK + "key: " + "bluesky\n")); s.Micropub == nil {
		t.Fatalf("a free key was refused: %q", s.MicropubError)
	}
}

func TestMicropubKeyClash(t *testing.T) {
	fs := micropubSite(micropubOK + "key: shared\n")
	fs[".pressroom/bluesky.yml"] = &fstest.MapFile{Data: []byte(blueskyOK + "key: shared\n")}
	s, _ := Load(fs)
	// Whichever loads second is refused; both can't own the key.
	if (s.Bluesky == nil) == (s.Micropub == nil) {
		t.Fatalf("bluesky %v, micropub %v: exactly one should have lost", s.Bluesky, s.Micropub)
	}
}
