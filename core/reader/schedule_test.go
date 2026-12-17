package reader

import (
	"errors"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)

func TestDueFollowsPauseAndInterval(t *testing.T) {
	src := NewSource(KindFeed, "https://a.example/feed.xml", "A")
	never := SourceState{}
	if !Due(src, never, t0) {
		t.Fatal("a source never fetched is due")
	}
	fetched := SourceState{LastFetch: t0.Add(-30 * time.Minute)}
	if !Due(src, fetched, t0) {
		t.Fatal("with no interval, every refresh fetches it")
	}
	hourly := src
	hourly.Every = time.Hour
	if Due(hourly, fetched, t0) {
		t.Fatal("an hourly source fetched 30 minutes ago is due")
	}
	if !Due(hourly, SourceState{LastFetch: t0.Add(-61 * time.Minute)}, t0) {
		t.Fatal("an hourly source fetched 61 minutes ago is not due")
	}
	hourly.Paused = true
	if Due(hourly, SourceState{}, t0) {
		t.Fatal("a paused source is due")
	}
}

func TestScheduleOfNamesDueSourcesAndTheNextOne(t *testing.T) {
	st := NewStore(t.TempDir())
	now := NewSource(KindFeed, "https://now.example/feed.xml", "Now")
	hourly := NewSource(KindFeed, "https://hourly.example/feed.xml", "Hourly")
	hourly.Every = time.Hour
	paused := NewSource(KindFeed, "https://paused.example/feed.xml", "Paused")
	paused.Paused = true
	if err := st.SetState(hourly.ID, SourceState{LastFetch: t0.Add(-30 * time.Minute)}); err != nil {
		t.Fatal(err)
	}
	sched, err := ScheduleOf([]Source{now, hourly, paused}, st, t0)
	if err != nil {
		t.Fatal(err)
	}
	if len(sched.Due) != 1 || sched.Due[0] != now.ID {
		t.Fatalf("due = %v, want only the source with no interval", sched.Due)
	}
	if want := t0.Add(30 * time.Minute); !sched.Next.Equal(want) {
		t.Fatalf("next = %v, want %v", sched.Next, want)
	}
	due, err := DueSources([]Source{now, hourly, paused}, st, t0)
	if err != nil || len(due) != 1 || due[0].ID != now.ID {
		t.Fatalf("DueSources = %+v, %v", due, err)
	}
}

func TestNothingToSchedule(t *testing.T) {
	st := NewStore(t.TempDir())
	paused := NewSource(KindFeed, "https://paused.example/feed.xml", "P")
	paused.Paused = true
	sched, err := ScheduleOf([]Source{paused}, st, t0)
	if err != nil || len(sched.Due) != 0 || !sched.Next.IsZero() {
		t.Fatalf("schedule = %+v, %v", sched, err)
	}
}

func TestSetOptionsChangesOnlyTheOptions(t *testing.T) {
	dir := t.TempDir()
	s, err := AddFeed(dir, "https://a.example/feed.xml", "A", "Friends")
	if err != nil {
		t.Fatal(err)
	}
	if err := SetOptions(dir, s.ID, Options{Paused: true, Every: 2 * time.Hour, Readable: true}); err != nil {
		t.Fatal(err)
	}
	got, err := LoadSubscriptions(dir)
	if err != nil || len(got) != 1 {
		t.Fatalf("subscriptions = %+v, %v", got, err)
	}
	g := got[0]
	if !g.Paused || g.Every != 2*time.Hour || !g.Readable {
		t.Fatalf("options not saved: %+v", g.Options)
	}
	if g.URL != s.URL || g.Title != "A" || g.Folder != "Friends" {
		t.Fatalf("address, title or folder changed: %+v", g)
	}
	if err := SetOptions(dir, s.ID, Options{Every: -time.Minute}); !errors.Is(err, ErrOptions) {
		t.Fatalf("negative interval: err = %v, want ErrOptions", err)
	}
	if err := SetOptions(dir, "nope", Options{}); !errors.Is(err, ErrNoSource) {
		t.Fatalf("unknown id: err = %v, want ErrNoSource", err)
	}
}
