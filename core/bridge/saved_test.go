package bridge

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/Omasiv/app/core/wire"
)

func TestSavedItemsOverTheBridge(t *testing.T) {
	page, err := os.ReadFile("../clip/testdata/article.html")
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/article" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(page)
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(srv.Close)

	dir := t.TempDir()
	mustValue(t, LibraryCreate(dir), &wire.LibraryStatus{})
	var list wire.SavedList
	mustValue(t, SavedList(dir), &list)
	if len(list.Items) != 0 {
		t.Fatalf("a new library has saved items: %+v", list)
	}

	var s wire.SavedItem
	mustValue(t, SavedSave(dir, fmt.Sprintf(`{"url":%q,"note":"later","highlights":["a passage"]}`, srv.URL+"/article")), &s)
	if s.Copy != "fetched" || s.CopyText == "" || s.Note != "later" || len(s.HighlightList) != 1 {
		t.Fatalf("saved = %+v", s)
	}
	mustValue(t, SavedGet(dir, s.ID), &s)
	if s.CopyText == "" {
		t.Fatalf("get = %+v", s)
	}
	mustValue(t, SavedUpdate(dir, s.ID, `{"note":"changed","highlights":[{"text":"kept","added":"2026-12-17T09:00:00Z","note":"why"}]}`), &s)
	if s.Note != "changed" || len(s.HighlightList) != 1 || s.HighlightList[0].Note != "why" {
		t.Fatalf("updated = %+v", s)
	}
	if r := SavedUpdate(dir, s.ID, `{"highlights":[{"text":"x","added":"not a time"}]}`); r.Code != "invalid" {
		t.Fatalf("bad time: code = %q, want invalid", r.Code)
	}
	if r := SavedSave(dir, `{"url":"ftp://example.org/x"}`); r.Code != "invalid" {
		t.Fatalf("ftp: code = %q, want invalid", r.Code)
	}
	if r := SavedGet(dir, "missing"); r.Code != "notFound" {
		t.Fatalf("missing: code = %q, want notFound", r.Code)
	}
	mustValue(t, SavedList(dir), &list)
	if len(list.Items) != 1 {
		t.Fatalf("list = %+v", list)
	}
	if r := SavedDelete(dir, s.ID); r.Code != "" {
		t.Fatalf("delete: code = %q", r.Code)
	}
	if r := SavedGet(dir, s.ID); r.Code != "notFound" {
		t.Fatalf("after delete: code = %q, want notFound", r.Code)
	}
}
