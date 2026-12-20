package library

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/repo"
)

// A private library is read with no sign-in and no network: the download and the sync bring the files themselves.
func TestAPrivateLibraryIsReadOffline(t *testing.T) {
	ctx := context.Background()
	srv := testgit.New(t)
	url := srv.InitBare("library")
	srv.RequireAuth("sid", "secret")
	creds := repo.Options{Credentials: func(context.Context) (repo.Credential, error) {
		return repo.Credential{Username: "sid", Password: "secret"}, nil
	}}
	page := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<html><head><title>A page</title></head><body><article><p>Some text that is long enough to keep as the copy of the page.</p></article></body></html>"))
	}))
	t.Cleanup(page.Close)

	a, b := t.TempDir(), t.TempDir()
	if _, err := Slot(a).Create(map[string][]byte{"README.md": []byte("# Library\n")}, "Start", sig); err != nil {
		t.Fatal(err)
	}
	save := func(path string) Saved {
		t.Helper()
		r, err := Open(a, creds)
		if err != nil {
			t.Fatal(err)
		}
		s, err := SaveItem(ctx, page.Client(), r, SaveInput{URL: page.URL + path, Note: "why"}, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	first := save("/one")
	if _, err := Slot(a).Attach(ctx, url, "", creds); err != nil {
		t.Fatal(err)
	}
	if _, err := Slot(b).Set(ctx, url, Branch, "", creds); err != nil {
		t.Fatal(err)
	}
	// read opens the second device's library as the app does: with no credentials.
	read := func(want Saved, count int) {
		t.Helper()
		before := srv.Requests()
		r, err := Open(b, repo.Options{})
		if err != nil {
			t.Fatal(err)
		}
		items, err := ListSaved(ctx, r)
		if err != nil || len(items) != count {
			t.Fatalf("items = %v, %v; want %d", items, err, count)
		}
		got, err := GetSaved(ctx, r, want.ID)
		if err != nil || got.Note != "why" || got.CopyText != want.CopyText {
			t.Fatalf("item = %+v, %v", got, err)
		}
		if n := srv.Requests() - before; n != 0 {
			t.Errorf("reading asked the server %d times", n)
		}
	}
	read(first, 1)

	second := save("/two")
	for _, dir := range []string{a, b} {
		r, err := Open(dir, creds)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := Sync(ctx, r, time.Now()); err != nil {
			t.Fatal(err)
		}
	}
	read(second, 2)
}
