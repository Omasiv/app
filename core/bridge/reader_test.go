package bridge

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Omasiv/app/core/wire"
)

const readerFeed = `<?xml version="1.0"?>
<rss version="2.0"><channel><title>Bridge Blog</title><link>SERVER/</link>
<item><title>First</title><link>https://blog.example/first</link><guid>first</guid><description>Hello</description></item>
<item><title>Second</title><link>https://blog.example/second</link><guid>second</guid><enclosure url="https://cdn.example/2.mp3" type="audio/mpeg" length="9"/><description>Again</description></item>
</channel></rss>`

func readerServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/rss+xml")
		_, _ = fmt.Fprint(w, strings.ReplaceAll(readerFeed, "SERVER", "http://"+r.Host))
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
	if r := ReaderRemoveSources(dataDir, encode([]string{src.ID})); r.Code != "" {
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
	bsky := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "getProfile") {
			_, _ = fmt.Fprint(w, `{"did":"did:plc:jo","handle":"jo.example","displayName":"Jo"}`)
			return
		}
		_, _ = fmt.Fprint(w, `{"feed":[{"post":{"uri":"at://did:plc:jo/app.bsky.feed.post/1","author":{"did":"did:plc:jo","handle":"jo.example","avatar":"https://cdn.example/jo.jpg"},"record":{"text":"Hello"}}}]}`)
	}))
	prev := readerAppView
	readerAppView = bsky.URL
	t.Cleanup(func() { readerAppView = prev; bsky.Close() })
	var handle []wire.ReaderCandidate
	mustValue(t, ReaderDiscover("@jo.example"), &handle)
	if len(handle) != 1 || handle[0].Kind != "bluesky" {
		t.Fatalf("handle = %+v", handle)
	}
	var kept wire.ReaderSource
	mustValue(t, ReaderAddSource(dataDir, handle[0].Kind, handle[0].URL, handle[0].Title, ""), &kept)
	if !kept.Supported || kept.Title != "Jo" {
		t.Fatalf("a Bluesky source = %+v", kept)
	}
	mustValue(t, ReaderRefresh(dataDir, encode([]string{kept.ID})), &[]wire.ReaderOutcome{})
	var sources []wire.ReaderSource
	mustValue(t, ReaderSources(dataDir), &sources)
	if got := sources[1]; got.Unread != 1 || got.SiteURL != "https://bsky.app/profile/jo.example" || got.Icon != "https://cdn.example/jo.jpg" {
		t.Fatalf("after a refresh = %+v", got)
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
	change := func(minutes int, id string) *Reply {
		return ReaderChangeSources(dataDir, encode([]string{id}), encode(wire.ReaderSourceChange{Fields: []string{"everyMinutes"}, EveryMinutes: minutes}))
	}
	var sched wire.ReaderSchedule
	mustValue(t, ReaderSchedule(dataDir), &sched)
	if len(sched.Due) != 1 || sched.NextAt != "" {
		t.Fatalf("a new source is due at once: %+v", sched)
	}
	if r := change(60, src.ID); r.Code != "" {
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
	if r := change(-5, src.ID); r.Code != "invalid" {
		t.Fatalf("negative interval: code = %q, want invalid", r.Code)
	}
	if r := change(0, "nope"); r.Code != "notFound" {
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
	want := wire.ReaderEnclosure{}
	if one.Title == "Second" {
		want = wire.ReaderEnclosure{URL: "https://cdn.example/2.mp3", Type: "audio/mpeg"}
	}
	if one.Enclosure != want {
		t.Fatalf("enclosure = %+v, want %+v", one.Enclosure, want)
	}
	if found := list(wire.ReaderPostQuery{Words: "SECOND again", SourceID: ids[0]}); found.Total != 1 || found.Posts[0].Title != "Second" || found.Posts[0].Enclosure.URL == "" {
		t.Fatalf("search: %+v", found)
	}
	if r := ReaderMarkPostsRead(dataDir, encode(wire.ReaderPostQuery{Words: "second"})); r.Code != "invalid" {
		t.Fatalf("mark a search read: code = %q, want invalid", r.Code)
	}
	var sources []wire.ReaderSource
	mustValue(t, ReaderSources(dataDir), &sources)
	if !strings.HasSuffix(sources[0].Icon, "/favicon.ico") {
		t.Fatalf("icon = %q", sources[0].Icon)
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

func TestReaderManagesSeveralFeeds(t *testing.T) {
	dataDir := t.TempDir()
	mustValue(t, ReaderRepoCreate(dataDir), &wire.ReaderRepo{})
	var ids []string
	for _, name := range []string{"a", "b", "c"} {
		var src wire.ReaderSource
		mustValue(t, ReaderAddFeed(dataDir, "https://"+name+".example/feed", name, "Old"), &src)
		ids = append(ids, src.ID)
	}
	list := func() []wire.ReaderSource {
		var out []wire.ReaderSource
		mustValue(t, ReaderSources(dataDir), &out)
		return out
	}
	change := func(ids []string, c wire.ReaderSourceChange) string {
		return ReaderChangeSources(dataDir, encode(ids), encode(c)).Code
	}
	if code := change(ids[:2], wire.ReaderSourceChange{Fields: []string{"folder", "paused"}, Folder: " New ", Paused: true, Title: "ignored"}); code != "" {
		t.Fatalf("move and pause: %s", code)
	}
	if code := change(ids[2:], wire.ReaderSourceChange{Fields: []string{"title", "everyMinutes", "readable"}, Title: " See ", EveryMinutes: 60, Readable: true}); code != "" {
		t.Fatalf("settings: %s", code)
	}
	// The file groups by folder, so the rows are found by id.
	got := map[string]wire.ReaderSource{}
	for _, s := range list() {
		got[s.ID] = s
	}
	a, b, c := got[ids[0]], got[ids[1]], got[ids[2]]
	if a.Folder != "New" || !a.Paused || a.Title != "a" || b.Folder != "New" || !b.Paused {
		t.Fatalf("after the move: %+v %+v", a, b)
	}
	if c.Title != "See" || c.EveryMinutes != 60 || !c.Readable || c.Folder != "Old" || c.Paused {
		t.Fatalf("after the settings: %+v", c)
	}

	before := encode(list())
	for name, tc := range map[string]struct {
		ids    []string
		change wire.ReaderSourceChange
		want   string
	}{
		"one is gone":       {[]string{ids[0], "nope"}, wire.ReaderSourceChange{Fields: []string{"folder"}}, "notFound"},
		"title for several": {ids, wire.ReaderSourceChange{Fields: []string{"title"}, Title: "x"}, "invalid"},
		"empty title":       {ids[:1], wire.ReaderSourceChange{Fields: []string{"title"}, Title: " "}, "invalid"},
		"unknown field":     {ids[:1], wire.ReaderSourceChange{Fields: []string{"url"}}, "invalid"},
	} {
		if code := change(tc.ids, tc.change); code != tc.want {
			t.Errorf("%s: code = %q, want %q", name, code, tc.want)
		}
	}
	if after := encode(list()); after != before {
		t.Fatalf("a refused change changed something:\n%s\n%s", before, after)
	}
	if r := ReaderRemoveSources(dataDir, encode([]string{ids[0], ids[2], "nope"})); r.Code != "" {
		t.Fatalf("remove: %s", r.Code)
	}
	if left := list(); len(left) != 1 || left[0].ID != ids[1] {
		t.Fatalf("left: %+v", left)
	}
}

func TestReaderFollowsAFeedThatMoved(t *testing.T) {
	dataDir := t.TempDir()
	mustValue(t, ReaderRepoCreate(dataDir), &wire.ReaderRepo{})
	target := readerServer(t)
	old := httptest.NewServer(http.RedirectHandler(target.URL+"/feed.xml", http.StatusMovedPermanently))
	t.Cleanup(old.Close)
	var src wire.ReaderSource
	mustValue(t, ReaderAddFeed(dataDir, old.URL+"/feed", "Mine", "Code"), &src)
	mustValue(t, ReaderRefresh(dataDir, ""), &[]wire.ReaderOutcome{})
	var moves wire.ReaderMoves
	mustValue(t, ReaderFollowMoves(dataDir, encode([]string{src.ID, "nope"})), &moves)
	var after []wire.ReaderSource
	mustValue(t, ReaderSources(dataDir), &after)
	if len(moves.Failed) != 0 || len(after) != 1 || after[0].URL != target.URL+"/feed.xml" || after[0].MovedTo != "" ||
		after[0].Title != "Mine" || after[0].Folder != "Code" || after[0].Unread != 2 {
		t.Fatalf("moves %+v, after %+v", moves, after)
	}
	mustValue(t, ReaderFollowMoves(dataDir, encode([]string{after[0].ID})), &moves)
	if len(moves.Failed) != 1 {
		t.Fatalf("a feed that has not moved: %+v", moves)
	}
}
