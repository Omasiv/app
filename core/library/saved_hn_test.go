package library

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Omasiv/app/core/repo"
)

// hnWeb answers for Hacker News' API and pages, with no network. A path that is not there is a 404.
type hnWeb map[string]string

func (w hnWeb) RoundTrip(r *http.Request) (*http.Response, error) {
	body, ok := w[r.URL.Host+r.URL.RequestURI()]
	code := http.StatusOK
	if !ok {
		code = http.StatusNotFound
	}
	return &http.Response{
		StatusCode: code, Header: http.Header{"Content-Type": {"text/html"}}, Body: io.NopCloser(strings.NewReader(body)), Request: r,
	}, nil
}

const (
	hnPage   = "https://news.ycombinator.com/item?id=7"
	hnAPI    = "hacker-news.firebaseio.com/v0/item/7.json"
	hnScrape = "<html><body><article><p>A comment that is long enough to look like the article of this page.</p></article></body></html>"
	article  = "<html><body><article><p>The article itself, which is also long enough to keep as a copy.</p></article></body></html>"
)

func hnLibrary(t *testing.T) *repo.Repo {
	t.Helper()
	dir := t.TempDir()
	if _, err := Slot(dir).Create(map[string][]byte{"README.md": []byte("# Library\n")}, "Start", sig); err != nil {
		t.Fatal(err)
	}
	r, err := Open(dir, repo.Options{})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestATextPostIsCopiedAsItsOwnText(t *testing.T) {
	ctx := context.Background()
	r := hnLibrary(t)
	c := &http.Client{Transport: hnWeb{
		hnAPI:                            `{"title":"Tell HN: X","text":"First &amp; last.<p>See <a href=\"https://a.example/p\">this</a>"}`,
		"news.ycombinator.com/item?id=7": hnScrape,
	}}
	const want = "First & last.\n\nSee [this](https://a.example/p)\n"
	s, err := SaveItem(ctx, c, r, SaveInput{URL: hnPage}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if s.Copy != CopyFetched || s.CopyText != want || s.URL != hnPage || s.Discussion != "" {
		t.Fatalf("saved = %+v", s)
	}
	// Fetching again reads the post again, not a comment on its page.
	if s, err = RefetchCopy(ctx, c, r, s.ID, time.Now()); err != nil || s.CopyText != want || s.CopyError != "" {
		t.Fatalf("refetched = %+v, %v", s, err)
	}
}

func TestATextPostWithNoTextHasNoCopy(t *testing.T) {
	c := &http.Client{Transport: hnWeb{hnAPI: `{"title":"Ask HN: X"}`, "news.ycombinator.com/item?id=7": hnScrape}}
	s, err := SaveItem(context.Background(), c, hnLibrary(t), SaveInput{URL: hnPage}, time.Now())
	if err != nil || s.Copy != CopyNone || s.CopyText != "" || s.CopyError == "" {
		t.Fatalf("saved = %+v, %v", s, err)
	}
}

func TestTheDiscussionIsNeverTakenForTheArticle(t *testing.T) {
	ctx := context.Background()
	r := hnLibrary(t)
	web := hnWeb{"news.ycombinator.com/item?id=7": hnScrape, "a.example/p": article}
	c := &http.Client{Transport: web}
	s, err := SaveItem(ctx, c, r, SaveInput{URL: hnPage}, time.Now())
	if err != nil || s.Copy != CopyNone || s.CopyError == "" || s.URL != hnPage {
		t.Fatalf("saved while Hacker News does not answer = %+v, %v", s, err)
	}
	// It answers now: the item gets its title, its article and its discussion.
	web[hnAPI] = `{"title":"T","url":"https://a.example/p"}`
	s, err = RefetchCopy(ctx, c, r, s.ID, time.Now())
	if err != nil || s.Title != "T" || s.URL != "https://a.example/p" || s.Site != "a.example" || s.Discussion != hnPage {
		t.Fatalf("refetched = %+v, %v", s, err)
	}
	if !strings.Contains(s.CopyText, "The article itself") || s.CopyError != "" {
		t.Fatalf("copy = %q, %q", s.CopyText, s.CopyError)
	}
}
