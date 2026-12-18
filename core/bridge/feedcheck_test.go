package bridge

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/wire"
)

func feedXML(items int) string {
	s := `<?xml version="1.0"?><rss version="2.0"><channel><title>My Site</title><link>https://e.example/</link>`
	for i := 0; i < items; i++ {
		s += fmt.Sprintf(`<item><title>T%d</title><link>https://e.example/%d</link><guid>%d</guid></item>`, i, i, i)
	}
	return s + `</channel></rss>`
}

// feedSite serves /index.xml with a feed of n items, which the test can change.
func feedSite(t *testing.T, n *int) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/index.xml" {
			http.NotFound(w, r)
			return
		}
		_, _ = fmt.Fprint(w, feedXML(*n))
	}))
	t.Cleanup(srv.Close)
	feedCheckHTTP = func() *http.Client { return srv.Client() }
	t.Cleanup(func() { feedCheckHTTP = func() *http.Client { return nil } })
	return srv.URL
}

func TestFeedLiveCheckReportsTheDeployedFeed(t *testing.T) {
	files := fstest.MapFS{
		"hugo.toml":              {Data: []byte("baseURL = 'https://e.example/'\ntitle = 'My Site'\nrssLimit = 1\n")},
		"omasiv.yml":             {Data: []byte(validateBridgeConfig)},
		"content/posts/hello.md": {Data: []byte("---\ntitle: Hello\nslug: hello\n---\nText.\n")},
	}
	srv := testgit.New(t)
	dir := cloneFor(t, readSite(t, srv, files))
	n := 2
	addr := feedSite(t, &n)

	var got wire.FeedLiveCheck
	mustValue(t, FeedLiveCheck(dir, "main", "omasiv", "", "", addr), &got)
	if got.State != "warning" || got.Items != 2 {
		t.Fatalf("two items over a limit of one: %+v", got)
	}

	n = 1
	mustValue(t, FeedLiveCheck(dir, "main", "omasiv", "", "", addr), &got)
	if got.State != "ok" {
		t.Fatalf("one item within the limit: %+v", got)
	}

	mustValue(t, FeedLiveCheck(dir, "main", "omasiv", "", "", ""), &got)
	if got.State != "neutral" {
		t.Fatalf("no address: %+v", got)
	}
}
