package reader

import (
	"fmt"
	"testing"
	"time"
)

func item(src, id string, at time.Time) Item {
	return Item{ID: id, SourceID: src, Title: id, Published: at}
}

var day = time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC)

func TestMergeDedupesSortsAndCaps(t *testing.T) {
	st := NewStore(t.TempDir())
	n, err := st.Merge("s", []Item{item("s", "a", day), item("s", "b", day.Add(24*time.Hour))})
	if err != nil || n != 2 {
		t.Fatalf("Merge = %d, %v", n, err)
	}
	updated := item("s", "a", day)
	updated.Title = "changed"
	n, _ = st.Merge("s", []Item{updated, item("s", "c", day.Add(48*time.Hour))})
	if n != 1 {
		t.Errorf("added = %d, want 1 (a was already stored)", n)
	}
	got, _ := st.Items("s")
	if len(got) != 3 || got[0].ID != "c" || got[2].Title != "changed" {
		t.Fatalf("items = %+v", got)
	}
	var many []Item
	for i := 0; i < maxItems+20; i++ {
		many = append(many, item("big", fmt.Sprint(i), day.Add(time.Duration(i)*time.Minute)))
	}
	if _, err := st.Merge("big", many); err != nil {
		t.Fatal(err)
	}
	if got, _ := st.Items("big"); len(got) != maxItems || got[0].ID != fmt.Sprint(maxItems+19) {
		t.Fatalf("kept %d, newest %s", len(got), got[0].ID)
	}
}

func TestReadState(t *testing.T) {
	st := NewStore(t.TempDir())
	old, mid, fresh := item(
		"s",
		"old",
		day,
	), item(
		"s",
		"mid",
		day.Add(time.Hour),
	), item(
		"s",
		"new",
		day.Add(48*time.Hour),
	)
	if _, err := st.Merge("s", []Item{old, mid, fresh}); err != nil {
		t.Fatal(err)
	}
	if n, _ := st.Unread("s"); n != 3 {
		t.Fatalf("a new source has %d unread, want 3", n)
	}
	if err := st.MarkRead(fresh); err != nil {
		t.Fatal(err)
	}
	if n, _ := st.Unread("s"); n != 2 {
		t.Errorf("after reading one: %d unread", n)
	}
	// Read everything up to now-ish (just after mid), leaving the newer one's own mark in place.
	if err := st.MarkAllRead("s", day.Add(2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	r, _ := st.Read("s")
	if r.UpTo.IsZero() || len(r.Marks) != 0 {
		t.Errorf("MarkAllRead left %+v", r)
	}
	// MarkAllRead goes up to the newest stored item at least, so nothing is unread.
	if n, _ := st.Unread("s"); n != 0 {
		t.Errorf("after mark all read: %d unread", n)
	}
	// An older item marked unread is an exception below the line; a newer fetched item is unread.
	if err := st.MarkUnread(old); err != nil {
		t.Fatal(err)
	}
	later := item("s", "later", day.Add(72*time.Hour))
	_, _ = st.Merge("s", []Item{later})
	if n, _ := st.Unread("s"); n != 2 {
		t.Errorf("unread = %d, want 2 (old as an exception, later as new)", n)
	}
	// Reading the exception again leaves one mark, which tells another device that it was the later change.
	if err := st.MarkRead(old); err != nil {
		t.Fatal(err)
	}
	if r, _ := st.Read("s"); len(r.Marks) != 1 || !r.IsRead(old) {
		t.Errorf("state = %+v, want the one post read", r)
	}
}

func TestForgetRemovesASource(t *testing.T) {
	st := NewStore(t.TempDir())
	_, _ = st.Merge("s", []Item{item("s", "a", day)})
	_ = st.SetState("s", SourceState{LastError: "x"})
	_ = st.MarkRead(item("s", "a", day))
	if err := st.Forget("s"); err != nil {
		t.Fatal(err)
	}
	if got, _ := st.Items("s"); len(got) != 0 {
		t.Error("items remain")
	}
	if s, _ := st.State("s"); s.LastError != "" {
		t.Error("state remains")
	}
	if r, _ := st.Read("s"); len(r.Marks) != 0 {
		t.Error("read marks remain")
	}
}
