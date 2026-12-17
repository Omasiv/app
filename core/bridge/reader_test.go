package bridge

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Omasiv/app/core/wire"
)

const readerFeed = `<?xml version="1.0"?>
<rss version="2.0"><channel><title>Bridge Blog</title><link>https://blog.example/</link>
<item><title>First</title><link>https://blog.example/first</link><guid>first</guid><description>Hello</description></item>
<item><title>Second</title><link>https://blog.example/second</link><guid>second</guid><description>Again</description></item>
</channel></rss>`

func readerServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/rss+xml")
		_, _ = fmt.Fprint(w, readerFeed)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestReaderAddRefreshReadAndRemove(t *testing.T) {
	readerDir, dataDir := t.TempDir(), t.TempDir()
	srv := readerServer(t)
	var src wire.ReaderSource
	mustValue(t, ReaderAddFeed(readerDir, dataDir, srv.URL+"/feed.xml", "Bridge", ""), &src)
	if !src.Supported || src.ID == "" {
		t.Fatalf("source = %+v", src)
	}
	if r := ReaderAddFeed(readerDir, dataDir, srv.URL+"/feed.xml", "", ""); r.Code != "alreadyExists" {
		t.Fatalf("duplicate: code = %q, want alreadyExists", r.Code)
	}
	if r := ReaderAddFeed(readerDir, dataDir, "file:///etc/passwd", "", ""); r.Code != "invalid" {
		t.Fatalf("file address: code = %q, want invalid", r.Code)
	}
	var outcomes []wire.ReaderOutcome
	mustValue(t, ReaderRefresh(readerDir, dataDir, ""), &outcomes)
	if len(outcomes) != 1 || outcomes[0].Error != "" || outcomes[0].Added != 2 {
		t.Fatalf("outcomes = %+v", outcomes)
	}
	var items []wire.ReaderItem
	mustValue(t, ReaderItems(dataDir, src.ID), &items)
	if len(items) != 2 || items[0].Read || items[0].Tags == nil {
		t.Fatalf("items = %+v", items)
	}
	if r := ReaderSetRead(dataDir, src.ID, `["`+items[0].ID+`"]`, true); r.Code != "" {
		t.Fatalf("mark read: %s", r.Code)
	}
	var sources []wire.ReaderSource
	mustValue(t, ReaderSources(readerDir, dataDir), &sources)
	if len(sources) != 1 || sources[0].Unread != 1 {
		t.Fatalf("sources = %+v, want one unread", sources)
	}
	if r := ReaderRemoveSource(readerDir, dataDir, src.ID); r.Code != "" {
		t.Fatalf("remove: %s", r.Code)
	}
	mustValue(t, ReaderSources(readerDir, dataDir), &sources)
	if len(sources) != 0 {
		t.Fatalf("after remove: %+v", sources)
	}
}
