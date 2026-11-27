package api

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/webxsid/pressroom/core/secrets"
)

const articleHTML = `<!doctype html><html><head><meta charset="utf-8"><title>Fixture Article</title></head><body><article><h1>Fixture Article</h1>
<p>The first paragraph of the saved article has plenty of words, commas, and clauses, so the readability parser treats it as the main content of the page.</p>
<p>A second paragraph keeps going with more words, more commas, and more clauses, so that the body clearly wins over anything else on the page.</p></article></body></html>`

// web serves /article (HTML), /forbidden (403) and a fake HN API under /hn.
func web(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/article", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(articleHTML))
	})
	mux.HandleFunc(
		"/forbidden",
		func(w http.ResponseWriter, r *http.Request) { http.Error(w, "no", http.StatusForbidden) },
	)
	var srv *httptest.Server
	mux.HandleFunc("/hn/item/42.json", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"title":"HN Title","url":"` + srv.URL + `/article"}`))
	})
	srv = httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

// libService is a Service with a library on a fresh remote.
func libService(t *testing.T, srv *httptest.Server) (*Service, string) {
	t.Helper()
	_, url := seed(t)
	s, err := New(
		t.TempDir(),
		secrets.NewMemory(),
		Options{HTTPClient: srv.Client(), HNBase: srv.URL + "/hn"},
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetLibrary(context.Background(), url, "main", ""); err != nil {
		t.Fatal(err)
	}
	return s, url
}

// remoteFile reads path from the remote's main through a CLI clone.
func remoteFile(t *testing.T, url, path string) (string, bool) {
	t.Helper()
	w := t.TempDir()
	cli(t, w, "clone", url, ".")
	b, err := os.ReadFile(filepath.Join(w, path))
	if err != nil {
		return "", false
	}
	return string(b), true
}

func TestSaveItemFetched(t *testing.T) {
	srv := web(t)
	s, url := libService(t, srv)
	it, err := s.SaveItem(
		context.Background(),
		SaveItemInput{
			URL:        srv.URL + "/article",
			Note:       "read later",
			Highlights: []string{"a passage"},
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if it.Copy != "fetched" ||
		!strings.Contains(it.CopyText, "first paragraph of the saved article") {
		t.Errorf("copy = %q, %q", it.Copy, it.CopyText)
	}
	if it.Title != "Fixture Article" || it.Note != "read later" || len(it.HighlightList) != 1 ||
		it.Highlights != 1 {
		t.Errorf("item = %+v", it)
	}
	if !strings.HasPrefix(it.ID, s.now().UTC().Format("20060102")+"-fixture-article-") {
		t.Errorf("ID = %q", it.ID)
	}
	if _, err := s.SyncLibrary(context.Background()); err != nil {
		t.Fatal(err)
	}
	yml, ok := remoteFile(t, url, "saved/"+it.ID+"/item.yml")
	if !ok || !strings.Contains(yml, "copy: fetched") ||
		!strings.Contains(yml, "note: read later") {
		t.Errorf("item.yml on remote = %q, %v", yml, ok)
	}
	if md, ok := remoteFile(t, url, "saved/"+it.ID+"/copy.md"); !ok || md != it.CopyText {
		t.Errorf("copy.md on remote = %q, %v", md, ok)
	}
}

func TestSaveItemHN(t *testing.T) {
	srv := web(t)
	s, _ := libService(t, srv)
	it, err := s.SaveItem(
		context.Background(),
		SaveItemInput{URL: "https://news.ycombinator.com/item?id=42"},
	)
	if err != nil {
		t.Fatal(err)
	}
	if it.URL != srv.URL+"/article" || it.Discussion != "https://news.ycombinator.com/item?id=42" ||
		it.Title != "HN Title" {
		t.Errorf("item = %+v", it.SavedItemSummary)
	}
}

func TestSaveItemFetchFails(t *testing.T) {
	srv := web(t)
	s, url := libService(t, srv)
	it, err := s.SaveItem(context.Background(), SaveItemInput{URL: srv.URL + "/forbidden"})
	if err != nil {
		t.Fatal(err)
	}
	if it.Copy != "none" || !strings.Contains(it.CopyError, "403") {
		t.Errorf("copy = %q, error %q", it.Copy, it.CopyError)
	}
	if _, ok := remoteFile(t, url, "saved/"+it.ID+"/copy.md"); ok {
		t.Error("copy.md written for a failed fetch")
	}
}

func TestSaveItemDuplicate(t *testing.T) {
	srv := web(t)
	s, _ := libService(t, srv)
	ctx := context.Background()
	first, err := s.SaveItem(
		ctx,
		SaveItemInput{URL: srv.URL + "/article", Highlights: []string{"one"}},
	)
	if err != nil {
		t.Fatal(err)
	}
	second, err := s.SaveItem(
		ctx,
		SaveItemInput{URL: srv.URL + "/article", Highlights: []string{"two"}, Note: "again"},
	)
	if err != nil {
		t.Fatal(err)
	}
	if second.ID != first.ID || len(second.HighlightList) != 2 || second.Note != "again" {
		t.Errorf("second = %+v", second)
	}
	list, err := s.ListSaved()
	if err != nil || len(list) != 1 {
		t.Errorf("ListSaved = %d items, %v", len(list), err)
	}
}

func TestUpdateSavedPaste(t *testing.T) {
	srv := web(t)
	s, url := libService(t, srv)
	ctx := context.Background()
	it, err := s.SaveItem(ctx, SaveItemInput{URL: srv.URL + "/forbidden"})
	if err != nil {
		t.Fatal(err)
	}
	text := "pasted text"
	it, err = s.UpdateSaved(ctx, it.ID, SavedItemEdit{CopyText: &text})
	if err != nil {
		t.Fatal(err)
	}
	if it.Copy != "pasted" || it.CopyError != "" {
		t.Errorf("copy = %q, error %q", it.Copy, it.CopyError)
	}
	if _, err := s.SyncLibrary(ctx); err != nil {
		t.Fatal(err)
	}
	if md, _ := remoteFile(t, url, "saved/"+it.ID+"/copy.md"); md != "pasted text" {
		t.Errorf("copy.md = %q", md)
	}
	got, err := s.GetSaved(it.ID)
	if err != nil || got.CopyText != "pasted text" {
		t.Errorf("GetSaved = %q, %v", got.CopyText, err)
	}
}

func TestRefetchCopy(t *testing.T) {
	srv := web(t)
	s, _ := libService(t, srv)
	ctx := context.Background()
	it, err := s.SaveItem(ctx, SaveItemInput{URL: srv.URL + "/article"})
	if err != nil {
		t.Fatal(err)
	}
	empty := ""
	if _, err := s.UpdateSaved(ctx, it.ID, SavedItemEdit{CopyText: &empty}); err != nil {
		t.Fatal(err)
	}
	it, err = s.RefetchCopy(ctx, it.ID)
	if err != nil || it.Copy != "fetched" || it.CopyText == "" {
		t.Errorf("RefetchCopy = %q %q, %v", it.Copy, it.CopyText, err)
	}
}

func TestDeleteSaved(t *testing.T) {
	srv := web(t)
	s, url := libService(t, srv)
	ctx := context.Background()
	it, err := s.SaveItem(ctx, SaveItemInput{URL: srv.URL + "/article"})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteSaved(ctx, it.ID); err != nil {
		t.Fatal(err)
	}
	if _, ok := remoteFile(t, url, "saved/"+it.ID+"/item.yml"); ok {
		t.Error("item still on the remote")
	}
	if _, err := s.GetSaved(it.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("GetSaved err = %v", err)
	}
	if err := s.DeleteSaved(ctx, "nope"); !errors.Is(err, ErrNotFound) {
		t.Errorf("DeleteSaved unknown err = %v", err)
	}
}

func TestListSavedOrder(t *testing.T) {
	srv := web(t)
	s, _ := libService(t, srv)
	ctx := context.Background()
	day := s.now()
	clock := day
	s.now = func() time.Time { return clock }
	a, _ := s.SaveItem(ctx, SaveItemInput{URL: srv.URL + "/article"})
	clock = day.Add(time.Hour)
	b, _ := s.SaveItem(ctx, SaveItemInput{URL: srv.URL + "/forbidden"})
	list, err := s.ListSaved()
	if err != nil || len(list) != 2 || list[0].ID != b.ID || list[1].ID != a.ID {
		t.Errorf("ListSaved = %+v, %v", list, err)
	}
}

func TestSavedNoLibrary(t *testing.T) {
	s := newService(t, t.TempDir())
	if _, err := s.ListSaved(); !errors.Is(err, ErrNoLibrary) {
		t.Errorf("ListSaved err = %v", err)
	}
	if _, err := s.SaveItem(context.Background(), SaveItemInput{URL: "https://example.com"}); !errors.Is(
		err,
		ErrNoLibrary,
	) {
		t.Errorf("SaveItem err = %v", err)
	}
}

func TestSaveItemRemoteMoved(t *testing.T) {
	srv := web(t)
	s, url := libService(t, srv)
	w := t.TempDir()
	cli(t, w, "clone", url, ".")
	os.MkdirAll(filepath.Join(w, "saved/20200101-other-0000"), 0o755)
	os.WriteFile(
		filepath.Join(w, "saved/20200101-other-0000/item.yml"),
		[]byte(
			"url: https://other.example/\ntitle: Other\nsaved: 2020-01-01T00:00:00Z\ncopy: none\n",
		),
		0o644,
	)
	cli(t, w, "add", ".")
	cli(t, w, "commit", "-m", "other device")
	cli(t, w, "push", "origin", "HEAD:main")

	if _, err := s.SyncLibrary(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SaveItem(context.Background(), SaveItemInput{URL: srv.URL + "/article"}); err != nil {
		t.Fatal(err)
	}
	list, err := s.ListSaved()
	if err != nil || len(list) != 2 {
		t.Errorf("ListSaved = %d, %v", len(list), err)
	}
}

func TestSaveItemRejectsBadURL(t *testing.T) {
	srv := web(t)
	s, _ := libService(t, srv)
	for _, u := range []string{"", "not a url", "file:///etc/passwd"} {
		if _, err := s.SaveItem(context.Background(), SaveItemInput{URL: u}); err == nil {
			t.Errorf("SaveItem(%q): want an error", u)
		}
	}
}

func TestEditKeepsLargeCopyOnAnotherDevice(t *testing.T) {
	big := "<!doctype html><html><head><title>Big</title></head><body><article><h1>Big</h1>" +
		strings.Repeat(
			"<p>A long paragraph of words, with commas, and clauses, repeated to make the copy larger than the blob limit.</p>",
			12000,
		) +
		"</article></body></html>"
	mux := http.NewServeMux()
	mux.HandleFunc("/big", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(big))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	s, url := libService(t, srv)
	ctx := context.Background()
	it, err := s.SaveItem(ctx, SaveItemInput{URL: srv.URL + "/big"})
	if err != nil {
		t.Fatal(err)
	}
	if len(it.CopyText) <= blobLimit {
		t.Fatalf("copy is %d bytes, want more than the blob limit", len(it.CopyText))
	}
	if _, err := s.SyncLibrary(ctx); err != nil {
		t.Fatal(err)
	}
	other, err := New(t.TempDir(), secrets.NewMemory(), Options{HTTPClient: srv.Client()})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := other.SetLibrary(ctx, url, "main", ""); err != nil {
		t.Fatal(err)
	}
	note := "edited"
	got, err := other.UpdateSaved(ctx, it.ID, SavedItemEdit{Note: &note})
	if err != nil {
		t.Fatal(err)
	}
	if got.CopyText != it.CopyText {
		t.Errorf(
			"UpdateSaved returned a %d-byte copy, want %d",
			len(got.CopyText),
			len(it.CopyText),
		)
	}
	again, err := other.SaveItem(
		ctx,
		SaveItemInput{URL: srv.URL + "/big", Highlights: []string{"h"}},
	)
	if err != nil {
		t.Fatal(err)
	}
	if again.CopyText != it.CopyText {
		t.Errorf(
			"SaveItem (existing) returned a %d-byte copy, want %d",
			len(again.CopyText),
			len(it.CopyText),
		)
	}
}

func TestSavedRejectsDotIDs(t *testing.T) {
	srv := web(t)
	s, _ := libService(t, srv)
	for _, id := range []string{".", "..", "a/b"} {
		if err := s.DeleteSaved(context.Background(), id); !errors.Is(err, ErrNotFound) {
			t.Errorf("DeleteSaved(%q) err = %v, want ErrNotFound", id, err)
		}
	}
}
