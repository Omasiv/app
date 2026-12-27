package myposts

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

var (
	sky  = Account{Bluesky, "did:plc:me"}
	work = Account{Bluesky, "did:plc:work"}
	fedi = Account{Fediverse, "@me@social.example"}
)

// day is noon on a day of December.
func day(d int) time.Time { return time.Date(2026, 12, d, 12, 0, 0, 0, time.UTC) }

func post(a Account, id string, d, replies int) Post {
	p := Post{Key: "at://" + a.ID + "/app.bsky.feed.post/" + id, URL: "https://bsky.app/profile/me.example/post/" + id, At: day(d), Replies: replies, Likes: 1}
	if a.Network == Fediverse {
		p.Key, p.URL = PostKey(Fediverse, "https://social.example/", id), "https://social.example/@me/"+id
	}
	return p
}

func none(Account, Post, time.Time) int { return 0 }

// shown is each row's title, or the key of its first post.
func shown(l List) []string {
	out := []string{}
	for _, r := range l.Rows {
		if r.Title != "" {
			out = append(out, r.Title)
		} else {
			out = append(out, r.Posts[0][len(r.Posts[0])-1:])
		}
	}
	return out
}

func TestAnEntrysPostsAreOneRow(t *testing.T) {
	pages := []Page{
		{Account: sky, Posts: []Post{post(sky, "a", 20, 3), post(sky, "b", 18, 5)}},
		{Account: fedi, Posts: []Post{post(fedi, "1", 21, 1), post(fedi, "2", 19, 0)}},
	}
	links := []Link{
		// Another site has the same link, and comes later.
		{Site: "s2", Path: "a.md", Title: "Copy", Keys: LinkKeys(Fediverse, "https://social.example", "1", "")},
		{Site: "s1", Path: "z.md", Title: "Train", Keys: LinkKeys(Fediverse, "https://Social.example", "1", "")},
		{Site: "s1", Path: "z.md", Title: "Train", Keys: LinkKeys(Bluesky, "", post(sky, "a", 0, 0).Key, "")},
	}
	got := Make(pages, links, Filter{}, none)
	if want := []string{"Train", "2", "b"}; !slices.Equal(shown(got), want) {
		t.Fatalf("rows = %v, want %v", shown(got), want)
	}
	r := got.Rows[0]
	if r.Site != "s1" || r.Replies != 4 || r.Likes != 2 || !r.At.Equal(day(21)) || len(r.Posts) != 2 || r.Posts[0] != post(fedi, "1", 0, 0).Key {
		t.Errorf("row = %+v", r)
	}
	// Without its link the copies are apart.
	if got := Make(pages, nil, Filter{}, none); len(got.Rows) != 4 || got.Rows[0].Site != "" {
		t.Errorf("rows without links = %+v", got.Rows)
	}
}

func TestALinkWithOnlyAnAddressIsFollowed(t *testing.T) {
	pages := []Page{{Account: sky, Posts: []Post{post(sky, "a", 20, 0)}}}
	for _, address := range []string{"https://bsky.app/profile/me.example/post/a", "https://bsky.app/profile/did:plc:me/post/a/"} {
		got := Make(pages, []Link{{Site: "s", Path: "p", Title: "Entry", Keys: LinkKeys(Bluesky, "", "", address)}}, Filter{}, none)
		if !slices.Equal(shown(got), []string{"Entry"}) {
			t.Errorf("%s = %v", address, shown(got))
		}
	}
	if keys := LinkKeys(Bluesky, "", "", ""); len(keys) != 0 {
		t.Errorf("an entry with no link = %v", keys)
	}
}

func TestTheListEndsWhereABusyAccountDoes(t *testing.T) {
	busy := Page{Account: sky, Posts: []Post{post(sky, "a", 20, 0), post(sky, "b", 15, 0)}, Oldest: day(15), More: true}
	quiet := Page{Account: fedi, Posts: []Post{post(fedi, "1", 16, 0), post(fedi, "2", 3, 0)}, Oldest: day(3)}
	got := Make([]Page{busy, quiet}, nil, Filter{}, none)
	if !slices.Equal(shown(got), []string{"a", "1", "b"}) || !got.Until.Equal(day(15)) {
		t.Fatalf("rows = %v until %v", shown(got), got.Until)
	}
	// The next page is the account's last, so nothing is missing any more, and nothing moved.
	older := Page{Account: sky, Posts: []Post{post(sky, "c", 9, 0)}, Oldest: day(9)}
	got = Make([]Page{busy, quiet, older}, nil, Filter{}, none)
	if !slices.Equal(shown(got), []string{"a", "1", "b", "c", "2"}) || !got.Until.IsZero() {
		t.Errorf("rows = %v until %v", shown(got), got.Until)
	}
}

