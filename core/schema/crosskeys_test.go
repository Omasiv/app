package schema

import "testing"

func TestCrossKeys(t *testing.T) {
	s := Schema{
		Atproto:   &Atproto{Key: "atproto"},
		Bluesky:   &Bluesky{Key: "bluesky"},
		Fediverse: &Fediverse{Key: "fediverse"},
	}
	got := s.CrossKeys()
	if len(got) != 3 || got["atproto"] != "atproto" || got["bluesky"] != "bluesky" ||
		got["fediverse"] != "fediverse" {
		t.Fatalf("CrossKeys = %v", got)
	}
	if o := s.KeyOwner("fediverse", "bluesky"); o != "fediverse" {
		t.Errorf("owner of fediverse = %q", o)
	}
	if o := s.KeyOwner("bluesky", "bluesky"); o != "" {
		t.Errorf("a feature does not clash with itself: %q", o)
	}
	if o := s.KeyOwner("free", ""); o != "" {
		t.Errorf("owner of a free key = %q", o)
	}
	if (Schema{}).CrossKeys() == nil {
		t.Error("CrossKeys is never nil")
	}
}
