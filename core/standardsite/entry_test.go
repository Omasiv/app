package standardsite

import (
	"strings"
	"testing"
	"time"

	"github.com/Omasiv/app/core/atproto"
	"github.com/Omasiv/app/core/frontmatter"
)

var (
	entryNow  = time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	boolTrue  = true
	boolFalse = false
)

func entrySettings(publish string) Settings {
	s := goodSettings()
	s.Collections["posts"] = Collection{Publish: publish, URL: "/blog/{slug}/"}
	return s
}

func fieldsOf(t *testing.T, data []byte, key string) map[string]any {
	t.Helper()
	doc, err := frontmatter.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	m, _ := doc.Fields()[key].(map[string]any)
	return m
}

func TestPlanEntryMintsAKeyInAllMode(t *testing.T) {
	var clock atproto.TIDClock
	src := []byte("---\ntitle: Hello\n---\nBody\n")
	plan, err := PlanEntry(entrySettings(PublishAll), "posts", "blog/hello.md", src, nil, entryNow, &clock)
	if err != nil || plan == nil || !plan.Changed || plan.RKey == "" {
		t.Fatalf("PlanEntry = %+v, %v", plan, err)
	}
	m := fieldsOf(t, plan.Data, DefaultKey)
	want := atproto.RecordURI(goodSettings().DID, CollectionDocument, plan.RKey)
	if m["uri"] != want {
		t.Fatalf("uri = %v, want %s", m["uri"], want)
	}
	if !strings.Contains(string(plan.Data), "title: Hello") || !strings.HasSuffix(string(plan.Data), "Body\n") {
		t.Fatalf("the file's own content changed: %q", plan.Data)
	}
	if !plan.WillPut() {
		t.Fatal("a published entry must write a record")
	}
}

func TestPlanEntryReusesItsKey(t *testing.T) {
	var clock atproto.TIDClock
	uri := atproto.RecordURI(goodSettings().DID, CollectionDocument, "3kexisting")
	src := []byte("---\natproto:\n  uri: " + uri + "\n---\nBody\n")
	plan, err := PlanEntry(entrySettings(PublishAll), "posts", "blog/x.md", src, nil, entryNow, &clock)
	if err != nil {
		t.Fatal(err)
	}
	if plan.RKey != "3kexisting" || plan.Changed {
		t.Fatalf("an existing key must be kept unchanged: %+v", plan)
	}
}

func TestPlanEntryReplacesAForeignURI(t *testing.T) {
	var clock atproto.TIDClock
	foreign := atproto.RecordURI("did:plc:someoneelse", CollectionDocument, "3kfrom-elsewhere")
	src := []byte("---\natproto:\n  uri: " + foreign + "\n---\n")
	plan, err := PlanEntry(entrySettings(PublishAll), "posts", "x.md", src, nil, entryNow, &clock)
	if err != nil {
		t.Fatal(err)
	}
	if plan.RKey == "3kfrom-elsewhere" || !plan.Changed {
		t.Fatalf("a URI of another repo must not be reused: %+v", plan)
	}
}

func TestPlanEntryExplicitModeNeedsAnOptIn(t *testing.T) {
	var clock atproto.TIDClock
	src := []byte("---\ntitle: Quiet\n---\n")
	if plan, _ := PlanEntry(entrySettings(PublishExplicit), "posts", "q.md", src, nil, entryNow, &clock); plan != nil {
		t.Fatalf("an explicit-mode entry without opt-in was planned: %+v", plan)
	}
	plan, err := PlanEntry(entrySettings(PublishExplicit), "posts", "q.md", src, &boolTrue, entryNow, &clock)
	if err != nil || plan == nil || !plan.WillPut() {
		t.Fatalf("opt-in = %+v, %v", plan, err)
	}
	if fieldsOf(t, plan.Data, DefaultKey)["publish"] != true {
		t.Fatal("the opt-in was not written")
	}
}

func TestPlanEntryRecordsAnOptOutWithoutARecord(t *testing.T) {
	var clock atproto.TIDClock
	src := []byte("---\ntitle: Private\n---\n")
	plan, err := PlanEntry(entrySettings(PublishAll), "posts", "p.md", src, &boolFalse, entryNow, &clock)
	if err != nil || plan == nil || !plan.Changed {
		t.Fatalf("opt-out = %+v, %v", plan, err)
	}
	if plan.WillPut() {
		t.Fatal("an opt-out must not write a record")
	}
	if fieldsOf(t, plan.Data, DefaultKey)["publish"] != false {
		t.Fatal("the opt-out was not recorded")
	}
}

func TestPlanEntryLeavesOtherCollectionsAndReadOnlyFilesAlone(t *testing.T) {
	var clock atproto.TIDClock
	if plan, _ := PlanEntry(entrySettings(PublishAll), "notes", "n.md", []byte("---\n---\n"), nil, entryNow, &clock); plan != nil {
		t.Fatal("an unpublished collection was planned")
	}
	if plan, _ := PlanEntry(entrySettings(PublishAll), "posts", "j.json", []byte(`{"title": "x"}`+"\nbody"), nil, entryNow, &clock); plan != nil {
		t.Fatal("a JSON (read-only) file was planned")
	}
}

func TestReadLinkKeepsUnknownKeys(t *testing.T) {
	fields := map[string]any{DefaultKey: map[string]any{"uri": "at://x", "publish": false, "bluesky": map[string]any{"uri": "u"}}}
	l := ReadLink(fields, DefaultKey)
	if l.URI != "at://x" || l.Publish == nil || *l.Publish || Publishes(Collection{Publish: PublishAll}, l) {
		t.Fatalf("ReadLink = %+v", l)
	}
	if _, ok := l.raw["bluesky"]; !ok {
		t.Fatal("keys the app does not own must be kept for write-back")
	}
}
