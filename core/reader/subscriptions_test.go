package reader

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func feedServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/rss+xml")
		_, _ = fmt.Fprint(w, rssFixture)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestAddFeedRecordsOnceAndRefusesDuplicatesAndOtherSchemes(t *testing.T) {
	dir := t.TempDir()
	s, err := AddFeed(dir, " https://example.org/feed.xml ", "Example", "Friends")
	if err != nil {
		t.Fatal(err)
	}
	if s.Kind != KindFeed || s.URL != "https://example.org/feed.xml" || s.Folder != "Friends" {
		t.Fatalf("source = %+v", s)
	}
	if _, err := AddFeed(dir, "https://example.org/feed.xml/", "", ""); !errors.Is(err, ErrDuplicate) {
		t.Fatalf("duplicate: err = %v, want ErrDuplicate", err)
	}
	for _, bad := range []string{"file:///etc/passwd", "ftp://x.example/feed", "not a url", "https://"} {
		if _, err := AddFeed(dir, bad, "", ""); !errors.Is(err, ErrAddress) {
			t.Fatalf("%q: err = %v, want ErrAddress", bad, err)
		}
	}
	got, err := LoadSubscriptions(dir)
	if err != nil || len(got) != 1 {
		t.Fatalf("subscriptions = %+v, %v", got, err)
	}
}

func TestMissingSubscriptionsFileIsNoSubscriptions(t *testing.T) {
	got, err := LoadSubscriptions(t.TempDir())
	if err != nil || got == nil || len(got) != 0 {
		t.Fatalf("got %v, %v", got, err)
	}
}

// A subscription of a kind this build does not fetch is kept when the file is written again.
func TestUnsupportedSubscriptionsSurviveAWrite(t *testing.T) {
	dir := t.TempDir()
	opml := `<?xml version="1.0"?><opml version="2.0"><head><title>x</title></head><body>
	<outline type="bluesky" text="Jo" xmlUrl="at://jo.example"/>
	<outline type="rss" text="Blog" xmlUrl="https://blog.example/feed.xml"/>
	</body></opml>`
	if err := os.WriteFile(filepath.Join(dir, SubscriptionsFile), []byte(opml), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := AddFeed(dir, "https://new.example/feed.xml", "New", ""); err != nil {
		t.Fatal(err)
	}
	got, err := LoadSubscriptions(dir)
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[Kind]int{}
	for _, s := range got {
		kinds[s.Kind]++
	}
	if kinds[KindBluesky] != 1 || kinds[KindFeed] != 2 {
		t.Fatalf("after a write, kinds = %v; the atproto subscription must survive", kinds)
	}
}

func TestRefreshItemsAndReadMarks(t *testing.T) {
	dir, dataDir := t.TempDir(), t.TempDir()
	srv := feedServer(t)
	s, err := AddFeed(dir, srv.URL+"/feed.xml", "Local", "")
	if err != nil {
		t.Fatal(err)
	}
	st := NewStore(dataDir)
	f := &Fetcher{Client: srv.Client()}
	outcomes, err := RefreshSources(context.Background(), st, f, []Source{s}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if len(outcomes) != 1 || outcomes[0].Err != nil || outcomes[0].Added == 0 {
		t.Fatalf("outcomes = %+v", outcomes)
	}
	views, err := ItemsOf(st, s.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(views) == 0 {
		t.Fatal("no items after a refresh")
	}
	for _, v := range views {
		if v.Read {
			t.Fatalf("a fresh item is read: %+v", v.Item)
		}
	}
	first := views[0].Item.ID
	if err := SetRead(st, s.ID, []string{first, "no-such-item"}, true); err != nil {
		t.Fatal(err)
	}
	views, _ = ItemsOf(st, s.ID)
	if !views[0].Read {
		t.Fatal("the marked item is still unread")
	}
	read := 0
	for _, v := range views {
		if v.Read {
			read++
		}
	}
	if read != 1 {
		t.Fatalf("%d items read, want exactly one", read)
	}
}

func TestUnsupportedSourceRecordsItsError(t *testing.T) {
	st := NewStore(t.TempDir())
	later := NewSource(Kind("later"), "x://jo.example", "Jo")
	outcomes, err := RefreshSources(context.Background(), st, &Fetcher{}, []Source{later}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if len(outcomes) != 1 || !errors.Is(outcomes[0].Err, ErrUnsupportedKind) {
		t.Fatalf("outcome = %+v, want ErrUnsupportedKind", outcomes)
	}
}

func TestRemoveSubscriptionForgetsItsItems(t *testing.T) {
	dir, dataDir := t.TempDir(), t.TempDir()
	srv := feedServer(t)
	s, err := AddFeed(dir, srv.URL+"/feed.xml", "Local", "")
	if err != nil {
		t.Fatal(err)
	}
	st := NewStore(dataDir)
	if _, err := RefreshSources(context.Background(), st, &Fetcher{Client: srv.Client()}, []Source{s}, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := RemoveSubscription(dir, st, s.ID); err != nil {
		t.Fatal(err)
	}
	got, _ := LoadSubscriptions(dir)
	if len(got) != 0 {
		t.Fatalf("subscriptions after remove = %+v", got)
	}
	views, err := ItemsOf(st, s.ID)
	if err != nil || len(views) != 0 {
		t.Fatalf("items after remove = %d, %v", len(views), err)
	}
}

func TestAddSourceKeepsAtprotoSourcesAndRefusesEmptyActors(t *testing.T) {
	dir := t.TempDir()
	for _, c := range []struct {
		kind Kind
		addr string
	}{
		{KindBluesky, "@jo.example"},
		{KindStandard, "at://did:plc:jo/site.standard.publication/pub1"},
	} {
		if _, err := AddSource(dir, c.kind, c.addr, "", ""); err != nil {
			t.Fatalf("%s %q: %v", c.kind, c.addr, err)
		}
	}
	if _, err := AddSource(dir, KindBluesky, "@", "", ""); !errors.Is(err, ErrAddress) {
		t.Fatalf("empty handle: err = %v, want ErrAddress", err)
	}
	if _, err := AddSource(dir, KindFeed, "@jo.example", "", ""); !errors.Is(err, ErrAddress) {
		t.Fatalf("a handle is not a feed address: err = %v", err)
	}
	got, err := LoadSubscriptions(dir)
	if err != nil || len(got) != 2 {
		t.Fatalf("subscriptions = %+v, %v", got, err)
	}
}
