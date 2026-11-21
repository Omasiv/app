package api

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/webxsid/pressroom/core/secrets"
)

func entryLinksSite(t *testing.T) (*Service, SiteSummary) {
	t.Helper()
	_, url := seedFiles(t, map[string]string{
		"pressroom.yml":      contentConfig,
		"content/posts/a.md": "---\ntitle: Alpha\n---\n# Intro\n[to b](/posts/b/)\n[to b setup](/posts/b/#setup)\n[missing](/posts/gone/)\n[ext](https://ext.test/x)\n[fine](https://ok.test/)\n[new](https://new.test/)\n[self](#intro)\n",
		"content/posts/b.md": "---\ntitle: Beta\n---\n# Setup\n[back to a](a.md)\n[again](/posts/a/#intro)\n",
		"content/posts/c.md": "---\ntitle: Gamma\n---\nno links, [to b](/posts/b/)\n",
	})
	s, err := New(t.TempDir(), secrets.NewMemory(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	site, err := s.AddSite(context.Background(), url, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	return s, site
}

func TestEntryLinksOutgoing(t *testing.T) {
	s, site := entryLinksSite(t)
	at := time.Now().Add(-time.Hour)
	if err := openLinkStore(s.dataDir, site.ID).Put("https://ext.test/x", linkResult{Status: "broken", Detail: "404", Checked: at}); err != nil {
		t.Fatal(err)
	}
	if err := openLinkStore(s.dataDir, site.ID).Put("https://ok.test/", linkResult{Status: "ok", Checked: at}); err != nil {
		t.Fatal(err)
	}
	got, err := s.EntryLinks(site.ID, EntryRef{Collection: "posts", Path: "content/posts/a.md"})
	if err != nil {
		t.Fatal(err)
	}
	var urls []string
	byURL := map[string]Link{}
	for _, l := range got.Outgoing {
		urls = append(urls, l.URL)
		byURL[l.URL] = l
	}
	want := []string{
		"/posts/b/",
		"/posts/b/#setup",
		"/posts/gone/",
		"https://ext.test/x",
		"https://ok.test/",
		"https://new.test/",
		"#intro",
	}
	if len(urls) != len(want) {
		t.Fatalf("outgoing urls = %v", urls)
	}
	for i := range want {
		if urls[i] != want[i] { // in file order
			t.Fatalf("outgoing urls = %v, want %v", urls, want)
		}
	}
	if l := byURL["/posts/b/"]; l.Status != "ok" || l.Target == nil ||
		l.Target.Path != "content/posts/b.md" ||
		l.Line != 5 {
		t.Errorf("/posts/b/ = %+v", l)
	}
	if l := byURL["/posts/b/#setup"]; l.Status != "ok" || l.Target == nil {
		t.Errorf("anchor ok = %+v", l)
	}
	if l := byURL["/posts/gone/"]; l.Status != "broken" || l.Target != nil {
		t.Errorf("gone = %+v", l)
	}
	if l := byURL["https://ext.test/x"]; l.Status != "broken" || l.Kind != "external" {
		t.Errorf("external = %+v", l)
	}
	if l := byURL["https://ok.test/"]; l.Status != "ok" {
		t.Errorf("checked ok = %+v", l)
	}
	if l := byURL["https://new.test/"]; l.Status != "unchecked" {
		t.Errorf("never checked = %+v", l)
	}
	if l := byURL["#intro"]; l.Target == nil || l.Target.Path != "content/posts/a.md" {
		t.Errorf("self = %+v", l)
	}
}

func TestEntryLinksIncoming(t *testing.T) {
	s, site := entryLinksSite(t)
	got, err := s.EntryLinks(site.ID, EntryRef{Collection: "posts", Path: "content/posts/b.md"})
	if err != nil {
		t.Fatal(err)
	}
	var from []string
	for _, l := range got.Incoming {
		from = append(from, l.Ref.Path+"|"+l.URL)
	}
	want := []string{
		"content/posts/a.md|/posts/b/",
		"content/posts/a.md|/posts/b/#setup",
		"content/posts/c.md|/posts/b/",
	}
	if len(from) != len(want) {
		t.Fatalf("incoming = %v", from)
	}
	for i := range want {
		if from[i] != want[i] {
			t.Fatalf("incoming = %v, want %v", from, want)
		}
	}
	if got.Incoming[2].Title != "Gamma" {
		t.Errorf("title = %q", got.Incoming[2].Title)
	}
	// A link from itself is not a backlink.
	a, _ := s.EntryLinks(site.ID, EntryRef{Collection: "posts", Path: "content/posts/a.md"})
	for _, l := range a.Incoming {
		if l.Ref.Path == "content/posts/a.md" {
			t.Errorf("self backlink %+v", l)
		}
	}
	if len(a.Incoming) != 2 { // b.md links to a twice
		t.Errorf("a incoming = %+v", a.Incoming)
	}
}

func TestEntryLinksNeverNilAndUnknown(t *testing.T) {
	s, site := entryLinksSite(t)
	c, err := s.EntryLinks(site.ID, EntryRef{Collection: "posts", Path: "content/posts/c.md"})
	if err != nil || c.Outgoing == nil || c.Incoming == nil || len(c.Incoming) != 0 {
		t.Fatalf("%+v %v", c, err)
	}
	if _, err := s.EntryLinks(site.ID, EntryRef{Collection: "posts", Path: "content/posts/zzz.md"}); !errors.Is(
		err,
		ErrNotFound,
	) {
		t.Errorf("missing entry: %v", err)
	}
	if _, err := s.EntryLinks("nope", EntryRef{}); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown site: %v", err)
	}
}
