package maps

import "testing"

func TestTagKeyLowercases(t *testing.T) {
	if got := TagKey(" Go "); got != "tag:go" {
		t.Fatalf("TagKey = %q, want tag:go", got)
	}
}

func TestURLKeyNormalizes(t *testing.T) {
	if got := URLKey("HTTPS://Example.com/a/#x"); got != "url:https://example.com/a" {
		t.Fatalf("URLKey = %q, want url:https://example.com/a", got)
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
