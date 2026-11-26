package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/internal/testgit"
	"github.com/webxsid/pressroom/core/secrets"
)

const feedXML = `<?xml version="1.0"?><rss version="2.0"><channel><title>Field Notes</title><link>https://fn.example/</link>
<item><title>Owning your words</title><link>https://fn.example/owning</link><guid>g1</guid><pubDate>Wed, 19 Nov 2026 10:30:00 +0000</pubDate><description>&lt;p&gt;Hello &lt;b&gt;world&lt;/b&gt;&lt;/p&gt;</description></item>
<item><title>Weeknotes</title><link>https://fn.example/weeknotes</link><guid>g2</guid><pubDate>Tue, 18 Nov 2026 10:30:00 +0000</pubDate><description>Plain</description></item>
</channel></rss>`

func feedService(t *testing.T) (*Service, string) {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/feed.xml", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("If-None-Match") == `"e1"` {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", `"e1"`)
		fmt.Fprint(w, feedXML)
	})
	mux.HandleFunc("/blog", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(
			w,
			`<html><head><link rel="alternate" type="application/rss+xml" title="Posts" href="/feed.xml"></head></html>`,
		)
	})
	mux.HandleFunc(
		"/page",
		func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, `<html>not a feed</html>`) },
	)
	mux.HandleFunc(
		"/xrpc/app.bsky.feed.getAuthorFeed",
		func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprint(
				w,
				`{"feed":[{"post":{"uri":"at://did:plc:jo/app.bsky.feed.post/3kaaa","author":{"handle":"jo.example","displayName":"Jo"},"record":{"text":"New darkroom!","createdAt":"2026-11-19T12:00:00Z"}}}]}`,
			)
		},
	)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	s, err := New(
		t.TempDir(),
		secrets.NewMemory(),
		Options{HTTPClient: srv.Client(), AppViewBase: srv.URL},
	)
	if err != nil {
		t.Fatal(err)
	}
	return s, srv.URL
}

func TestFeedsStartEmptyWithNoRepository(t *testing.T) {
	s, _ := feedService(t)
	got, err := s.ListFeedSources()
	if err != nil || len(got) != 0 {
		t.Fatalf("ListFeedSources = %v, %v", got, err)
	}
	if items, err := s.ListFeedItems(FeedItemQuery{}); err != nil || len(items) != 0 {
		t.Fatalf("ListFeedItems = %v, %v", items, err)
	}
	if st, _ := s.GetReaderRepo(); st.Set {
		t.Fatal("reading set up a repository")
	}
}

func TestDiscoverFeeds(t *testing.T) {
	s, web := feedService(t)
	ctx := context.Background()
	got, err := s.DiscoverFeeds(ctx, web+"/blog")
	if err != nil || len(got) != 1 || got[0].URL != web+"/feed.xml" || got[0].Title != "Posts" {
		t.Fatalf("DiscoverFeeds = %+v, %v", got, err)
	}
	if got, _ := s.DiscoverFeeds(ctx, "@jo.example"); len(got) != 1 || got[0].Kind != "bluesky" {
		t.Fatalf("a handle = %+v", got)
	}
	bare := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			fmt.Fprint(w, `<html>no feeds here</html>`)
			return
		}
		http.NotFound(w, r)
	}))
	defer bare.Close()
	s.httpc = bare.Client()
	if _, err := s.DiscoverFeeds(ctx, bare.URL); !errors.Is(err, ErrNoFeedFound) {
		t.Fatalf("a page with no feed: %v", err)
	}
}

