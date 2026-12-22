package bridge

import (
	"encoding/json"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/wire"
)

const bulkConfig = `version: 1
collections:
  - name: posts
    path: content/posts
    filename: "{slug}.md"
    fields:
      - {name: title, type: string}
      - {name: tags, type: list, of: string}
      - {name: rating, type: number}
      - {name: featured, type: boolean}
      - {name: body, type: markdown}
  - name: notes
    path: content/notes
    filename: "{slug}.md"
    fields:
      - {name: title, type: string}
`

func bulkSite(t *testing.T) string {
	t.Helper()
	srv := testgit.New(t)
	return cloneFor(t, readSite(t, srv, fstest.MapFS{
		"omasiv.yml":         {Data: []byte(bulkConfig)},
		"content/posts/a.md": {Data: []byte("---\ntitle: A\ntags: [go]\n---\nA.\n")},
		"content/posts/b.md": {Data: []byte("---\ntitle: B\n---\nB.\n")},
		"content/posts/c.md": {Data: []byte("---\ntitle: C\ntags: one\n---\nC.\n")},
	}))
}

// bulk runs BulkEntries on posts and returns the outcomes by path.
func bulk(t *testing.T, dir, action string, paths ...string) map[string]wire.BulkOutcome {
	t.Helper()
	refs := []wire.EntryRef{}
	for _, p := range paths {
		refs = append(refs, wire.EntryRef{Collection: "posts", Path: p})
	}
	var out []wire.BulkOutcome
	mustValue(t, BulkEntries(dir, "main", "omasiv", "", "", action, string(must(json.Marshal(refs))), writeName, writeEmail), &out)
	if len(out) != len(paths) {
		t.Fatalf("outcomes = %+v", out)
	}
	m := map[string]wire.BulkOutcome{}
	for _, o := range out {
		m[o.Path] = o
	}
	return m
}

func TestBulkTagAddsToListsAndSkipsTheRest(t *testing.T) {
	dir := bulkSite(t)
	a, b, c := "content/posts/a.md", "content/posts/b.md", "content/posts/c.md"
	got := bulk(t, dir, `{"kind":"tag","field":"tags","value":"swift"}`, a, b, c)
	if got[a].Result != "done" || got[b].Result != "done" || got[a].Title != "A" {
		t.Fatalf("outcomes = %+v", got)
	}
	if got[c].Result != "skipped" || got[c].Detail != "tags is not a list" {
		t.Fatalf("c = %+v", got[c])
	}
	if e := entryOf(t, dir, a); !strings.Contains(e.FieldsJSON, `["go","swift"]`) {
		t.Fatalf("a fields = %s", e.FieldsJSON)
	}
	if e := entryOf(t, dir, b); !strings.Contains(e.FieldsJSON, `["swift"]`) {
		t.Fatalf("b fields = %s", e.FieldsJSON)
	}
	// Each later write started from the one before: a second run finds the tag there.
	if again := bulk(t, dir, `{"kind":"tag","field":"tags","value":"swift"}`, a); again[a].Detail != "already had it" {
		t.Fatalf("again = %+v", again[a])
	}
}

func TestBulkSetReadsTheFieldsType(t *testing.T) {
	dir := bulkSite(t)
	a := "content/posts/a.md"
	tests := []struct {
		action, result, detail, want string
	}{
		{`{"kind":"set","field":"rating","value":"4"}`, "done", "", `"rating":4`},
		{`{"kind":"set","field":"rating","value":"4.5"}`, "done", "", `"rating":4.5`},
		{`{"kind":"set","field":"featured","value":"True"}`, "done", "", `"featured":true`},
		{`{"kind":"set","field":"rating","value":"lots"}`, "skipped", `"lots" is not a number`, ""},
		{`{"kind":"set","field":"featured","value":"yes"}`, "skipped", `"yes" is not true or false`, ""},
		{`{"kind":"set","field":"tags","value":"x"}`, "skipped", "tags can't be set to one value", ""},
		{`{"kind":"set","field":"nope","value":"x"}`, "skipped", "nope is not a field of this collection", ""},
	}
	for _, tt := range tests {
		o := bulk(t, dir, tt.action, a)[a]
		if o.Result != tt.result || o.Detail != tt.detail {
			t.Fatalf("%s: %+v", tt.action, o)
		}
		if tt.want != "" && !strings.Contains(entryOf(t, dir, a).FieldsJSON, tt.want) {
			t.Fatalf("%s: fields = %s", tt.action, entryOf(t, dir, a).FieldsJSON)
		}
	}
}

func TestBulkMoveAndDelete(t *testing.T) {
	dir := bulkSite(t)
	a, b := "content/posts/a.md", "content/posts/b.md"
	if o := bulk(t, dir, `{"kind":"move","collection":"posts"}`, a)[a]; o.Detail != "already in that collection" {
		t.Fatalf("same collection = %+v", o)
	}
	if o := bulk(t, dir, `{"kind":"move","collection":"notes"}`, a)[a]; o.Result != "done" {
		t.Fatalf("move = %+v", o)
	}
	var notes wire.EntryList
	mustValue(t, Entries(dir, "main", "omasiv", "", "", "notes", 0), &notes)
	if len(notes.Entries) != 1 || notes.Entries[0].Ref.Path != "content/notes/a.md" {
		t.Fatalf("notes = %+v", notes)
	}

	if o := bulk(t, dir, `{"kind":"delete"}`, b)[b]; o.Result != "done" {
		t.Fatalf("delete = %+v", o)
	}
	// A pending delete is skipped, not deleted twice.
	if o := bulk(t, dir, `{"kind":"delete"}`, b)[b]; o.Detail != "waiting on a delete or move" {
		t.Fatalf("delete again = %+v", o)
	}
}

func TestBulkFailsOneEntryNotTheCall(t *testing.T) {
	dir := bulkSite(t)
	a, gone := "content/posts/a.md", "content/posts/gone.md"
	got := bulk(t, dir, `{"kind":"tag","field":"tags","value":"x"}`, gone, a)
	if got[gone].Result != "failed" || got[gone].Code != wire.CodeNotFound || got[a].Result != "done" {
		t.Fatalf("outcomes = %+v", got)
	}
}

func TestBulkRefusesABadAction(t *testing.T) {
	dir := bulkSite(t)
	for _, action := range []string{`{"kind":"explode"}`, `{"kind":"tag"}`, `{"kind":"move"}`, `not json`} {
		if r := BulkEntries(dir, "main", "omasiv", "", "", action, `[]`, writeName, writeEmail); r.Code != wire.CodeInvalid {
			t.Fatalf("%s: code = %q", action, r.Code)
		}
	}
	if r := BulkEntries(dir, "main", "omasiv", "", "", `{"kind":"delete"}`, `nope`, writeName, writeEmail); r.Code != wire.CodeInvalid {
		t.Fatalf("bad refs: code = %q", r.Code)
	}
}