func TestFilters(t *testing.T) {
	pages := []Page{
		{Account: sky, Posts: []Post{post(sky, "a", 20, 0), post(sky, "b", 19, 0)}},
		{Account: work, Posts: []Post{post(work, "c", 18, 0)}, Oldest: day(18), More: true},
		{Account: fedi, Posts: []Post{post(fedi, "1", 17, 0), post(fedi, "2", 16, 0)}},
	}
	links := []Link{
		{Site: "s1", Path: "a", Title: "One", Keys: []string{post(sky, "a", 0, 0).Key}},
		{Site: "s2", Path: "b", Title: "Two", Keys: []string{post(fedi, "1", 0, 0).Key}},
	}
	for name, c := range map[string]struct {
		f    Filter
		want []string
	}{
		"all":               {Filter{}, []string{"One", "b", "c"}},
		"one account":       {Filter{Accounts: []Account{fedi}}, []string{"Two", "2"}},
		"two accounts":      {Filter{Accounts: []Account{sky, fedi}}, []string{"One", "b", "Two", "2"}},
		"Omasiv":            {Filter{Accounts: []Account{sky, fedi}, From: Omasiv}, []string{"One", "Two"}},
		"elsewhere":         {Filter{Accounts: []Account{sky, fedi}, From: Elsewhere}, []string{"b", "2"}},
		"a site":            {Filter{Accounts: []Account{sky, fedi}, Site: "s2"}, []string{"Two"}},
		"a site, elsewhere": {Filter{From: Elsewhere, Site: "s2"}, []string{}},
	} {
		if got := shown(Make(pages, links, c.f, none)); !slices.Equal(got, c.want) {
			t.Errorf("%s = %v, want %v", name, got, c.want)
		}
	}
}

func TestNewReplies(t *testing.T) {
	s := Store{Path: filepath.Join(t.TempDir(), "sub", "myposts.json")}
	list := func(read time.Time, posts ...Post) List {
		t.Helper()
		got, err := s.List([]Page{{Account: sky, Posts: posts, Read: read}}, nil, Filter{}, read)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	news := func(l List) (out []int) {
		for _, r := range l.Rows {
			out = append(out, r.New)
		}
		return out
	}
	if got := list(day(10), post(sky, "a", 5, 7)); got.New != 0 {
		t.Fatalf("the first visit = %+v, want nothing new", got)
	}
	// Two more replies, a post made since, and an old one that is seen for the first time.
	got := list(day(12), post(sky, "b", 11, 3), post(sky, "a", 5, 9), post(sky, "o", 1, 4))
	if !slices.Equal(news(got), []int{3, 2, 0}) || got.New != 2 {
		t.Fatalf("new = %v, %d posts", news(got), got.New)
	}
	see := func(when time.Time, p Post) {
		t.Helper()
		if err := s.See([]Seen{{Account: sky, Key: p.Key, At: p.At, Replies: p.Replies}}, when); err != nil {
			t.Fatal(err)
		}
	}
	see(day(13), post(sky, "a", 5, 10))
	// The page is from before the user saw the tenth reply, so it does not take it back.
	if got := list(day(12), post(sky, "a", 5, 9)); got.New != 0 {
		t.Errorf("after seeing = %v", news(got))
	}
	if got := list(day(14), post(sky, "a", 5, 10)); got.New != 0 {
		t.Errorf("the reply that was seen is new again: %v", news(got))
	}
	// Two were deleted, and one more came.
	list(day(15), post(sky, "a", 5, 8))
	if got := list(day(16), post(sky, "a", 5, 9)); !slices.Equal(news(got), []int{1}) {
		t.Errorf("after a deleted reply = %v, want 1", news(got))
	}
	if err := s.Forget(sky); err != nil {
		t.Fatal(err)
	}
	if got := list(day(17), post(sky, "a", 5, 30)); got.New != 0 {
		t.Errorf("an account that came back = %v, want a fresh start", news(got))
	}
}

func TestMarksAreKeptOfTheNewestPosts(t *testing.T) {
	s := Store{Path: filepath.Join(t.TempDir(), "myposts.json")}
	start := day(1)
	if _, err := s.List([]Page{{Account: sky, Read: start, Posts: []Post{post(sky, "x", 1, 0)}}}, nil, Filter{}, start); err != nil {
		t.Fatal(err)
	}
	var seen []Seen
	at := func(i int) time.Time { return start.Add(time.Duration(i) * time.Minute) }
	for i := 1; i <= maxPosts+5; i++ {
		seen = append(seen, Seen{Account: sky, Key: fmt.Sprint(i), At: at(i), Replies: 1})
	}
	if err := s.See(seen, day(20)); err != nil {
		t.Fatal(err)
	}
	m, err := s.read()
	if err != nil || len(m.Posts) != maxPosts {
		t.Fatalf("%d marks, %v", len(m.Posts), err)
	}
	// The mark of the first is gone, and its reply is still not new.
	got, err := s.List([]Page{{Account: sky, Read: day(21), Posts: []Post{{Key: "1", At: at(1), Replies: 1}}}}, nil, Filter{}, day(21))
	if err != nil || got.New != 0 || len(got.Rows) != 1 {
		t.Errorf("list = %+v, %v", got, err)
	}
}

func TestTheListIsThereWhenMarksCanNotBeKept(t *testing.T) {
	dir := t.TempDir()
	pages := []Page{{Account: sky, Posts: []Post{post(sky, "a", 5, 2)}}}
	broken := filepath.Join(dir, "broken.json")
	if err := os.WriteFile(broken, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := (Store{Path: broken}).List(pages, nil, Filter{}, day(9)); err != nil || len(got.Rows) != 1 {
		t.Errorf("with a broken file = %+v, %v", got, err)
	}
	if got, err := (Store{Path: filepath.Join(broken, "in-a-file.json")}).List(pages, nil, Filter{}, day(9)); err == nil || len(got.Rows) != 1 {
		t.Errorf("with no place to write = %+v, %v; want the rows and the error", got, err)
	}
}
