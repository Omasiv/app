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
	dataDir := t.TempDir()
	mustValue(t, ReaderRepoCreate(dataDir), &wire.ReaderRepo{})
	srv := readerServer(t)
	var src wire.ReaderSource
	mustValue(t, ReaderAddFeed(dataDir, srv.URL+"/feed.xml", "Bridge", ""), &src)
	if !src.Supported || src.ID == "" {
		t.Fatalf("source = %+v", src)
	}
	if r := ReaderAddFeed(dataDir, srv.URL+"/feed.xml", "", ""); r.Code != "alreadyExists" {
		t.Fatalf("duplicate: code = %q, want alreadyExists", r.Code)
	}
	if r := ReaderAddFeed(dataDir, "file:///etc/passwd", "", ""); r.Code != "invalid" {
		t.Fatalf("file address: code = %q, want invalid", r.Code)
	}
	var outcomes []wire.ReaderOutcome
	mustValue(t, ReaderRefresh(dataDir, ""), &outcomes)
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
	mustValue(t, ReaderSources(dataDir), &sources)
	if len(sources) != 1 || sources[0].Unread != 1 {
		t.Fatalf("sources = %+v, want one unread", sources)
	}
	if r := ReaderRemoveSource(dataDir, src.ID); r.Code != "" {
		t.Fatalf("remove: %s", r.Code)
	}
	mustValue(t, ReaderSources(dataDir), &sources)
	if len(sources) != 0 {
		t.Fatalf("after remove: %+v", sources)
	}
}

func TestReaderDiscoverThenAdd(t *testing.T) {
	dataDir := t.TempDir()
	mustValue(t, ReaderRepoCreate(dataDir), &wire.ReaderRepo{})
	srv := readerServer(t)
	var found []wire.ReaderCandidate
	mustValue(t, ReaderDiscover(srv.URL+"/feed.xml"), &found)
	if len(found) != 1 || found[0].Kind != "feed" || found[0].Title != "Bridge Blog" {
		t.Fatalf("discovered = %+v", found)
	}
	var src wire.ReaderSource
	mustValue(t, ReaderAddSource(dataDir, found[0].Kind, found[0].URL, found[0].Title, ""), &src)
	if !src.Supported {
		t.Fatalf("source = %+v", src)
	}
	var handle []wire.ReaderCandidate
	mustValue(t, ReaderDiscover("@jo.example"), &handle)
	if len(handle) != 1 || handle[0].Kind != "bluesky" {
		t.Fatalf("handle = %+v", handle)
	}
	var kept wire.ReaderSource
	mustValue(t, ReaderAddSource(dataDir, handle[0].Kind, handle[0].URL, handle[0].Title, ""), &kept)
	if kept.Supported {
		t.Fatal("an atproto source must be kept but not marked supported")
	}
	bare := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = fmt.Fprint(w, "<html><body>nothing</body></html>")
	}))
	t.Cleanup(bare.Close)
	if r := ReaderDiscover(bare.URL + "/"); r.Code != "notFound" {
		t.Fatalf("nothing found: code = %q, want notFound", r.Code)
	}
}

func TestReaderScheduleAndOptions(t *testing.T) {
	dataDir := t.TempDir()
	mustValue(t, ReaderRepoCreate(dataDir), &wire.ReaderRepo{})
	srv := readerServer(t)
	var src wire.ReaderSource
	mustValue(t, ReaderAddFeed(dataDir, srv.URL+"/feed.xml", "Bridge", ""), &src)
	var sched wire.ReaderSchedule
	mustValue(t, ReaderSchedule(dataDir), &sched)
	if len(sched.Due) != 1 || sched.NextAt != "" {
		t.Fatalf("a new source is due at once: %+v", sched)
	}
	if r := ReaderSetOptions(dataDir, src.ID, false, 60, false); r.Code != "" {
		t.Fatalf("set options: %s", r.Code)
	}
	var outcomes []wire.ReaderOutcome
	mustValue(t, ReaderRefresh(dataDir, ""), &outcomes)
	if len(outcomes) != 1 {
		t.Fatalf("refresh of everything fetched %d sources, want the one that is due", len(outcomes))
	}
	mustValue(t, ReaderSchedule(dataDir), &sched)
	if len(sched.Due) != 0 || sched.NextAt == "" {
		t.Fatalf("after a fetch with a 60-minute interval: %+v", sched)
	}
	mustValue(t, ReaderRefresh(dataDir, ""), &outcomes)
	if len(outcomes) != 0 {
		t.Fatalf("refresh of everything fetched a source still inside its interval: %+v", outcomes)
	}
	if r := ReaderSetOptions(dataDir, src.ID, false, -5, false); r.Code != "invalid" {
		t.Fatalf("negative interval: code = %q, want invalid", r.Code)
	}
	if r := ReaderSetOptions(dataDir, "nope", true, 0, false); r.Code != "notFound" {
		t.Fatalf("unknown source: code = %q, want notFound", r.Code)
	}
}

func TestReaderPostsOfSeveralFeeds(t *testing.T) {
	dataDir := t.TempDir()
	if r := ReaderPosts(dataDir, "{}"); r.Code != "notFound" {
		t.Fatalf("no repository: code = %q, want notFound", r.Code)
	}
	mustValue(t, ReaderRepoCreate(dataDir), &wire.ReaderRepo{})
	var ids []string
	for _, folder := range []string{"Code", ""} {
		var src wire.ReaderSource
		mustValue(t, ReaderAddFeed(dataDir, readerServer(t).URL+"/feed.xml", "Feed", folder), &src)
		ids = append(ids, src.ID)
	}
	mustValue(t, ReaderRefresh(dataDir, ""), &[]wire.ReaderOutcome{})

	list := func(query wire.ReaderPostQuery) wire.ReaderPostList {
		t.Helper()
		var out wire.ReaderPostList
		mustValue(t, ReaderPosts(dataDir, encode(query)), &out)
		return out
	}
	all := list(wire.ReaderPostQuery{Unread: true, Limit: 3})
	if len(all.Posts) != 3 || all.Total != 4 || all.Posts[0].Content != "" || all.Posts[0].Published < all.Posts[2].Published {
		t.Fatalf("every feed: %+v", all)
	}
	var one wire.ReaderItem
	mustValue(t, ReaderPost(dataDir, all.Posts[0].SourceID, all.Posts[0].ID), &one)
	if one.ID != all.Posts[0].ID || one.Title != all.Posts[0].Title {
		t.Fatalf("post = %+v", one)
	}
	if r := ReaderPost(dataDir, ids[0], "gone"); r.Code != "notFound" {
		t.Fatalf("a post that is gone: code = %q, want notFound", r.Code)
	}
	if r := ReaderPosts(dataDir, "["); r.Code != "invalid" {
		t.Fatalf("a bad query: code = %q, want invalid", r.Code)
	}

	if r := ReaderMarkPostsRead(dataDir, encode(wire.ReaderPostQuery{Folder: "Code", Limit: 1})); r.Code != "" {
		t.Fatalf("mark a folder read: %s", r.Code)
	}
	left := list(wire.ReaderPostQuery{Unread: true})
	if left.Total != 2 || left.Posts[0].SourceID != ids[1] {
		t.Fatalf("after the folder was read: %+v", left)
	}
	if r := ReaderMarkPostsRead(dataDir, "{}"); r.Code != "" {
		t.Fatalf("mark everything read: %s", r.Code)
	}
	if left := list(wire.ReaderPostQuery{Unread: true}); left.Total != 0 || left.Posts == nil {
		t.Fatalf("after everything was read: %+v", left)
	}
}
