package bridge

import (
	"fmt"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/wire"
)

func termSite(t *testing.T) string {
	t.Helper()
	post := func(tags string) *fstest.MapFile {
		return &fstest.MapFile{Data: []byte("---\ntitle: T\n" + tags + "\n---\nText.\n")}
	}
	return cloneFor(t, readSite(t, testgit.New(t), fstest.MapFS{
		"omasiv.yml":               {Data: []byte(bulkConfig)},
		"content/posts/flow.md":    post("tags: [a, golang, 'C#'] # mine"),
		"content/posts/block.md":   post("tags:\n  - golang\n  - Go\n  - C#"),
		"content/posts/comment.md": post("tags:\n  - golang # why\n  - x"),
		"content/posts/text.md":    post("tags: golang"),
		"content/posts/json.md":    {Data: []byte("{\"title\": \"J\", \"tags\": [\"golang\"]}\n\nText.\n")},
		"content/posts/none.md":    post("rating: 1"),
		"content/posts/bad.md":     post("tags: [a"),
	}))
}

func terms(t *testing.T, dir string) (wire.TermList, string) {
	t.Helper()
	var l wire.TermList
	mustValue(t, Terms(dir, "main", "omasiv", "", "", "posts", "tags"), &l)
	var all []string
	for _, x := range l.Terms {
		all = append(all, fmt.Sprintf("%s %d", x.Value, len(x.Paths)))
	}
	return l, strings.Join(all, ", ")
}

func changeTerms(t *testing.T, dir, from, to string) map[string]wire.BulkOutcome {
	t.Helper()
	var list []wire.BulkOutcome
	mustValue(t, ChangeTerms(dir, "main", "omasiv", "", "", "posts", "tags", from, to, "Test", "t@example.invalid"), &list)
	out := map[string]wire.BulkOutcome{}
	for _, o := range list {
		out[content.Slug(o.Path)] = o
	}
	return out
}

func TestTermsAreListedAndMerged(t *testing.T) {
	dir := termSite(t)
	l, all := terms(t, dir)
	if all != "a 1, C# 2, Go 1, golang 5, x 1" || l.Unreadable != 1 {
		t.Fatalf("terms = %s, unreadable %d", all, l.Unreadable)
	}
	// A post with a draft keeps its other edits.
	bulk(t, dir, `{"kind":"set","field":"title","value":"Edited"}`, "content/posts/flow.md")

	got := changeTerms(t, dir, `["golang","Go"]`, " Go ")
	for slug, want := range map[string]string{"flow": "done", "block": "done", "text": "done", "comment": "skipped", "json": "skipped"} {
		if got[slug].Result != want {
			t.Errorf("%s = %+v, want %s", slug, got[slug], want)
		}
	}
	if len(got) != 5 {
		t.Errorf("outcomes = %+v", got)
	}
	if !strings.Contains(got["comment"].Detail, "comment") || !strings.Contains(got["json"].Detail, "JSON") {
		t.Errorf("reasons = %q, %q", got["comment"].Detail, got["json"].Detail)
	}
	for slug, want := range map[string]string{"flow": `["a","Go","C#"]`, "block": `["Go","C#"]`, "text": `"tags":"Go"`} {
		if e := entryOf(t, dir, "content/posts/"+slug+".md"); !strings.Contains(e.FieldsJSON, want) {
			t.Errorf("%s fields = %s", slug, e.FieldsJSON)
		}
	}
	if e := entryOf(t, dir, "content/posts/flow.md"); !strings.Contains(e.FieldsJSON, "Edited") {
		t.Errorf("the draft's other edit is gone: %s", e.FieldsJSON)
	}
	if _, all := terms(t, dir); all != "a 1, C# 2, Go 3, golang 2, x 1" {
		t.Errorf("after = %s", all)
	}
}

func TestABadTermChangeIsRefused(t *testing.T) {
	dir := termSite(t)
	for _, tt := range []struct{ field, from, to string }{
		{"tags", `["golang"]`, " "}, {"tags", `["golang"]`, "a\nb"}, {"tags", `["golang"]`, "golang"}, {"tags", `[]`, "x"},
		{"rating", `["1"]`, "2"}, {"nope", `["1"]`, "2"}, {"tags", `nonsense`, "x"},
	} {
		if r := ChangeTerms(dir, "main", "omasiv", "", "", "posts", tt.field, tt.from, tt.to, "T", "t@example.invalid"); r.Code != "invalid" {
			t.Errorf("%+v: code = %q", tt, r.Code)
		}
	}
	if _, all := terms(t, dir); all != "a 1, C# 2, Go 1, golang 5, x 1" {
		t.Errorf("changed all the same: %s", all)
	}
}
