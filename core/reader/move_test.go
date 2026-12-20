package reader

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestAFeedMovesWithItsPostsAndMarks(t *testing.T) {
	ctx, at := context.Background(), time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	broken := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/old" {
			http.Redirect(w, r, "/new", http.StatusMovedPermanently)
			return
		}
		if broken {
			http.Error(w, "no", http.StatusNotFound)
			return
		}
		_, _ = fmt.Fprint(w, `<rss version="2.0"><channel><title>A</title>`)
		for d, name := range []string{"early", "read", "unread", "fresh"} {
			_, _ = fmt.Fprintf(w, `<item><title>%s</title><guid>%s</guid><link>https://a.example/%s</link><pubDate>%s</pubDate></item>`,
				name, name, name, at.AddDate(0, 0, d).Format(time.RFC1123Z))
		}
		_, _ = fmt.Fprint(w, `</channel></rss>`)
	}))
	defer srv.Close()
	f := &Fetcher{Client: srv.Client()}
	s := NewSource(KindFeed, srv.URL+"/old", "Mine")
	s.Folder = "Code"
	st := NewStore(t.TempDir())
	item := func(name string, day int) Item {
		return Item{ID: name, SourceID: s.ID, Title: name, URL: "https://a.example/" + name, Published: at.AddDate(0, 0, day)}
	}
	// "gone" is not in the feed any more, and "early" was never on the device.
	if _, err := st.Merge(s.ID, []Item{item("gone", 0), item("read", 1), item("unread", 2)}); err != nil {
		t.Fatal(err)
	}
	if err := st.MarkItems([]Item{item("gone", 0), item("read", 1)}, true); err != nil {
		t.Fatal(err)
	}
	if _, err := PrepareMove(ctx, st, f, s, []Source{s}); !errors.Is(err, ErrNoSource) {
		t.Fatalf("a feed that has not moved: %v", err)
	}
	state := SourceState{MovedTo: srv.URL + "/new", FirstFetchCutoff: at.Add(time.Hour), LastFetch: at}
	if err := st.SetState(s.ID, state); err != nil {
		t.Fatal(err)
	}

	broken = true
	if _, err := PrepareMove(ctx, st, f, s, []Source{s}); err == nil {
		t.Fatal("an address that can't be read was taken")
	}
	if items, _ := st.Items(SourceID(KindFeed, srv.URL+"/new")); len(items) != 0 {
		t.Fatalf("a failed move left posts: %+v", items)
	}

	broken = false
	move, err := PrepareMove(ctx, st, f, s, []Source{s})
	if err != nil {
		t.Fatal(err)
	}
	views, err := ItemsOf(st, move.To.ID)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, v := range views {
		if v.Item.SourceID != move.To.ID {
			t.Errorf("%s is still of the old feed", v.Item.Title)
		}
		got[v.Item.Title] = v.Read
	}
	want := map[string]bool{"gone": true, "read": true, "unread": false, "fresh": false}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("posts and their marks = %v, want %v", got, want)
	}
	// The next refresh finds the same posts.
	if out := Refresh(ctx, st, f, []Source{move.To}, 1, at.AddDate(0, 0, 5)); out[0].Err != nil || out[0].Added != 0 {
		t.Fatalf("after the move a refresh added %d, %v", out[0].Added, out[0].Err)
	}

	other := NewSource(KindFeed, "https://b.example/f", "B")
	after := ApplyMoves([]Source{s, other}, []Move{move})
	if len(after) != 2 || after[0].ID != move.To.ID || after[0].URL != srv.URL+"/new" || after[0].Title != "Mine" || after[0].Folder != "Code" {
		t.Fatalf("subscriptions = %+v", after)
	}
	if after := ApplyMoves([]Source{s, move.To}, []Move{move}); len(after) != 1 || after[0].ID != move.To.ID {
		t.Fatalf("followed at both addresses: %+v", after)
	}
}

func TestAFeedThatMovedByASlashKeepsItsID(t *testing.T) {
	st, s := NewStore(t.TempDir()), NewSource(KindFeed, "https://a.example/feed", "A")
	if err := st.SetState(s.ID, SourceState{MovedTo: "https://a.example/feed/"}); err != nil {
		t.Fatal(err)
	}
	move, err := PrepareMove(context.Background(), st, &Fetcher{}, s, []Source{s})
	if err != nil || move.To.ID != s.ID || move.To.URL != "https://a.example/feed/" {
		t.Fatalf("%+v, %v", move, err)
	}
	if state, _ := st.State(s.ID); state.MovedTo != "" {
		t.Fatalf("still moved: %+v", state)
	}
	if after := ApplyMoves([]Source{s}, []Move{move}); len(after) != 1 || after[0].URL != "https://a.example/feed/" {
		t.Fatalf("subscriptions = %+v", after)
	}
}
