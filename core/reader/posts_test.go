package reader

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
)

func postIDs(views []ItemView) string {
	var ids []string
	for _, v := range views {
		ids = append(ids, v.Item.ID)
	}
	return strings.Join(ids, " ")
}

func TestPostsAreOneListFromEverySource(t *testing.T) {
	st := NewStore(t.TempDir())
	sources := []Source{{ID: "go", Folder: "Code"}, {ID: "swift", Folder: "Code"}, {ID: "food"}, {ID: "new"}}
	long := item("go", "g1", day)
	long.Content, long.Summary = "# All of it", "The start"
	links := item("food", "f1", day.Add(2*time.Hour))
	links.Summary = "Article URL: https://a.example Comments URL: https://b.example"
	for id, items := range map[string][]Item{
		"go":    {long, item("go", "g2", day.Add(3*time.Hour))},
		"swift": {item("swift", "s1", day.Add(time.Hour)), item("swift", "s2", day)},
		"food":  {links},
		"gone":  {item("gone", "x1", day.Add(9*time.Hour))},
	} {
		if _, err := st.Merge(id, items); err != nil {
			t.Fatal(err)
		}
	}
	if err := SetRead(st, "food", []string{"f1"}, true); err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct {
		query PostQuery
		want  string
		total int
	}{
		"everything, and nothing of a source that is not followed": {PostQuery{}, "g2 f1 s1 g1 s2", 5},
		"unread":                        {PostQuery{Unread: true}, "g2 s1 g1 s2", 4},
		"a folder":                      {PostQuery{Folder: "Code"}, "g2 s1 g1 s2", 4},
		"a source goes before a folder": {PostQuery{SourceID: "food", Folder: "Code"}, "f1", 1},
		"a limit":                       {PostQuery{Limit: 2}, "g2 f1", 5},
		"a source without posts":        {PostQuery{SourceID: "new"}, "", 0},
		"a folder that is gone":         {PostQuery{Folder: "Old"}, "", 0},
	} {
		got, total, err := Posts(st, sources, c.query)
		if err != nil || postIDs(got) != c.want || total != c.total {
			t.Errorf("%s: %q of %d, %v; want %q of %d", name, postIDs(got), total, err, c.want, c.total)
		}
		for _, v := range got {
			if v.Item.Content != "" || (v.Item.ID == "g1") != (v.Item.Summary == long.Summary) || strings.Contains(v.Item.Summary, "URL:") {
				t.Errorf("%s: %s is not what a row shows", name, v.Item.ID)
			}
		}
	}

	counts, err := UnreadCounts(st, sources)
	if err != nil || counts["go"] != 2 || counts["swift"] != 2 || counts["food"] != 0 || counts["new"] != 0 {
		t.Fatalf("UnreadCounts = %v, %v", counts, err)
	}

	one, err := Post(st, "go", "g1")
	if err != nil || one.Item.Content != "# All of it" || one.Item.Summary != long.Summary {
		t.Fatalf("Post = %+v, %v", one, err)
	}
	if _, err := Post(st, "go", "s1"); !errors.Is(err, ErrNoItem) {
		t.Fatalf("a post of another source: %v", err)
	}
}

// The bridge opens a Store for each call.
func TestMarksOfStoresAtTheSameTimeAreAllKept(t *testing.T) {
	dir := t.TempDir()
	const n = 40
	for i := range n {
		id := fmt.Sprint(i)
		if _, err := NewStore(dir).Merge(id, []Item{item(id, "a", day)}); err != nil {
			t.Fatal(err)
		}
	}
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			if err := SetRead(NewStore(dir), fmt.Sprint(i), []string{"a"}, true); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	for i := range n {
		if unread, err := NewStore(dir).Unread(fmt.Sprint(i)); err != nil || unread != 0 {
			t.Fatalf("source %d: %d unread, %v", i, unread, err)
		}
	}
}

func TestSourcesAreMarkedReadTogether(t *testing.T) {
	st := NewStore(t.TempDir())
	for _, id := range []string{"a", "b", "c"} {
		if _, err := st.Merge(id, []Item{item(id, "1", day), item(id, "2", day.Add(99*time.Hour))}); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.MarkSourcesRead([]string{"a", "b"}, day); err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]int{"a": 0, "b": 0, "c": 2} {
		if got, _ := st.Unread(id); got != want {
			t.Errorf("%s: %d unread, want %d", id, got, want)
		}
	}
}

func BenchmarkPosts(b *testing.B) {
	st := NewStore(b.TempDir())
	var sources []Source
	text := strings.Repeat("A paragraph of a post, with some words in it. ", 120)
	for s := range 100 {
		id := fmt.Sprint(s)
		sources = append(sources, Source{ID: id})
		var items []Item
		for i := range 100 {
			it := item(id, fmt.Sprintf("%d-%d", s, i), day.Add(time.Duration(i*100+s)*time.Minute))
			it.Content, it.Summary = text, text[:400]
			items = append(items, it)
		}
		if _, err := st.Merge(id, items); err != nil {
			b.Fatal(err)
		}
	}
	for b.Loop() {
		if _, total, err := Posts(st, sources, PostQuery{Unread: true}); err != nil || total != 10000 {
			b.Fatal(total, err)
		}
	}
}
