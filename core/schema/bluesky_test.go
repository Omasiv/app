package schema

import (
	"strings"
	"testing"
	"testing/fstest"
)

const bskyDID = "did:plc:abcdefghijklmnopqrstuvwx"

const bskySiteYAML = `version: 1
collections:
  - name: posts
    path: content/posts
    filename: "{slug}.md"
    url: /blog/{slug}/
    fields:
      - {name: title, type: string}
      - {name: summary, type: string}
`

func bskySite(bluesky string) fstest.MapFS {
	site := fstest.MapFS{"omasiv.yml": {Data: []byte(bskySiteYAML)}}
	if bluesky != "" {
		site[BlueskyFile] = &fstest.MapFile{Data: []byte(bluesky)}
	}
	return site
}

func TestLoadReadsBlueskySettings(t *testing.T) {
	s, err := Load(bskySite("did: " + bskyDID + "\nurl: https://example.com/\ncollections:\n  posts:\n    post: auto\n    url: /blog/{slug}/\n    template: \"{title} {url}\"\n    linkCard: true\n"))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if s.Bluesky == nil {
		t.Fatal("the Bluesky settings were not read")
	}
	if s.Bluesky.Key != DefaultBlueskyKey || s.Bluesky.URL != "https://example.com" {
		t.Fatalf("settings = %+v", s.Bluesky)
	}
	c := s.Bluesky.Collections["posts"]
	if c.Post != PostAuto || !c.LinkCard {
		t.Fatalf("collection = %+v", c)
	}
	if got := s.CrossKeys()["bluesky"]; got != DefaultBlueskyKey {
		t.Fatalf("CrossKeys = %v", s.CrossKeys())
	}
}

func TestLoadWithoutTheFileHasNoBluesky(t *testing.T) {
	s, err := Load(bskySite(""))
	if err != nil || s.Bluesky != nil {
		t.Fatalf("no file = %+v, %v", s.Bluesky, err)
	}
}

func TestBlueskyDefaultsAPostOff(t *testing.T) {
	s, err := Load(bskySite("did: " + bskyDID + "\nurl: https://example.com\ncollections:\n  posts:\n    url: /blog/{slug}/\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got := s.Bluesky.Collections["posts"]; got.Post != PostOff || got.Template != DefaultBlueskyTemplate {
		t.Fatalf("defaults = %+v", got)
	}
}

func TestBlueskyRejectsBadSettings(t *testing.T) {
	// An invalid file is reported on the schema, and the section is off; the schema still loads.
	cases := map[string]string{
		"did":        "did: did:example:x\nurl: https://example.com\n",
		"url":        "did: " + bskyDID + "\nurl: http://example.com\n",
		"key":        "did: " + bskyDID + "\nurl: https://example.com\nkey: 1bad\n",
		"post mode":  "did: " + bskyDID + "\nurl: https://example.com\ncollections:\n  posts:\n    post: sometimes\n    url: /blog/{slug}/\n",
		"collection": "did: " + bskyDID + "\nurl: https://example.com\ncollections:\n  nope:\n    post: explicit\n    url: /x/{slug}/\n",
		"template":   "did: " + bskyDID + "\nurl: https://example.com\ncollections:\n  posts:\n    post: explicit\n    url: /blog/{slug}/\n    template: \"{missing}\"\n",
		"url token":  "did: " + bskyDID + "\nurl: https://example.com\ncollections:\n  posts:\n    post: explicit\n    url: /blog/{slug}/{hour}/\n",
	}
	for name, data := range cases {
		s, err := Load(bskySite(data))
		if err != nil {
			t.Errorf("%s: the schema did not load: %v", name, err)
		}
		if s.Bluesky != nil || !strings.Contains(s.BlueskyError, "invalid config") {
			t.Errorf("%s: bluesky %+v, error %q", name, s.Bluesky, s.BlueskyError)
		}
	}
}

func TestBlueskyKeyCannotBeCrosspost(t *testing.T) {
	s, err := Load(bskySite("did: " + bskyDID + "\nurl: https://example.com\nkey: crosspost\n"))
	if err != nil || s.Bluesky != nil || !strings.Contains(s.BlueskyError, "reserved") {
		t.Fatalf("key crosspost = %+v, %q, %v", s.Bluesky, s.BlueskyError, err)
	}
}

func TestMarshalBlueskyRoundTrips(t *testing.T) {
	in := Bluesky{
		DID: bskyDID, URL: "https://example.com", Key: "bsky",
		Collections: map[string]BlueskyCollection{
			"posts": {Post: PostAuto, URL: "/blog/{slug}/", Template: "{title} {url}", LinkCard: true},
			"notes": {Post: PostOff, Template: DefaultBlueskyTemplate},
		},
	}
	data, err := MarshalBluesky(in)
	if err != nil {
		t.Fatal(err)
	}
	out, err := ParseBluesky(data)
	if err != nil {
		t.Fatalf("ParseBluesky of its own output: %v\n%s", err, data)
	}
	if out.Key != "bsky" || out.Collections["posts"].Post != PostAuto || !out.Collections["posts"].LinkCard {
		t.Fatalf("round trip = %+v", out)
	}
	if out.Collections["notes"].Post != PostOff {
		t.Fatalf("an off collection did not survive: %+v", out.Collections["notes"])
	}
	if !strings.Contains(string(data), `post: "off"`) {
		t.Fatalf("off must be quoted so YAML 1.1 reads text:\n%s", data)
	}
}

func TestCrosspostSkips(t *testing.T) {
	got := CrosspostSkips(map[string]any{CrosspostKey: map[string]any{"bluesky": false, "fediverse": true}})
	if !got["bluesky"] || got["fediverse"] || len(got) != 1 {
		t.Fatalf("skips = %v", got)
	}
	if len(CrosspostSkips(map[string]any{})) != 0 {
		t.Fatal("no crosspost key should skip nothing")
	}
}

// blueskyOK is a valid Bluesky settings file, shared with the other section tests.
const blueskyOK = "did: " + bskyDID + "\nurl: https://example.com\ncollections:\n  posts:\n    post: explicit\n    url: /blog/{slug}/\n    template: \"{title} {url}\"\n    linkCard: true\n"
