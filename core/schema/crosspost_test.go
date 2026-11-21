package schema

import (
	"strings"
	"testing"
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
