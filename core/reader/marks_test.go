package reader

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"
)

func mark(read bool, at int64) Mark { return Mark{Read: read, At: at} }

func TestMergeTakesTheNewestMark(t *testing.T) {
	at := day.UnixMilli()
	cases := map[string]struct{ a, b, want ReadState }{
		"each has its own": {
			ReadState{Marks: map[string]Mark{"1": mark(true, 1)}},
			ReadState{Marks: map[string]Mark{"2": mark(true, 2)}},
			ReadState{Marks: map[string]Mark{"1": mark(true, 1), "2": mark(true, 2)}},
		},
		"marked unread later": {
			ReadState{Marks: map[string]Mark{"1": mark(true, 1)}},
			ReadState{Marks: map[string]Mark{"1": mark(false, 2)}},
			ReadState{Marks: map[string]Mark{"1": mark(false, 2)}},
		},
		"at the same time read wins": {
			ReadState{Marks: map[string]Mark{"1": mark(true, 1)}},
			ReadState{Marks: map[string]Mark{"1": mark(false, 1)}},
			ReadState{Marks: map[string]Mark{"1": mark(true, 1)}},
		},
		"everything read settles what was before it": {
			ReadState{UpTo: day, UpToAt: at},
			ReadState{Marks: map[string]Mark{"1": mark(false, at-1), "2": mark(false, at+1)}},
			ReadState{UpTo: day, UpToAt: at, Marks: map[string]Mark{"2": mark(false, at+1)}},
		},
		"with nothing": {
			ReadState{UpTo: day, UpToAt: at}, ReadState{}, ReadState{UpTo: day, UpToAt: at},
		},
	}
	for name, c := range cases {
		for _, got := range []ReadState{MergeReadStates(c.a, c.b), MergeReadStates(c.b, c.a), MergeReadStates(MergeReadStates(c.a, c.b), c.b)} {
			if !got.equal(c.want) {
				t.Errorf("%s: %+v, want %+v", name, got, c.want)
			}
		}
	}
}

func TestOnlySoManyMarksAreKept(t *testing.T) {
	a, b := ReadState{}, ReadState{}
	for i := range maxMarks {
		a.set(fmt.Sprintf("a%d", i), true, int64(2*i+1))
		b.set(fmt.Sprintf("b%d", i), true, int64(2*i+2))
	}
	one, other := MergeReadStates(a, b), MergeReadStates(b, a)
	if len(one.Marks) != maxMarks || !one.equal(other) {
		t.Fatalf("%d marks, the same both ways: %v", len(one.Marks), one.equal(other))
	}
	if _, ok := one.Marks["a0"]; ok {
		t.Error("the oldest mark stayed")
	}
}

func TestMarksWithoutTimesAreRead(t *testing.T) {
	st := NewStore(t.TempDir())
	old := `{"a":{"upTo":"2026-12-10T12:00:00+02:00","read":["new"],"unread":["old"]},"b":{"upTo":"0001-01-01T00:00:00Z","read":["x"]}}`
	if err := os.WriteFile(st.readPath(), []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	a, err := st.Read("a")
	if err != nil {
		t.Fatal(err)
	}
	before := time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC)
	after := before.AddDate(0, 0, 9)
	for _, c := range []struct {
		id   string
		at   time.Time
		read bool
	}{{"new", after, true}, {"old", before, false}, {"other", before, true}, {"later", after, false}} {
		if got := a.IsRead(Item{ID: c.id, Published: c.at}); got != c.read {
			t.Errorf("%s: read = %v", c.id, got)
		}
	}
	if b, _ := st.Read("b"); !b.IsRead(Item{ID: "x", Published: after}) || b.IsRead(Item{ID: "y", Published: before}) {
		t.Errorf("b = %+v", b)
	}
	raw, err := json.Marshal(a)
	if err != nil {
		t.Fatal(err)
	}
	var again ReadState
	if err := json.Unmarshal(raw, &again); err != nil || !again.equal(a) {
		t.Errorf("read back as %+v, %v", again, err)
	}
}

func TestAChangeHereWinsAlsoWhenAnotherClockIsAhead(t *testing.T) {
	st := NewStore(t.TempDir())
	post := item("s", "1", day)
	if _, err := st.Merge("s", []Item{post}); err != nil {
		t.Fatal(err)
	}
	ahead := time.Now().Add(time.Hour).UnixMilli()
	theirs := map[string]ReadState{"s": {Marks: map[string]Mark{"1": mark(true, ahead)}}}
	if changed, send, err := st.MergeMarks(theirs); err != nil || !changed || len(send) != 0 {
		t.Fatalf("changed = %v, send = %v, %v", changed, send, err)
	}
	if err := st.MarkUnread(post); err != nil {
		t.Fatal(err)
	}
	changed, send, err := st.MergeMarks(theirs)
	if err != nil || changed || send["s"].Marks["1"].Read {
		t.Fatalf("changed = %v, send = %v, %v", changed, send, err)
	}
	if err := st.MarkAllRead("s", time.Now()); err != nil {
		t.Fatal(err)
	}
	if _, _, err := st.MergeMarks(send); err != nil {
		t.Fatal(err)
	}
	if n, _ := st.Unread("s"); n != 0 {
		t.Error("a mark from before brought the post back")
	}
}
