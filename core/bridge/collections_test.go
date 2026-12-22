package bridge

import (
	"encoding/json"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Omasiv/app/core/collections"
	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/wire"
)

const notesCollection = `{"name":"notes","path":"content/notes","filename":"{slug}.md","fields":[{"name":"title","type":"string"}]}`

// openedJSON is the site's collections as the editor would have opened them.
func openedJSON(t *testing.T, dir string) string {
	t.Helper()
	st, err := loadState(dir, "main", "omasiv", "", "")
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(st.sch.Collections)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// editsJSON builds the edits list: the site's collections as they are, plus one more (the notes collection).
func editsJSON(t *testing.T, opened string, extra string) string {
	t.Helper()
	var cs []schema.Collection
	if err := json.Unmarshal([]byte(opened), &cs); err != nil {
		t.Fatal(err)
	}
	var edits []collections.Edit
	for _, c := range cs {
		edits = append(edits, collections.Edit{From: c.Name, Collection: c})
	}
	if extra != "" {
		var n schema.Collection
		if err := json.Unmarshal([]byte(extra), &n); err != nil {
			t.Fatal(err)
		}
		edits = append(edits, collections.Edit{Collection: n})
	}
	b, _ := json.Marshal(edits)
	return string(b)
}

func TestSaveCollectionsAddsOneThroughADraft(t *testing.T) {
	srv := testgit.New(t)
	url := readSite(t, srv, astroFiles())
	dir := cloneFor(t, url)

	opened := openedJSON(t, dir)
	r := SaveCollections(dir, "main", "omasiv", "", "", opened, editsJSON(t, opened, notesCollection), writeName, writeEmail)
	if r.Code != "" || r.Draft != CollectionsDraft {
		t.Fatalf("save: code %q draft %q (%s)", r.Code, r.Draft, r.Message)
	}
	if p := Publish(dir, "main", "omasiv", "", "", "", "", CollectionsDraft, "Add notes", "", "", writeName, writeEmail); p.Code != "" {
		t.Fatalf("publish: %s (%s)", p.Code, p.Message)
	}

	var cols []struct {
		Name string `json:"name"`
	}
	mustValue(t, Collections(cloneFor(t, url), "main", "omasiv", "", ""), &cols)
	if len(cols) != 2 {
		t.Fatalf("collections after = %+v", cols)
	}
}

func TestSaveCollectionsUnchangedMakesNoDraft(t *testing.T) {
	srv := testgit.New(t)
	dir := cloneFor(t, readSite(t, srv, astroFiles()))
	opened := openedJSON(t, dir)
	if r := SaveCollections(dir, "main", "omasiv", "", "", opened, editsJSON(t, opened, ""), writeName, writeEmail); r.Code != "" || r.Draft != "" {
		t.Fatalf("unchanged save: code %q draft %q", r.Code, r.Draft)
	}
}

func TestSaveCollectionsRefusesAStaleEditor(t *testing.T) {
	srv := testgit.New(t)
	dir := cloneFor(t, readSite(t, srv, astroFiles()))
	stale := `[{"name":"other","path":"x","filename":"{slug}.md","fields":[]}]`
	if r := SaveCollections(dir, "main", "omasiv", "", "", stale, `[]`, writeName, writeEmail); r.Code != "stale" {
		t.Fatalf("stale save: code %q (%s)", r.Code, r.Message)
	}
}

func TestSaveCollectionsRefusesARenameWhileSettingsNameIt(t *testing.T) {
	files := astroFiles()
	files[".omasiv/bluesky.yml"] = &fstest.MapFile{Data: []byte("did: did:plc:abc\nurl: https://example.com/\nkey: id\ncollections:\n  posts:\n    post: auto\n")}
	srv := testgit.New(t)
	dir := cloneFor(t, readSite(t, srv, files))

	opened := openedJSON(t, dir)
	var cs []schema.Collection
	_ = json.Unmarshal([]byte(opened), &cs)
	cs[0].Name = "articles"
	b, _ := json.Marshal([]collections.Edit{{From: "posts", Collection: cs[0]}})
	r := SaveCollections(dir, "main", "omasiv", "", "", opened, string(b), writeName, writeEmail)
	if r.Code == "" || !strings.Contains(r.Message, "bluesky.yml") {
		t.Fatalf("rename with settings: code %q (%s)", r.Code, r.Message)
	}
}

func TestSaveCollectionsWritesOmasivForAnInferredSite(t *testing.T) {
	srv := testgit.New(t)
	url := readSite(t, srv, hugoSEOFiles(false))
	dir := cloneFor(t, url)

	opened := openedJSON(t, dir)
	if r := SaveCollections(dir, "main", "omasiv", "", "", opened, editsJSON(t, opened, notesCollection), writeName, writeEmail); r.Code != "" || r.Draft != CollectionsDraft {
		t.Fatalf("save: code %q draft %q (%s)", r.Code, r.Draft, r.Message)
	}
	if p := Publish(dir, "main", "omasiv", "", "", "", "", CollectionsDraft, "Write omasiv.yml", "", "", writeName, writeEmail); p.Code != "" {
		t.Fatalf("publish: %s (%s)", p.Code, p.Message)
	}
	st, err := loadState(cloneFor(t, url), "main", "omasiv", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if st.sch.Source != schema.SourceOmasiv || len(st.sch.Collections) != 2 {
		t.Fatalf("after: source %q, %d collections", st.sch.Source, len(st.sch.Collections))
	}
}

func TestCollectionDefinitionsRoundTripIntoSave(t *testing.T) {
	srv := testgit.New(t)
	dir := cloneFor(t, readSite(t, srv, astroFiles()))

	var defs []schema.Collection
	r := CollectionDefinitions(dir, "main", "omasiv", "", "")
	if r.Code != "" {
		t.Fatalf("read: %s (%s)", r.Code, r.Message)
	}
	if err := json.Unmarshal([]byte(r.Value), &defs); err != nil {
		t.Fatal(err)
	}
	if len(defs) != 1 || defs[0].Name != "posts" || len(defs[0].Fields) != 2 {
		t.Fatalf("definitions = %+v", defs)
	}
	// The value is what the editor opens with: an unchanged save writes nothing.
	if s := SaveCollections(dir, "main", "omasiv", "", "", r.Value, editsJSON(t, r.Value, ""), writeName, writeEmail); s.Code != "" || s.Draft != "" {
		t.Fatalf("round trip: code %q draft %q (%s)", s.Code, s.Draft, s.Message)
	}
}

func TestCollectionDefinitionsOfAnEmptySiteIsAnEmptyList(t *testing.T) {
	srv := testgit.New(t)
	dir := cloneFor(t, readSite(t, srv, fstest.MapFS{"hugo.toml": {Data: []byte("baseURL = 'https://e.example/'\n")}}))
	if r := CollectionDefinitions(dir, "main", "omasiv", "", ""); r.Value != "[]" {
		t.Fatalf("value = %q", r.Value)
	}
}

func TestCollectionSchemaSaysWhereTheCollectionsComeFrom(t *testing.T) {
	srv := testgit.New(t)
	dir := cloneFor(t, readSite(t, srv, astroFiles()))
	var got wire.CollectionSchema
	mustValue(t, CollectionSchema(dir, "main", "omasiv", "", ""), &got)
	if got.Source != "omasiv.yml" || got.Media == nil || len(got.Icons) == 0 || got.Icons[0] != "doc" {
		t.Fatalf("schema = %+v", got)
	}
	// The collections are the reply SaveCollections takes back as opened: saving them unchanged writes nothing.
	if r := SaveCollections(dir, "main", "omasiv", "", "", got.Collections, editsJSON(t, got.Collections, ""), writeName, writeEmail); r.Code != "" || r.Draft != "" {
		t.Fatalf("an unchanged save: code %q draft %q (%s)", r.Code, r.Draft, r.Message)
	}
}

func TestCollectionsCarryTheirSidebarIcon(t *testing.T) {
	srv := testgit.New(t)
	dir := cloneFor(t, readSite(t, srv, astroFiles()))
	var got []wire.Collection
	mustValue(t, Collections(dir, "main", "omasiv", "", ""), &got)
	if len(got) != 1 || got[0].Icon != "pen" {
		t.Fatalf("collections = %+v", got)
	}
}
