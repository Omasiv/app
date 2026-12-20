package maps

import "testing"

func TestTagKeyLowercases(t *testing.T) {
	if got := TagKey(" Go "); got != "tag:go" {
		t.Fatalf("TagKey = %q, want tag:go", got)
	}
}

func TestURLKeyNormalizes(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{
			"lowercase scheme and host, strip fragment and trailing slash",
			"HTTPS://Example.com/a/#x",
			"url:https://example.com/a",
		},
		{"root trailing slash is stripped", "https://example.com/", "url:https://example.com"},
		{
			"query string is kept",
			"https://example.com/a?q=1&b=2",
			"url:https://example.com/a?q=1&b=2",
		},
		{
			"pipe in query is encoded so edge IDs stay parseable",
			"https://example.com/a?q=x|y",
			"url:https://example.com/a?q=x%7Cy",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := URLKey(c.raw); got != c.want {
				t.Fatalf("URLKey(%q) = %q, want %q", c.raw, got, c.want)
			}
		})
	}
}

func TestTypeOf(t *testing.T) {
	cases := []struct {
		key  string
		want NodeType
		ok   bool
	}{
		{EntryKey("site1", "posts/a.md"), Entry, true},
		{NoteKey("0123456789abcdef0123456789abcdef"), Note, true},
		{SavedKey("abc"), Saved, true},
		{ReaderKey("feed", "guid-1"), Reader, true},
		{URLKey("https://example.com"), URL, true},
		{TagKey("go"), Tag, true},
		{PlanKey("xyz"), Plan, true},
		{"bogus:x", "", false},
		{"", "", false},
	}
	for _, c := range cases {
		got, ok := TypeOf(c.key)
		if ok != c.ok || got != c.want {
			t.Errorf("TypeOf(%q) = (%q, %v), want (%q, %v)", c.key, got, ok, c.want, c.ok)
		}
	}
}

func TestEdgeID(t *testing.T) {
	e := Edge{From: "entry:s:a.md", To: "tag:go", Kind: KindTag, Reason: "shared tag"}
	if got := e.ID(); got != "entry:s:a.md|tag:go|tag" {
		t.Fatalf("Edge.ID = %q, want entry:s:a.md|tag:go|tag", got)
	}
}
