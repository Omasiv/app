package library

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

// articleServer serves the article at /article while *up is true, and 404 otherwise.
func articleServer(t *testing.T, up *bool) *httptest.Server {
	t.Helper()
	page, err := os.ReadFile("../clip/testdata/article.html")
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/article" && *up {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(page)
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestSaveItemKeepsACopyAndUpdatesTheSameLink(t *testing.T) {
	up := true
	srv := articleServer(t, &up)
	_, r := newLibrary(t)
	ctx := context.Background()
	c := srv.Client()

	first, err := SaveItem(ctx, c, r, SaveInput{URL: srv.URL + "/article", Note: "read later"}, t0)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(first.ID, "20261217-") || first.Copy != CopyFetched || first.CopyText == "" || first.Title == "" {
		t.Fatalf("saved = %+v", first)
	}
	if first.Note != "read later" {
		t.Fatalf("note = %q", first.Note)
	}
	again, err := SaveItem(ctx, c, r, SaveInput{
		URL: srv.URL + "/article", Note: "now", Highlights: []string{"a passage"},
		Quotes: []Quote{{Text: "another", Note: "why"}},
	}, t0.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if again.ID != first.ID || again.Note != "now" || len(again.HighlightList) != 2 {
		t.Fatalf("updated = %+v", again)
	}
	list, err := ListSaved(context.Background(), r)
	if err != nil || len(list) != 1 {
		t.Fatalf("list = %+v, %v", list, err)
	}
}

func TestSaveItemKeepsAQuoteOnce(t *testing.T) {
	up := true
	srv := articleServer(t, &up)
	_, r := newLibrary(t)
	var got Saved
	for _, q := range []Quote{{Text: "a passage", Note: "why"}, {Text: " a passage\n"}, {Text: "another"}, {Text: "another", Note: "later"}} {
		var err error
		in := SaveInput{URL: srv.URL + "/article", Quotes: []Quote{q}}
		if got, err = SaveItem(context.Background(), srv.Client(), r, in, t0); err != nil {
			t.Fatal(err)
		}
	}
	h := got.HighlightList
	if len(h) != 2 || h[0].Text != "a passage" || h[0].Note != "why" || h[1].Text != "another" || h[1].Note != "later" {
		t.Fatalf("highlights = %+v", h)
	}
}

func TestSaveItemRecordsAFailedCopyAndRefusesOtherSchemes(t *testing.T) {
	up := true
	srv := articleServer(t, &up)
	_, r := newLibrary(t)
	ctx := context.Background()

	saved, err := SaveItem(ctx, srv.Client(), r, SaveInput{URL: srv.URL + "/gone"}, t0)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Copy != CopyNone || saved.CopyError == "" || saved.ID == "" {
		t.Fatalf("a link whose page fails should still be saved with the failure: %+v", saved)
	}
	if _, err := SaveItem(ctx, srv.Client(), r, SaveInput{URL: "ftp://example.org/x"}, t0); !errors.Is(err, ErrSavedURL) {
		t.Fatalf("ftp: err = %v, want ErrSavedURL", err)
	}
}

func TestListIsNewestFirst(t *testing.T) {
	up := true
	srv := articleServer(t, &up)
	_, r := newLibrary(t)
	ctx := context.Background()
	old, err := SaveItem(ctx, srv.Client(), r, SaveInput{URL: srv.URL + "/gone"}, t0)
	if err != nil {
		t.Fatal(err)
	}
	newer, err := SaveItem(ctx, srv.Client(), r, SaveInput{URL: srv.URL + "/article"}, t0.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	list, err := ListSaved(context.Background(), r)
	if err != nil || len(list) != 2 || list[0].ID != newer.ID || list[1].ID != old.ID {
		t.Fatalf("list = %+v, %v", list, err)
	}
}

func TestUpdateChangesTheNoteAndTheCopy(t *testing.T) {
	up := true
	srv := articleServer(t, &up)
	_, r := newLibrary(t)
	saved, err := SaveItem(context.Background(), srv.Client(), r, SaveInput{URL: srv.URL + "/article"}, t0)
	if err != nil {
		t.Fatal(err)
	}
	note := "kept"
	pasted := "My own copy."
	got, err := UpdateSaved(context.Background(), r, saved.ID, SavedEdit{Note: &note, CopyText: &pasted}, t0)
	if err != nil {
		t.Fatal(err)
	}
	if got.Note != "kept" || got.Copy != CopyPasted || got.CopyText != pasted {
		t.Fatalf("updated = %+v", got)
	}
	empty := ""
	got, err = UpdateSaved(context.Background(), r, saved.ID, SavedEdit{CopyText: &empty}, t0)
	if err != nil {
		t.Fatal(err)
	}
	if got.Copy != CopyNone || got.CopyText != "" {
		t.Fatalf("copy removed = %+v", got)
	}
}

func TestRefetchReplacesTheCopyOrKeepsItWithTheReason(t *testing.T) {
	up := true
	srv := articleServer(t, &up)
	_, r := newLibrary(t)
	ctx := context.Background()
	saved, err := SaveItem(ctx, srv.Client(), r, SaveInput{URL: srv.URL + "/article"}, t0)
	if err != nil {
		t.Fatal(err)
	}
	pasted := "Old text."
	if _, err := UpdateSaved(context.Background(), r, saved.ID, SavedEdit{CopyText: &pasted}, t0); err != nil {
		t.Fatal(err)
	}
	// The page is there: the pasted copy is replaced by the fetched text.
	again, err := RefetchCopy(ctx, srv.Client(), r, saved.ID, t0)
	if err != nil || again.Copy != CopyFetched || again.CopyText == pasted || again.CopyError != "" {
		t.Fatalf("refetch = %+v, %v", again, err)
	}
	// The page is gone: the copy stays, and the failure is recorded.
	up = false
	kept, err := RefetchCopy(ctx, srv.Client(), r, saved.ID, t0.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if kept.CopyText != again.CopyText || kept.CopyError == "" || kept.Copy != CopyFetched {
		t.Fatalf("after a failed refetch: %+v", kept)
	}
}

func TestDeleteRemovesTheItemAndItsCopy(t *testing.T) {
	up := true
	srv := articleServer(t, &up)
	_, r := newLibrary(t)
	saved, err := SaveItem(context.Background(), srv.Client(), r, SaveInput{URL: srv.URL + "/article"}, t0)
	if err != nil {
		t.Fatal(err)
	}
	if err := DeleteSaved(context.Background(), r, saved.ID, t0); err != nil {
		t.Fatal(err)
	}
	if _, err := GetSaved(context.Background(), r, saved.ID); !errors.Is(err, ErrSavedNotFound) {
		t.Fatalf("after delete: err = %v, want ErrSavedNotFound", err)
	}
	if _, err := GetSaved(context.Background(), r, "../escape"); !errors.Is(err, ErrSavedNotFound) {
		t.Fatalf("path id: err = %v, want ErrSavedNotFound", err)
	}
	if err := DeleteSaved(context.Background(), r, saved.ID, t0); !errors.Is(err, ErrSavedNotFound) {
		t.Fatalf("second delete: err = %v, want ErrSavedNotFound", err)
	}
}
