package api

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/secrets"
)

const fixLine = "[a](/old/) and [b](/old/)"

// fixSite is the content site with hello's body replaced and two more entries:
// posts/target (has a page address) and notes/n (its collection has none).
func fixSite(t *testing.T, helloBody string) (*Service, SiteSummary) {
	t.Helper()
	files := map[string]string{}
	for k, v := range contentFiles {
		files[k] = v
	}
	files["pressroom.yml"] = contentConfig + "  - name: notes\n    path: notes\n    fields:\n      - {name: title, type: string}\n"
	files[helloPath] = "---\ntitle: Hello\ndate: 2026-01-05\n---\n" + helloBody
	files["content/posts/target.md"] = "---\ntitle: Target\n---\nTarget.\n"
	files["notes/n.md"] = "---\ntitle: N\n---\nN.\n"
	_, url := seedFiles(t, files)
	s := newService(t, t.TempDir())
	site, err := s.AddSite(context.Background(), url, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	return s, site
}

func TestFixLinkReplacesOneLink(t *testing.T) {
	body := "\n" + fixLine + "\nline three\n"
	s, site := fixSite(t, body)
	col := strings.LastIndex(fixLine, "/old/")
	e := open(t, s, site.ID, "posts", helloPath)
	r, err := s.FixLink(
		context.Background(),
		site.ID,
		LinkFix{Ref: e.Ref, BodyLine: 2, Col: col, Old: "/old/", New: "/new/"},
	)
	if err != nil || !r.Changed {
		t.Fatalf("FixLink: %+v %v", r, err)
	}
	got := open(t, s, site.ID, "posts", helloPath)
	want := "\n[a](/old/) and [b](/new/)\nline three\n"
	if got.Source != "draft" || got.Body != want {
		t.Errorf("body = %q (%s), want %q", got.Body, got.Source, want)
	}
}

func TestFixLinkKeepsCRLF(t *testing.T) {
	s, site := fixSite(t, "\r\n[a](/old/)\r\nline\r\n")
	e := open(t, s, site.ID, "posts", helloPath)
	if _, err := s.FixLink(context.Background(), site.ID, LinkFix{Ref: e.Ref, BodyLine: 2, Col: 4, Old: "/old/", New: "/new/"}); err != nil {
		t.Fatal(err)
	}
	if got := open(t, s, site.ID, "posts", helloPath).Body; got != "\r\n[a](/new/)\r\nline\r\n" {
		t.Errorf("body = %q", got)
	}
}

func TestFixLinkConflict(t *testing.T) {
	s, site := fixSite(t, "\n"+fixLine+"\n")
	e := open(t, s, site.ID, "posts", helloPath)
	for name, fix := range map[string]LinkFix{
		"wrong column": {Ref: e.Ref, BodyLine: 2, Col: 5, Old: "/old/", New: "/new/"},
		"wrong line":   {Ref: e.Ref, BodyLine: 9, Col: 4, Old: "/old/", New: "/new/"},
		"text changed": {Ref: e.Ref, BodyLine: 2, Col: 4, Old: "/older/", New: "/new/"},
	} {
		_, err := s.FixLink(context.Background(), site.ID, fix)
		var ce *ConflictError
		if !errors.Is(err, ErrConflict) || !errors.As(err, &ce) || ce.Kind != ConflictStale {
			t.Errorf("%s: %v", name, err)
		}
	}
	if ds, err := s.ListDrafts(site.ID); err != nil || len(ds) != 0 {
		t.Errorf("drafts after a refused fix: %v %v", ds, err)
	}
}

func TestFixLinkEditsExistingDraft(t *testing.T) {
	body := "\n" + fixLine + "\n"
	s, site := fixSite(t, body)
	e := open(t, s, site.ID, "posts", helloPath)
	save(
		t,
		s,
		site.ID,
		EntryEdit{Ref: e.Ref, Base: e.Base, Body: strp(body + "added in the draft\n")},
	)
	if _, err := s.FixLink(context.Background(), site.ID, LinkFix{Ref: e.Ref, BodyLine: 2, Col: 4, Old: "/old/", New: "/new/"}); err != nil {
		t.Fatal(err)
	}
	got := open(t, s, site.ID, "posts", helloPath)
	if got.Source != "draft" || got.Body != "\n[a](/new/) and [b](/old/)\nadded in the draft\n" {
		t.Errorf("body = %q", got.Body)
	}
}

func TestFixLinkTo(t *testing.T) {
	s, site := fixSite(t, "\n[a](/old/#sec)\n[b](/old2/)\n")
	e := open(t, s, site.ID, "posts", helloPath)
	to := EntryRef{Collection: "posts", Path: "content/posts/target.md"}
	if _, err := s.FixLink(context.Background(), site.ID, LinkFix{Ref: e.Ref, BodyLine: 2, Col: 4, Old: "/old/#sec", To: &to}); err != nil {
		t.Fatal(err)
	}
	if got := open(t, s, site.ID, "posts", helloPath).Body; got != "\n[a](/posts/target/#sec)\n[b](/old2/)\n" {
		t.Errorf("body = %q", got)
	}

	// An entry whose collection has no page address cannot be pointed at.
	s2, site2 := fixSite(t, "\n[a](/old/)\n")
	e2 := open(t, s2, site2.ID, "posts", helloPath)
	none := EntryRef{Collection: "notes", Path: "notes/n.md"}
	_, err := s2.FixLink(
		context.Background(),
		site2.ID,
		LinkFix{Ref: e2.Ref, BodyLine: 2, Col: 4, Old: "/old/", To: &none},
	)
	if err == nil || !strings.Contains(err.Error(), "notes") {
		t.Errorf("want an error naming the collection, got %v", err)
	}
	if ds, _ := s2.ListDrafts(site2.ID); len(ds) != 0 {
		t.Errorf("drafts: %v", ds)
	}
}

func TestFixLinkRefusesBadReplacement(t *testing.T) {
	s, site := fixSite(t, "\n[a](/old/)\n")
	e := open(t, s, site.ID, "posts", helloPath)
	for _, bad := range []string{"", "/a b/", "/a\n/", "/a)/"} {
		if _, err := s.FixLink(context.Background(), site.ID, LinkFix{Ref: e.Ref, BodyLine: 2, Col: 4, Old: "/old/", New: bad}); err == nil ||
			errors.Is(err, ErrConflict) {
			t.Errorf("New %q: %v", bad, err)
		}
	}
}

func TestWaybackCopy(t *testing.T) {
	var got struct{ query, auth, cookie, referer string }
	reply := `{"archived_snapshots":{"closest":{"available":true,"url":"http://web.archive.org/web/2020/https://x.test/"}}}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got.query, got.auth, got.cookie, got.referer = r.URL.Query().
			Get("url"),
			r.Header.Get(
				"Authorization",
			), r.Header.Get(
				"Cookie",
			), r.Header.Get(
				"Referer",
			)
		if r.URL.Path != "/wayback/available" {
			http.NotFound(w, r)
			return
		}
		w.Write([]byte(reply))
	}))
	defer srv.Close()
	s, err := New(
		t.TempDir(),
		secrets.NewMemory(),
		Options{WaybackBase: srv.URL, LinkClient: srv.Client()},
	)
	if err != nil {
		t.Fatal(err)
	}
	u, err := s.WaybackCopy(context.Background(), "https://x.test/")
	if err != nil || u != "https://web.archive.org/web/2020/https://x.test/" {
		t.Fatalf("%q %v", u, err)
	}
	if got.query != "https://x.test/" || got.auth != "" || got.cookie != "" || got.referer != "" {
		t.Errorf("request = %+v", got)
	}
	reply = `{"archived_snapshots":{}}`
	if _, err := s.WaybackCopy(context.Background(), "https://x.test/"); !errors.Is(
		err,
		ErrNotFound,
	) {
		t.Errorf("no snapshot: %v", err)
	}
	if _, err := s.WaybackCopy(context.Background(), "/posts/x/"); err == nil {
		t.Error("only external addresses go to archive.org")
	}
}
