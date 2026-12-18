package feedcheck

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const rssBody = `<?xml version="1.0"?><rss version="2.0"><channel><title>My Site</title><link>https://e.example/</link>
<item><title>A</title><link>https://e.example/a</link><guid>a</guid></item>
<item><title>B</title><link>https://e.example/b</link><guid>b</guid></item>
</channel></rss>`

const atomBody = `<?xml version="1.0"?><feed xmlns="http://www.w3.org/2005/Atom"><title>Atom Site</title>
<link href="https://e.example/"/><entry><title>A</title><link href="https://e.example/a"/><id>a</id></entry></feed>`

const jsonBody = `{"version":"https://jsonfeed.org/version/1.1","title":"JSON Site","items":[{"id":"1","url":"https://e.example/1","content_text":"x"}]}`

// serve answers /feed.xml with status and body, and records whether the random query string was sent.
func serve(t *testing.T, status int, body string) (*httptest.Server, *bool) {
	t.Helper()
	sawNonce := new(bool)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/feed.xml" {
			http.NotFound(w, r)
			return
		}
		if r.URL.Query().Get("r") != "" {
			*sawNonce = true
		}
		w.WriteHeader(status)
		_, _ = fmt.Fprint(w, body)
	}))
	t.Cleanup(srv.Close)
	return srv, sawNonce
}

func TestFeedStates(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name   string
		status int
		body   string
		want   Expect
		state  string
	}{
		{"rss matches", 200, rssBody, Expect{Title: "My Site", Limit: 10}, OK},
		{"atom parses", 200, atomBody, Expect{}, OK},
		{"json parses", 200, jsonBody, Expect{}, OK},
		{"over the limit", 200, rssBody, Expect{Limit: 1}, Warning},
		{"title differs", 200, rssBody, Expect{Title: "Other"}, Warning},
		{"no items", 200, `<rss version="2.0"><channel><title>T</title></channel></rss>`, Expect{}, Warning},
		{"not found", 404, "", Expect{}, NotFound},
		{"server error", 503, "", Expect{}, Unreachable},
		{"html page", 200, "<html><body>hello</body></html>", Expect{}, NotAFeed},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			srv, _ := serve(t, c.status, c.body)
			got := Check(ctx, srv.Client(), srv.URL, "/feed.xml", c.want)
			if got.State != c.state {
				t.Fatalf("state = %s (%s), want %s", got.State, got.Message, c.state)
			}
		})
	}
}

func TestCheckSendsARandomQueryAndCountsItems(t *testing.T) {
	srv, sawNonce := serve(t, 200, rssBody)
	got := Check(context.Background(), srv.Client(), srv.URL, "/feed.xml", Expect{})
	if !*sawNonce {
		t.Fatal("the request carried no random query string")
	}
	if got.Items != 2 || got.Title != "My Site" {
		t.Fatalf("result = %+v", got)
	}
}

func TestCheckWithNoAddressIsNeutral(t *testing.T) {
	if got := Check(context.Background(), nil, "", "/feed.xml", Expect{}); got.State != Neutral {
		t.Fatalf("state = %s", got.State)
	}
	if got := Check(context.Background(), nil, "ftp://x.example", "/feed.xml", Expect{}); got.State != Neutral {
		t.Fatalf("non-http state = %s", got.State)
	}
}

func TestUnreachableServerIsReported(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	base := srv.URL
	srv.Close()
	got := Check(context.Background(), nil, base, "/feed.xml", Expect{})
	if got.State != Unreachable || !strings.Contains(got.Message, "could not be reached") {
		t.Fatalf("result = %+v", got)
	}
}