func TestSubscribeReadAndUnsubscribe(t *testing.T) {
	s, web := feedService(t)
	ctx := context.Background()

	if _, err := s.Subscribe(ctx, SubscribeInput{Kind: "feed", URL: web + "/page"}); err == nil {
		t.Fatal("subscribed to a page that is not a feed")
	}
	if st, _ := s.GetReaderRepo(); st.Set {
		t.Fatal("a refused subscription set up the repository")
	}

	src, err := s.Subscribe(
		ctx,
		SubscribeInput{Kind: "feed", URL: web + "/feed.xml", Folder: "Friends"},
	)
	if err != nil {
		t.Fatalf("Subscribe: %v", err)
	}
	if src.Title != "Field Notes" || src.Unread != 2 || src.Folder != "Friends" ||
		src.SiteURL != "https://fn.example/" {
		t.Fatalf("source = %+v", src)
	}
	if st, _ := s.GetReaderRepo(); !st.Set || st.RepoURL != "" {
		t.Fatalf("the Reader repository was not started on the device: %+v", st)
	}
	if _, err := s.Subscribe(ctx, SubscribeInput{Kind: "bluesky", URL: "at://jo.example"}); err != nil {
		t.Fatalf("Subscribe bluesky: %v", err)
	}

	items, err := s.ListFeedItems(FeedItemQuery{})
	if err != nil || len(items) != 3 || items[0].Title != "New darkroom!" ||
		items[1].Title != "Owning your words" {
		t.Fatalf("items = %+v, %v", items, err)
	}
	if only, _ := s.ListFeedItems(FeedItemQuery{Folder: "Friends"}); len(only) != 2 {
		t.Fatalf("folder filter: %d items", len(only))
	}
	d, err := s.GetFeedItem(items[1].SourceID, items[1].ID)
	if err != nil || !strings.Contains(d.Content, "Hello **world**") || d.Read {
		t.Fatalf("detail = %+v, %v", d, err)
	}

	if err := s.MarkFeedItem(d.SourceID, d.ID, true); err != nil {
		t.Fatal(err)
	}
	if list, _ := s.ListFeedSources(); list[0].Unread != 1 {
		t.Fatalf("unread after reading one = %d", list[0].Unread)
	}
	if unread, _ := s.ListFeedItems(FeedItemQuery{UnreadOnly: true}); len(unread) != 2 {
		t.Fatalf("unread-only = %d", len(unread))
	}
	if err := s.MarkFeedsRead("", "Friends"); err != nil {
		t.Fatal(err)
	}
	if list, _ := s.ListFeedSources(); list[0].Unread != 0 || list[1].Unread != 1 {
		t.Fatalf("after marking a folder read: %+v", list)
	}

	// A second refresh is conditional and adds nothing; the sources keep their items.
	res, err := s.RefreshFeeds(ctx, []string{src.ID})
	if err != nil || len(res) != 1 || res[0].Added != 0 || res[0].Error != "" {
		t.Fatalf("RefreshFeeds = %+v, %v", res, err)
	}

	// Subscriptions survive a restart (they are in the repository), and so do read marks (on the device).
	again, err := New(s.dataDir, secrets.NewMemory(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	if list, _ := again.ListFeedSources(); len(list) != 2 || list[0].Title != "Field Notes" ||
		list[0].Unread != 0 {
		t.Fatalf("after restart: %+v", list)
	}

	if err := s.UpdateSubscription(ctx, src.ID, "Notes", ""); err != nil {
		t.Fatal(err)
	}
	if list, _ := s.ListFeedSources(); list[0].Title != "Notes" || list[0].Folder != "" {
		t.Fatalf("after update: %+v", list[0])
	}
	if err := s.Unsubscribe(ctx, src.ID); err != nil {
		t.Fatal(err)
	}
	if list, _ := s.ListFeedSources(); len(list) != 1 {
		t.Fatalf("after unsubscribe: %+v", list)
	}
	if left, _ := s.feedStore().Items(src.ID); len(left) != 0 {
		t.Fatal("items remain after unsubscribing")
	}
	if err := s.Unsubscribe(ctx, src.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unsubscribing twice: %v", err)
	}
}

func TestRefreshRecordsAFailingFeed(t *testing.T) {
	s, web := feedService(t)
	ctx := context.Background()
	if _, err := s.Subscribe(ctx, SubscribeInput{Kind: "feed", URL: web + "/feed.xml"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ImportSubscriptions(ctx, `<opml version="2.0"><body><outline type="rss" text="Gone" xmlUrl="`+web+`/gone.xml"/></body></opml>`); err != nil {
		t.Fatal(err)
	}
	res, err := s.RefreshFeeds(ctx, nil)
	if err != nil || len(res) != 2 {
		t.Fatalf("RefreshFeeds = %+v, %v", res, err)
	}
	list, _ := s.ListFeedSources()
	var gone FeedSource
	for _, x := range list {
		if x.Title == "Gone" {
			gone = x
		}
	}
	if gone.ErrorStatus != 404 || gone.Error == "" || !gone.LastFetch.IsZero() {
		t.Fatalf("the failing feed = %+v", gone)
	}
}

func TestImportAndExportSubscriptions(t *testing.T) {
	s, _ := feedService(t)
	ctx := context.Background()
	const doc = `<opml version="2.0"><body><outline text="Dev"><outline type="rss" text="Hugo" xmlUrl="https://gohugo.io/index.xml"/></outline><outline type="rss" text="B" xmlUrl="https://b.example/rss"/></body></opml>`
	if n, err := s.ImportSubscriptions(ctx, doc); err != nil || n != 2 {
		t.Fatalf("ImportSubscriptions = %d, %v", n, err)
	}
	if n, _ := s.ImportSubscriptions(ctx, doc); n != 0 {
		t.Fatalf("importing again added %d", n)
	}
	out, err := s.ExportSubscriptions()
	if err != nil || !strings.Contains(out, "gohugo.io") || !strings.Contains(out, `text="Dev"`) {
		t.Fatalf("export = %q, %v", out, err)
	}
}

func TestSubscriptionsReachAnAttachedRepository(t *testing.T) {
	s, web := feedService(t)
	ctx := context.Background()
	if _, err := s.Subscribe(ctx, SubscribeInput{Kind: "feed", URL: web + "/feed.xml"}); err != nil {
		t.Fatal(err)
	}
	srv := testgit.New(t)
	url := srv.InitBare("reader")
	if _, err := s.AttachReaderRepo(ctx, url, "", ""); err != nil {
		t.Fatal(err)
	}
	if got, ok := remoteFile(t, url, SubscriptionsPath); !ok ||
		!strings.Contains(got, "/feed.xml") {
		t.Fatalf("remote subscriptions = %q %v", got, ok)
	}
	if _, err := s.Subscribe(ctx, SubscribeInput{Kind: "bluesky", URL: "at://jo.example"}); err != nil {
		t.Fatal(err)
	}
	if got, _ := remoteFile(t, url, SubscriptionsPath); !strings.Contains(got, "at://jo.example") {
		t.Fatalf("a later subscription did not reach the host: %q", got)
	}
}

func TestMarkFeedItemsInBulk(t *testing.T) {
	s, web := feedService(t)
	ctx := context.Background()
	src, err := s.Subscribe(ctx, SubscribeInput{Kind: "feed", URL: web + "/feed.xml"})
	if err != nil {
		t.Fatal(err)
	}
	items, _ := s.ListFeedItems(FeedItemQuery{SourceID: src.ID})
	if len(items) != 2 {
		t.Fatalf("items = %d", len(items))
	}
	refs := []FeedItemRef{
		{SourceID: src.ID, ItemID: items[0].ID},
		{SourceID: src.ID, ItemID: items[1].ID},
		{SourceID: src.ID, ItemID: "gone"},
	}
	if err := s.MarkFeedItems(refs, true); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.ListFeedItems(FeedItemQuery{SourceID: src.ID, UnreadOnly: true}); len(got) != 0 {
		t.Fatalf("still unread: %d", len(got))
	}
	if err := s.MarkFeedItems(refs[:1], false); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.ListFeedItems(FeedItemQuery{SourceID: src.ID, UnreadOnly: true}); len(
		got,
	) != 1 ||
		got[0].ID != items[0].ID {
		t.Fatalf("unread after marking one unread: %+v", got)
	}
}

func TestSubscribeUsesFeedTitleAndKeepsInitialLimitOnUnchangedRefresh(t *testing.T) {
	s, web := feedService(t)
	ctx := context.Background()
	src, err := s.Subscribe(
		ctx,
		SubscribeInput{Kind: "feed", URL: web + "/feed.xml", Title: "RSS 2.0", Limit: 1},
	)
	if err != nil {
		t.Fatal(err)
	}
	if src.Title != "Field Notes" {
		t.Fatalf("feed title lost to page link hint: %q", src.Title)
	}
	items, err := s.ListFeedItems(FeedItemQuery{})
	if err != nil || len(items) != 1 || items[0].Title != "Owning your words" {
		t.Fatalf("initial limit = %+v, %v", items, err)
	}
	results, err := s.RefreshFeeds(ctx, []string{src.ID})
	if err != nil || len(results) != 1 || results[0].Error != "" {
		t.Fatalf("refresh = %+v, %v", results, err)
	}
	items, err = s.ListFeedItems(FeedItemQuery{})
	if err != nil || len(items) != 1 || items[0].Title != "Owning your words" {
		t.Fatalf("unchanged refresh lost initial selection: %+v, %v", items, err)
	}
}

func TestSubscribeCustomLimitSurvivesChangedFeedRefresh(t *testing.T) {
	body := feedXML
	server := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, body) }),
	)
	defer server.Close()
	s, _ := feedService(t)
	ctx := context.Background()
	src, err := s.Subscribe(ctx, SubscribeInput{Kind: "feed", URL: server.URL, Limit: 1})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Subscribe(ctx, SubscribeInput{Kind: "feed", URL: server.URL, Limit: 100}); err != nil {
		t.Fatal(err)
	}
	if items, err := s.ListFeedItems(FeedItemQuery{}); err != nil || len(items) != 1 {
		t.Fatalf("following again backfilled old posts: %+v, %v", items, err)
	}
	body = strings.Replace(
		body,
		"</channel>",
		`<item><guid>new</guid><title>New post</title><pubDate>Fri, 20 Nov 2026 10:30:00 +0000</pubDate></item></channel>`,
		1,
	)
	results, err := s.RefreshFeeds(ctx, []string{src.ID})
	if err != nil || len(results) != 1 || results[0].Error != "" {
		t.Fatalf("refresh = %+v, %v", results, err)
	}
	items, err := s.ListFeedItems(FeedItemQuery{})
	if err != nil || len(items) != 2 || items[0].Title != "New post" ||
		items[1].Title != "Owning your words" {
		t.Fatalf("refresh backfilled skipped old posts: %+v, %v", items, err)
	}
}
