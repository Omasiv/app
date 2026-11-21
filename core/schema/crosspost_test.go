package schema

import (
	"strings"
	"testing"
	"testing/fstest"
)

func TestAutoModeParsesForBothServices(t *testing.T) {
	b := strings.Replace(blueskyOK, "post: explicit", "post: auto", 1)
	s, _ := Load(blueskySite(b))
	if s.Bluesky == nil || s.Bluesky.Collections["posts"].Post != BlueskyPostAuto {
		t.Fatalf("bluesky = %+v, error %q", s.Bluesky, s.BlueskyError)
	}
	out, err := MarshalBluesky(*s.Bluesky)
	if err != nil || !strings.Contains(string(out), "auto") {
		t.Errorf("round trip lost auto: %v\n%s", err, out)
	}
	f := strings.Replace(fediverseOK, "post: explicit", "post: auto", 1)
	s, _ = Load(fediverseSite(f))
	if s.Fediverse == nil || s.Fediverse.Collections["posts"].Post != FediversePostAuto {
		t.Fatalf("fediverse = %+v, error %q", s.Fediverse, s.FediverseError)
	}
}

func TestUnknownModeStillRefused(t *testing.T) {
	b := strings.Replace(blueskyOK, "post: explicit", "post: always", 1)
	if s, _ := Load(blueskySite(b)); s.Bluesky != nil || s.BlueskyError == "" {
		t.Errorf("bluesky accepted an unknown mode: %+v", s.Bluesky)
	}
}

func TestServiceKeyCannotBeCrosspost(t *testing.T) {
	s, _ := Load(blueskySite(blueskyOK + "key: crosspost\n"))
	if s.Bluesky != nil || !strings.Contains(s.BlueskyError, CrosspostKey) {
		t.Errorf("bluesky = %+v, error %q", s.Bluesky, s.BlueskyError)
	}
	s, _ = Load(fediverseSite(fediverseOK + "key: crosspost\n"))
	if s.Fediverse != nil || !strings.Contains(s.FediverseError, CrosspostKey) {
		t.Errorf("fediverse = %+v, error %q", s.Fediverse, s.FediverseError)
	}
}

func TestCrosspostSkips(t *testing.T) {
	cases := []struct {
		name   string
		fields map[string]any
		want   map[string]bool
	}{
		{
			"false skips",
			map[string]any{"crosspost": map[string]any{"bluesky": false}},
			map[string]bool{"bluesky": true},
		},
		{
			"true is not a skip",
			map[string]any{"crosspost": map[string]any{"bluesky": true}},
			map[string]bool{},
		},
		{"not a map", map[string]any{"crosspost": "no"}, map[string]bool{}},
		{
			"other types",
			map[string]any{"crosspost": map[string]any{"fediverse": "false", "bluesky": 0}},
			map[string]bool{},
		},
		{"absent", map[string]any{}, map[string]bool{}},
	}
	for _, c := range cases {
		got := CrosspostSkips(c.fields)
		if len(got) != len(c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
		for k := range c.want {
			if !got[k] {
				t.Errorf("%s: %s not skipped in %v", c.name, k, got)
			}
		}
	}
}

func TestTemplateTokens(t *testing.T) {
	site := func(file, tmpl string) fstest.MapFS {
		return fstest.MapFS{
			"content/posts/a.md": {Data: []byte("---\ntitle: A\nauthor: Ana\n---\n")},
			".pressroom/" + file: {
				Data: []byte(
					"did: did:plc:abcdefghijklmnopqrstuvwx\nacct: me@masto.example.com\ninstance: https://masto.example.com\nurl: https://example.com\ncollections:\n  posts: {post: explicit, url: \"/{slug}/\", template: \"" + tmpl + "\"}\n",
				),
			},
		}
	}
	for _, file := range []string{"bluesky.yml", "fediverse.yml"} {
		for _, ok := range []string{"{title} {url}", "{body} {url}", "{date} {author} {url}"} {
			s, _ := Load(site(file, ok))
			if err := s.BlueskyError + s.FediverseError; err != "" {
				t.Errorf("%s %q refused: %s", file, ok, err)
			}
		}
		s, _ := Load(site(file, "{nope} {url}"))
		if err := s.BlueskyError + s.FediverseError; !strings.Contains(err, "{nope}") {
			t.Errorf("%s: unknown token accepted, error %q", file, err)
		}
	}
}

// A post text need not link the entry: a short note posted as its body is complete.
func TestFediverseTemplateWithoutURL(t *testing.T) {
	cfg := strings.Replace(fediverseOK, `"{title}\n\n{url}"`, `"{body}"`, 1)
	s, _ := Load(fediverseSite(cfg))
	if s.Fediverse == nil || s.Fediverse.Collections["posts"].Template != "{body}" {
		t.Fatalf("fediverse = %+v, error %q", s.Fediverse, s.FediverseError)
	}
}
