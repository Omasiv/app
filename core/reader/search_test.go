package reader

import (
	"testing"
	"time"
)

func TestPostsWithWords(t *testing.T) {
	st := NewStore(t.TempDir())
	a, b := NewSource(KindFeed, "https://a.example/f", "Jane's Blog"), NewSource(KindFeed, "https://b.example/f", "News")
	at := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	put := func(s Source, items ...Item) {
		for i := range items {
			items[i].SourceID, items[i].Published = s.ID, at.Add(time.Duration(i)*time.Hour)
		}
		if _, err := st.Merge(s.ID, items); err != nil {
			t.Fatal(err)
		}
	}
	put(a, Item{ID: "1", Title: "Bread", Content: "Flour and WATER"}, Item{ID: "2", Title: "Soup", Summary: "Hot water"})
	put(b, Item{ID: "3", Title: "Rain", Author: "Bob Water"}, Item{ID: "4", Title: "Sun", Content: "dry"})
	if err := st.MarkItems([]Item{{ID: "1", SourceID: a.ID}}, true); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		q    PostQuery
		want string
	}{
		{"text, summary and author", PostQuery{Words: " water "}, "231"},
		{"every word, in any place", PostQuery{Words: "flour jane"}, "1"},
		{"a source's title", PostQuery{Words: "NEWS"}, "43"},
		{"one source", PostQuery{Words: "water", SourceID: b.ID}, "3"},
		{"unread only", PostQuery{Words: "water", Unread: true, SourceID: a.ID}, "2"},
		{"nothing", PostQuery{Words: "water dry"}, ""},
	} {
		got, total, err := Posts(st, []Source{a, b}, tc.q)
		if err != nil {
			t.Fatal(err)
		}
		ids := ""
		for _, v := range got {
			ids += v.Item.ID
			if v.Item.Content != "" {
				t.Errorf("%s: the content came back", tc.name)
			}
		}
		// Posts of one hour can come in either order.
		if len(ids) != len(tc.want) || total != len(tc.want) || !sameLetters(ids, tc.want) {
			t.Errorf("%s: %q, want %q", tc.name, ids, tc.want)
		}
	}
}

func sameLetters(a, b string) bool {
	for _, r := range a {
		found := false
		for _, o := range b {
			found = found || r == o
		}
		if !found {
			return false
		}
	}
	return true
}
