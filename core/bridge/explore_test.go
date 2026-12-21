package bridge

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/Omasiv/app/core/atproto"
	"github.com/Omasiv/app/core/explore"
	"github.com/Omasiv/app/core/wire"
)

// stubTransport answers every request with body and counts them. No real network is used.
type stubTransport struct {
	body string
	hits *int
}

func (s stubTransport) RoundTrip(*http.Request) (*http.Response, error) {
	*s.hits++
	return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewBufferString(s.body)), Header: http.Header{}}, nil
}

type fakeExploreResolver struct{ pds string }

func (f fakeExploreResolver) ResolveDID(_ context.Context, did string) (atproto.Identity, error) {
	return atproto.Identity{DID: did, PDS: f.pds}, nil
}

const exploreOPML = `<opml version="1.0"><body>
<outline text="Tech"><outline text="Blog" type="rss" xmlUrl="https://blog.example/feed" htmlUrl="https://blog.example"/></outline>
</body></opml>`

// noNetwork makes any list fetch fail the test; the built-in lists must never reach it.
func noNetwork(t *testing.T) *int {
	t.Helper()
	hits := new(int)
	prev := exploreHTTP
	exploreHTTP = func() *http.Client { return &http.Client{Transport: stubTransport{body: "", hits: hits}} }
	t.Cleanup(func() { exploreHTTP = prev })
	return hits
}

func TestExploreSourcesAndBuiltInListNeedNoNetwork(t *testing.T) {
	hits := noNetwork(t)
	var srcs []wire.ExploreSource
	mustValue(t, ExploreSources(), &srcs)
	if len(srcs) != 43 {
		t.Fatalf("sources = %d, want 43", len(srcs))
	}
	var hn wire.ExploreList
	mustValue(t, ExploreList(t.TempDir(), "hacker-news", false), &hn)
	if !hn.Source.BuiltIn || len(hn.Feeds) != 6 || hn.Stale || hn.FetchedAt == "" {
		t.Fatalf("hacker news = %+v", hn)
	}
	if *hits != 0 {
		t.Fatalf("built-in lists fetched the network %d times", *hits)
	}
}

func TestExploreListUnknownIsNotFound(t *testing.T) {
	if r := ExploreList(t.TempDir(), "no-such-list", false); r.Code != "notFound" {
		t.Fatalf("code = %q", r.Code)
	}
}

func TestExploreListCachesATopicList(t *testing.T) {
	hits := 0
	prev := exploreHTTP
	exploreHTTP = func() *http.Client { return &http.Client{Transport: stubTransport{body: exploreOPML, hits: &hits}} }
	t.Cleanup(func() { exploreHTTP = prev })

	dataDir := t.TempDir()
	var l wire.ExploreList
	mustValue(t, ExploreList(dataDir, "topic-apple", false), &l)
	if len(l.Feeds) != 1 || l.Feeds[0].URL != "https://blog.example/feed" || l.Feeds[0].Folder != "Tech" {
		t.Fatalf("list = %+v", l)
	}
	mustValue(t, ExploreList(dataDir, "topic-apple", false), &l)
	if hits != 1 {
		t.Fatalf("second read fetched again: %d fetches", hits)
	}
	if _, err := os.Stat(filepath.Join(dataDir, "reader", "explore", "topic-apple.opml")); err != nil {
		t.Fatalf("list not cached: %v", err)
	}
}

func TestExploreDirectoryPages(t *testing.T) {
	pds := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, `{"records":[{"uri":"at://did:a/site.standard.publication/1","value":{"name":"Listed","url":"https://1.example","preferences":{"showInDiscover":true}}}]}`)
	}))
	t.Cleanup(pds.Close)
	relay := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, `{"repos":[{"did":"did:a"}]}`)
	}))
	t.Cleanup(relay.Close)

	prevRelay, prevRes := exploreRelay, exploreResolver
	exploreRelay = relay.URL
	exploreResolver = func() explore.Resolver { return fakeExploreResolver{pds: pds.URL} }
	t.Cleanup(func() { exploreRelay, exploreResolver = prevRelay, prevRes })

	var page wire.ExplorePage
	mustValue(t, ExploreDirectory(""), &page)
	if len(page.Publications) != 1 || page.Publications[0].Name != "Listed" {
		t.Fatalf("page = %+v", page)
	}
}

func TestExploreFollowAddsThroughTheReaderRepository(t *testing.T) {
	dataDir := t.TempDir()
	mustValue(t, ReaderRepoCreate(dataDir), &wire.ReaderRepo{})

	feeds, _ := json.Marshal([]wire.ExploreFeed{
		{URL: "https://a.example/feed", Title: "A"},
		{URL: "https://b.example/rss", Title: "B"},
	})
	var f wire.ExploreFollowed
	mustValue(t, ExploreFollow(dataDir, string(feeds), "Photo"), &f)
	if f.Added != 2 {
		t.Fatalf("added = %d", f.Added)
	}
	mustValue(t, ExploreFollow(dataDir, string(feeds), "Photo"), &f)
	if f.Added != 0 {
		t.Fatalf("second follow added %d", f.Added)
	}

	var srcs []wire.ReaderSource
	mustValue(t, ReaderSources(dataDir), &srcs)
	if len(srcs) != 2 || srcs[0].Folder != "Photo" {
		t.Fatalf("subscriptions = %+v", srcs)
	}

	bad, _ := json.Marshal([]wire.ExploreFeed{{URL: "not a url", Title: "Bad"}})
	if r := ExploreFollow(dataDir, string(bad), ""); r.Code == "" {
		t.Fatal("a bad address was accepted")
	}
	mustValue(t, ReaderSources(dataDir), &srcs)
	if len(srcs) != 2 {
		t.Fatalf("a refused follow changed subscriptions: %d", len(srcs))
	}
}

func TestExploreFollowTakesADirectoryPublication(t *testing.T) {
	dataDir := t.TempDir()
	mustValue(t, ReaderRepoCreate(dataDir), &wire.ReaderRepo{})

	const pub = "at://did:plc:abc/site.standard.publication/self"
	items, _ := json.Marshal([]wire.ExploreFeed{
		{URL: pub, Title: "Listed", Kind: "standard-site"},
		{URL: "https://a.example/feed", Title: "A"},
	})
	var f wire.ExploreFollowed
	mustValue(t, ExploreFollow(dataDir, string(items), "Standard.site"), &f)
	if f.Added != 2 {
		t.Fatalf("added = %d", f.Added)
	}
	var srcs []wire.ReaderSource
	mustValue(t, ReaderSources(dataDir), &srcs)
	kinds := map[string]string{}
	for _, s := range srcs {
		kinds[s.URL] = s.Kind
	}
	if kinds[pub] != "standard-site" || kinds["https://a.example/feed"] != "feed" {
		t.Fatalf("kinds = %v", kinds)
	}

	for _, kind := range []string{"bluesky", "bluesky-following", "nonsense"} {
		bad, _ := json.Marshal([]wire.ExploreFeed{{URL: "at://did:plc:xyz", Title: "X", Kind: kind}})
		if r := ExploreFollow(dataDir, string(bad), ""); r.Code != "invalid" {
			t.Fatalf("kind %q: code = %q", kind, r.Code)
		}
	}
	mustValue(t, ReaderSources(dataDir), &srcs)
	if len(srcs) != 2 {
		t.Fatalf("a refused follow changed subscriptions: %d", len(srcs))
	}
}
