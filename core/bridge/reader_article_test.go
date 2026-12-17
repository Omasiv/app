package bridge

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/Omasiv/app/core/wire"
)

func TestReaderReadArticleReturnsTheMainContent(t *testing.T) {
	page, err := os.ReadFile("../clip/testdata/article.html")
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/article":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(page)
		case "/data":
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprint(w, `{"a":1}`)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)

	var art wire.ReaderArticle
	mustValue(t, ReaderReadArticle(srv.URL+"/article"), &art)
	if art.Markdown == "" || art.Title == "" || !strings.HasSuffix(art.URL, "/article") {
		t.Fatalf("article = %+v", art)
	}
	if r := ReaderReadArticle(srv.URL + "/data"); r.Code != "invalid" {
		t.Fatalf("a JSON page: code = %q, want invalid", r.Code)
	}
	if r := ReaderReadArticle("ftp://example.org/x"); r.Code == "" {
		t.Fatal("a non-web address must be refused")
	}
}
