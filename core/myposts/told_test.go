package myposts

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRepliesAreToldOfOnce(t *testing.T) {
	s := Store{Path: filepath.Join(t.TempDir(), "myposts.json")}
	links := []Link{{Site: "s", Path: "a", Title: "Train", Keys: []string{post(sky, "a", 0, 0).Key, post(fedi, "1", 0, 0).Key}}}
	// The accounts have more posts: a row is there also when it is older than the end of the busy one's page.
	look := func(d, onSky, onFedi int) []Untold {
		t.Helper()
		got, err := s.Untold([]Page{
			{Account: sky, Read: day(d), Oldest: day(5), More: true, Posts: []Post{post(sky, "a", 5, onSky)}},
			{Account: fedi, Read: day(d), Posts: []Post{post(fedi, "1", 4, onFedi)}},
			{Account: work, Read: day(d), Oldest: day(9), More: true, Posts: []Post{post(work, "w", 9, 0)}},
		}, links, day(d))
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	news := func(d int, p Post) int {
		t.Helper()
		got, err := s.List([]Page{{Account: sky, Read: day(d), Posts: []Post{p}}}, nil, Filter{}, day(d))
		if err != nil {
			t.Fatal(err)
		}
		return got.Rows[0].New
	}
	tell := func(d, replies, own int) {
		t.Helper()
		p := post(sky, "a", 5, 0)
		if err := s.Tell([]Told{{Account: sky, Key: p.Key, At: p.At, Read: day(d), Replies: replies, Own: own}}); err != nil {
			t.Fatal(err)
		}
	}

	if got := look(10, 2, 1); len(got) != 0 {
		t.Fatalf("the first look = %+v, want nothing", got)
	}
	got := look(11, 4, 2)
	if len(got) != 1 || got[0].Row.Title != "Train" || got[0].Row.New != 3 || len(got[0].Posts) != 2 {
		t.Fatalf("two and one more = %+v", got)
	}
	// Not told of on the fediverse yet, so that one stays.
	tell(11, 4, 0)
	if got := look(12, 4, 2); len(got) != 1 || len(got[0].Posts) != 1 || got[0].Posts[0] != (Fresh{Key: post(fedi, "1", 0, 0).Key, New: 1}) {
		t.Fatalf("after telling of one = %+v", got)
	}
	if got := news(12, post(sky, "a", 5, 4)); got != 2 {
		t.Errorf("told of is not seen: new = %d, want 2", got)
	}

	// The user answers from another app: that one is seen, and the two that were not stay new.
	if got := look(13, 5, 1); got[0].Posts[0].New != 1 {
		t.Fatalf("after the user's own = %+v", got)
	}
	tell(13, 5, 1)
	if got := news(13, post(sky, "a", 5, 5)); got != 2 {
		t.Errorf("new after the user's own = %d, want 2", got)
	}

	// One is deleted and another comes: the count is as before, and it is told of when the look between saw the lower one.
	look(14, 4, 1)
	if got := look(15, 5, 1); len(got) != 1 || got[0].Posts[0].New != 1 {
		t.Errorf("after a deleted reply = %+v", got)
	}

	// The user sees them all, and then hears of a look from before that.
	p := post(sky, "a", 5, 6)
	if err := s.See([]Seen{{Account: sky, Key: p.Key, At: p.At, Replies: 6}}, day(17)); err != nil {
		t.Fatal(err)
	}
	tell(16, 6, 1)
	if got := look(18, 6, 1); len(got) != 0 {
		t.Errorf("after they were seen = %+v", got)
	}
	if got := look(18, 7, 1); len(got) != 1 || got[0].Row.New != 1 {
		t.Errorf("one more after they were seen = %+v", got)
	}
}

func TestANewPostsFirstReplyIsToldOf(t *testing.T) {
	s := Store{Path: filepath.Join(t.TempDir(), "myposts.json")}
	page := func(d int, posts ...Post) []Page { return []Page{{Account: sky, Read: day(d), Posts: posts}} }
	if _, err := s.Untold(page(10, post(sky, "a", 5, 2)), nil, day(10)); err != nil {
		t.Fatal(err)
	}
	b := post(sky, "b", 11, 1)
	got, err := s.Untold(page(12, b), nil, day(12))
	if err != nil || len(got) != 1 || got[0].Row.Site != "" || got[0].Posts[0].New != 1 {
		t.Fatalf("untold = %+v, %v", got, err)
	}
	if err := s.Tell([]Told{{Account: sky, Key: b.Key, At: b.At, Read: day(12), Replies: 1}}); err != nil {
		t.Fatal(err)
	}
	if got, err := s.Untold(page(13, b), nil, day(13)); err != nil || len(got) != 0 {
		t.Errorf("told of twice: %+v, %v", got, err)
	}
	// An account that is removed takes this with it.
	if err := s.Forget(sky); err != nil {
		t.Fatal(err)
	}
	if m, err := s.read(); err != nil || len(m.Posts) != 0 {
		t.Errorf("marks = %+v, %v", m, err)
	}
}

func TestMarksFromBeforeNotifications(t *testing.T) {
	path := filepath.Join(t.TempDir(), "myposts.json")
	a := post(sky, "a", 5, 5)
	old := `{"version":1,"since":{"bluesky|did:plc:me":"2026-12-01T00:00:00Z"},"floor":"0001-01-01T00:00:00Z","posts":{"` + a.Key +
		`":{"account":"bluesky|did:plc:me","at":"2026-12-05T12:00:00Z","seen":3,"when":"2026-12-06T00:00:00Z"}}}`
	if err := os.WriteFile(path, []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := Store{Path: path}.Untold([]Page{{Account: sky, Read: day(9), Posts: []Post{a}}}, nil, day(9))
	if err != nil || len(got) != 1 || got[0].Row.New != 2 {
		t.Errorf("untold = %+v, %v", got, err)
	}
}

func TestNothingIsToldOfWhenItCanNotBeKept(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	s := Store{Path: filepath.Join(file, "in-a-file.json")}
	got, err := s.Untold([]Page{{Account: sky, Read: day(9), Posts: []Post{post(sky, "a", 5, 2)}}}, nil, time.Now())
	if err == nil || got != nil {
		t.Errorf("untold = %+v, %v; want only the error", got, err)
	}
}
