package bridge

import (
	"strings"
	"testing"

	"github.com/Omasiv/app/core/wire"
)

const importedOPML = `<?xml version="1.0" encoding="UTF-8"?>
<opml version="2.0"><head><title>Old</title></head><body>
<outline text="News"><outline type="rss" text="A" xmlUrl="https://a.example/feed.xml"/></outline>
<outline type="rss" text="B" xmlUrl="https://b.example/feed.xml"/>
</body></opml>`

func TestReaderImportOverTheBridge(t *testing.T) {
	dir := t.TempDir()
	mustValue(t, ReaderRepoCreate(dir), &wire.ReaderRepo{})
	if r := ReaderAddFeed(dir, "https://a.example/feed.xml", "A", ""); r.Code != "" {
		t.Fatalf("add: %s %s", r.Code, r.Message)
	}

	var got wire.ReaderImport
	mustValue(t, ReaderImportOPML(dir, importedOPML), &got)
	if got.Added != 1 || got.Skipped != 1 {
		t.Fatalf("import = %+v, want 1 added and 1 skipped", got)
	}
	var list []wire.ReaderSource
	mustValue(t, ReaderSources(dir), &list)
	if len(list) != 2 {
		t.Fatalf("sources = %+v, want 2", list)
	}

	if r := ReaderImportOPML(dir, "<feed></feed>"); r.Code != "invalid" {
		t.Fatalf("not OPML: code = %q, want invalid", r.Code)
	}
	bad := `<opml version="2.0"><body><outline type="rss" text="X" xmlUrl="ftp://x.example/feed.xml"/></body></opml>`
	if r := ReaderImportOPML(dir, bad); r.Code != "invalid" || r.Ref == "" || !strings.Contains(bad, r.Ref) {
		t.Fatalf("bad address: code = %q, ref = %q, want invalid and the address", r.Code, r.Ref)
	}
	mustValue(t, ReaderSources(dir), &list)
	if len(list) != 2 {
		t.Fatalf("a refused import changed the sources: %+v", list)
	}
}

// What is exported goes into another Reader with its folders.
func TestReaderExportOverTheBridge(t *testing.T) {
	from, to := t.TempDir(), t.TempDir()
	if r := ReaderExportOPML(from); r.Code == "" {
		t.Fatal("exported with no Reader")
	}
	for _, dir := range []string{from, to} {
		mustValue(t, ReaderRepoCreate(dir), &wire.ReaderRepo{})
	}
	mustValue(t, ReaderImportOPML(from, importedOPML), &wire.ReaderImport{})
	var opml string
	mustValue(t, ReaderExportOPML(from), &opml)
	var got wire.ReaderImport
	mustValue(t, ReaderImportOPML(to, opml), &got)
	if got.Added != 2 {
		t.Fatalf("import = %+v, want 2 added", got)
	}
	var list []wire.ReaderSource
	mustValue(t, ReaderSources(to), &list)
	if len(list) != 2 || list[0].Folder != "News" || list[1].Title != "B" {
		t.Fatalf("sources = %+v", list)
	}
}
