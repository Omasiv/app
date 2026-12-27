package outbox

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

var here = Here{Device: "mac", Accounts: []string{"bluesky|me", "fediverse|me", "micropub|me", "devto|me"}, Sites: []string{"s1", "s2"}}

var start = time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)

func store(t *testing.T) Store {
	t.Helper()
	return Store{Path: filepath.Join(t.TempDir(), "shell", "outbox.json")}
}

func item(path, dest string) Item {
	return Item{Site: "s1", Collection: "posts", Path: path, Title: path, Dest: dest, Account: "me", Text: "t " + path}
}

func add(t *testing.T, s Store, first bool, items ...Item) {
	t.Helper()
	if n, err := s.Add(items, first, "mac", start); err != nil || n != len(items) {
		t.Fatalf("add = %d, %v", n, err)
	}
}

func next(t *testing.T, s Store, now time.Time) Due {
	t.Helper()
	d, err := s.Next(here, now)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// send takes the next job, which must be path's, and finishes it.
func send(t *testing.T, s Store, now time.Time, path string, r Result) {
	t.Helper()
	d := next(t, s, now)
	if d.Job == nil || d.Job.Path != path {
		t.Fatalf("next = %+v, want %s", d.Job, path)
	}
	ok(t, s.Finish(d.Job.ID, r, now))
}

func ok(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func states(t *testing.T, s Store) map[string]State {
	t.Helper()
	q, err := s.Read()
	ok(t, err)
	out := map[string]State{}
	for _, j := range q.Jobs {
		if !j.settled() {
			out[j.Path+" "+j.Dest] = j.State
		}
	}
	return out
}

func want(t *testing.T, s Store, w map[string]State) {
	t.Helper()
	if got := states(t, s); !reflect.DeepEqual(got, w) {
		t.Fatalf("states = %v, want %v", got, w)
	}
}

var posted = Result{State: Posted, Made: Made{URL: "https://x.test/1"}}

func TestOneAccountIsPacedAndAnotherDoesNotWait(t *testing.T) {
	s := store(t)
	add(t, s, false, item("a", "fediverse"), item("b", "fediverse"), item("a", "devto"))
	send(t, s, start, "a", posted)
	// b waits for the pace; dev.to is another account.
	d := next(t, s, start)
	if d.Job == nil || d.Job.Dest != "devto" {
		t.Fatalf("next = %+v", d.Job)
	}
	ok(t, s.Finish(d.Job.ID, posted, start))
	if d := next(t, s, start.Add(10*time.Second)); d.Job != nil || d.Wait != 20*time.Second || len(d.Links) != 0 {
		t.Fatalf("too soon = %+v", d)
	}
	send(t, s, start.Add(Pace), "b", posted)
}

func TestTheSameAccountIsPacedOverTwoSites(t *testing.T) {
	s := store(t)
	other := item("a", "fediverse")
	other.Site = "s2"
	add(t, s, false, item("a", "fediverse"), other)
	send(t, s, start, "a", posted)
	if d := next(t, s, start); d.Job != nil || d.Wait != Pace {
		t.Fatalf("next = %+v", d)
	}
}

func TestAnAccountSendsOnePostAtATime(t *testing.T) {
	s := store(t)
	add(t, s, false, item("a", "fediverse"), item("b", "fediverse"))
	if d := next(t, s, start); d.Job == nil {
		t.Fatal("nothing due")
	}
	if d := next(t, s, start.Add(time.Hour)); d.Job != nil {
		t.Fatalf("a second one while the first is being sent: %+v", d.Job)
	}
}

func TestARateLimitHoldsTheAccountForAsLongAsTheServiceAsks(t *testing.T) {
	for _, c := range []struct{ asked, held time.Duration }{{2 * time.Minute, 2 * time.Minute}, {0, LimitWait}, {time.Second, Pace}} {
		s := store(t)
		add(t, s, false, item("a", "fediverse"))
		send(t, s, start, "a", Result{Limited: true, Wait: c.asked, Reason: "slow down"})
		want(t, s, map[string]State{"a fediverse": Waiting})
		if d := next(t, s, start); d.Job != nil || d.Wait != c.held {
			t.Errorf("asked %v: wait %v, want %v", c.asked, d.Wait, c.held)
		}
	}
}

func TestAServiceThatIsNotReachedIsTriedAgainLaterEachTime(t *testing.T) {
	s := store(t)
	add(t, s, false, item("a", "fediverse"))
	now := start
	for _, w := range []time.Duration{30 * time.Second, time.Minute, 2 * time.Minute, 4 * time.Minute, 8 * time.Minute, maxBackoff, maxBackoff} {
		send(t, s, now, "a", Result{State: Waiting, Reason: "offline"})
		if d := next(t, s, now); d.Job != nil || d.Wait != w {
			t.Fatalf("wait = %v, want %v", d.Wait, w)
		}
		now = now.Add(w)
	}
	send(t, s, now, "a", posted)
}

func TestStopPausesWhatWaitsAndALaterPublishStillGoesOut(t *testing.T) {
	s := store(t)
	add(t, s, false, item("a", "fediverse"), item("b", "fediverse"))
	d := next(t, s, start)
	ok(t, s.Stop(start))
	want(t, s, map[string]State{"a fediverse": Sending, "b fediverse": Paused})
	ok(t, s.Finish(d.Job.ID, posted, start))
	add(t, s, true, item("new", "fediverse"))
	send(t, s, start.Add(Pace), "new", posted)
	want(t, s, map[string]State{"a fediverse": Posted, "b fediverse": Paused, "new fediverse": Posted})
	ok(t, s.Resume(start))
	send(t, s, start.Add(2*Pace), "b", posted)
}

func TestAPostThatWasStoppedWhileSendingDoesNotTryAgain(t *testing.T) {
	s := store(t)
	add(t, s, false, item("a", "fediverse"))
	d := next(t, s, start)
	ok(t, s.Stop(start))
	ok(t, s.Finish(d.Job.ID, Result{State: Waiting, Reason: "offline"}, start))
	want(t, s, map[string]State{"a fediverse": Paused})
}

func TestAPublishGoesBeforeALongRun(t *testing.T) {
	s := store(t)
	add(t, s, false, item("a", "fediverse"), item("b", "fediverse"))
	add(t, s, true, item("n1", "fediverse"), item("n2", "fediverse"))
	send(t, s, start, "n1", posted)
	send(t, s, start.Add(Pace), "n2", posted)
	send(t, s, start.Add(2*Pace), "a", posted)
}

func TestAnEntryIsNotQueuedTwice(t *testing.T) {
	for _, c := range []struct {
		state State
		again bool
	}{{Posted, false}, {Unknown, false}, {Failed, true}, {LeftOut, true}, {SignedOut, true}, {Done, true}} {
		s := store(t)
		add(t, s, false, item("a", "fediverse"))
		if n, _ := s.Add([]Item{item("a", "fediverse")}, false, "mac", start); n != 0 {
			t.Error("queued again while it waits")
		}
		send(t, s, start, "a", Result{State: c.state})
		edited := item("a", "fediverse")
		edited.Text = "edited"
		n, err := s.Add([]Item{edited, edited}, false, "mac", start)
		ok(t, err)
		if (n == 1) != c.again {
			t.Errorf("%s: queued %d", c.state, n)
		}
		q, _ := s.Read()
		if len(q.Jobs) != 1 || (q.Jobs[0].Text == "edited") != c.again {
			t.Errorf("%s: jobs = %+v", c.state, q.Jobs)
		}
	}
}

func TestAfterAQuitAPostMayBeOut(t *testing.T) {
	s := store(t)
	add(t, s, false, item("a", "micropub"))
	if d := next(t, s, start); d.Job == nil || d.Job.Maybe {
		t.Fatalf("next = %+v", d.Job)
	}
	ok(t, s.Recover("phone", start)) // another device's quit
	want(t, s, map[string]State{"a micropub": Sending})
	ok(t, s.Recover("mac", start))
	d := next(t, s, start)
	if d.Job == nil || !d.Job.Maybe {
		t.Fatalf("after a quit = %+v", d.Job)
	}
	ok(t, s.Finish(d.Job.ID, Result{State: Unknown}, start))
	if d := next(t, s, start.Add(time.Hour)); d.Job != nil {
		t.Fatal("sent again by itself")
	}
	// Only the user sends one again that may be out.
	ok(t, s.Retry([]string{d.Job.ID}, "mac", start))
	if d := next(t, s, start.Add(time.Hour)); d.Job == nil || d.Job.Maybe {
		t.Fatalf("after the user's yes = %+v", d.Job)
	}
}

func TestATryThatMayHavePostedStaysSoUntilItIsSettled(t *testing.T) {
	s := store(t)
	add(t, s, false, item("a", "fediverse"))
	send(t, s, start, "a", Result{State: Waiting, Maybe: true, Reason: "no answer"})
	now := start.Add(time.Hour)
	send(t, s, now, "a", Result{State: Waiting, Reason: "offline"})
	if d := next(t, s, now.Add(time.Hour)); d.Job == nil || !d.Job.Maybe {
		t.Fatalf("next = %+v", d.Job)
	}
}

func TestAnAccountWithNoSignInHere(t *testing.T) {
	s := store(t)
	add(t, s, false, item("mine", "devto"))
	if _, err := s.Add([]Item{item("theirs", "devto")}, false, "phone", start); err != nil {
		t.Fatal(err)
	}
	d, err := s.Next(Here{Device: "mac", Accounts: []string{"fediverse|me"}, Sites: here.Sites}, start)
	ok(t, err)
	if d.Job != nil || d.Wait >= 0 {
		t.Fatalf("next = %+v", d)
	}
	want(t, s, map[string]State{"mine devto": SignedOut, "theirs devto": Waiting})
}

func TestLinksAreSavedAtTheEndOfARunAndEveryTenMinutes(t *testing.T) {
	s := store(t)
	add(t, s, false, item("a", "fediverse"), item("b", "fediverse"))
	send(t, s, start, "a", posted)
	if d := next(t, s, start.Add(time.Second)); len(d.Links) != 0 {
		t.Fatal("links are due in the middle of a run")
	}
	if d := next(t, s, start.Add(LinksEvery)); !reflect.DeepEqual(d.Links, []string{"s1"}) || d.Job == nil {
		t.Fatalf("after ten minutes = %+v", d)
	}
	ok(t, s.Finish(ID("s1", "b", "fediverse"), Result{State: Failed}, start.Add(LinksEvery)))
	d := next(t, s, start.Add(LinksEvery))
	if !reflect.DeepEqual(d.Links, []string{"s1"}) || d.Wait != 0 {
		t.Fatalf("at the end = %+v", d)
	}
	js, err := s.Unlinked("s1")
	ok(t, err)
	if len(js) != 1 || js[0].Made.URL != "https://x.test/1" {
		t.Fatalf("unlinked = %+v", js)
	}
	ok(t, s.Linked([]string{js[0].ID}, start))
	want(t, s, map[string]State{"b fediverse": Failed})
	if d := next(t, s, start.Add(LinksEvery)); d.Wait >= 0 || len(d.Links) != 0 {
		t.Fatalf("nothing left = %+v", d)
	}
}

func TestAStoppedRunSavesItsLinks(t *testing.T) {
	s := store(t)
	add(t, s, false, item("a", "fediverse"), item("b", "fediverse"))
	send(t, s, start, "a", posted)
	ok(t, s.Stop(start))
	if d := next(t, s, start); len(d.Links) != 1 {
		t.Fatalf("due = %+v", d)
	}
}

func TestALinkThatCantBeSavedIsHeldUntilReleased(t *testing.T) {
	s := store(t)
	add(t, s, false, item("a", "fediverse"))
	send(t, s, start, "a", posted)
	id := ID("s1", "a", "fediverse")
	ok(t, s.HoldLinks([]string{id}, "draft"))
	if d := next(t, s, start.Add(time.Hour)); len(d.Links) != 0 || d.Wait >= 0 {
		t.Fatalf("held = %+v", d)
	}
	ok(t, s.Remove([]string{id}, start))
	want(t, s, map[string]State{"a fediverse": Posted})
	ok(t, s.ReleaseLinks("s1"))
	if d := next(t, s, start); len(d.Links) != 1 {
		t.Fatalf("released = %+v", d)
	}
}

func TestRemoveLeavesTheOneBeingSent(t *testing.T) {
	s := store(t)
	add(t, s, false, item("a", "fediverse"), item("b", "fediverse"))
	d := next(t, s, start)
	ok(t, s.Remove([]string{d.Job.ID, ID("s1", "b", "fediverse")}, start))
	want(t, s, map[string]State{"a fediverse": Sending})
	ok(t, s.RemoveSite("s1", start))
	want(t, s, map[string]State{})
	ok(t, s.Finish(d.Job.ID, posted, start))
	want(t, s, map[string]State{})
}

func TestAQueueThatCantBeReadIsLeftAsItIs(t *testing.T) {
	s := store(t)
	ok(t, os.MkdirAll(filepath.Dir(s.Path), 0o700))
	for _, content := range []string{"{not json", `{"version":9,"jobs":[]}`} {
		ok(t, os.WriteFile(s.Path, []byte(content), 0o600))
		if _, err := s.Add([]Item{item("a", "devto")}, false, "mac", start); err == nil {
			t.Error("added to a queue that can't be read")
		}
		if b, _ := os.ReadFile(s.Path); string(b) != content {
			t.Errorf("the file is now %q", b)
		}
	}
}

func TestLeftIsTheSlowestAccounts(t *testing.T) {
	s := store(t)
	add(t, s, false, item("a", "fediverse"), item("b", "fediverse"), item("c", "fediverse"), item("a", "devto"))
	q, _ := s.Read()
	if got := q.Left(start); got != 2*Pace {
		t.Fatalf("left = %v", got)
	}
	send(t, s, start, "a", posted)
	q, _ = s.Read()
	if got := q.Left(start.Add(10 * time.Second)); got != 50*time.Second {
		t.Fatalf("left after one = %v", got)
	}
}

func TestNextLeavesASiteThatIsNotHere(t *testing.T) {
	s := store(t)
	add(t, s, false, item("a", "bluesky"))
	away := Here{Device: "iphone", Accounts: here.Accounts}
	if d, err := s.Next(away, start); err != nil || d.Job != nil || d.Wait >= 0 {
		t.Fatalf("next without the site = %+v, %v", d, err)
	}
	send(t, s, start, "a", Result{State: Posted, Made: Made{URL: "u"}})
	if d, err := s.Next(away, start.Add(time.Hour)); err != nil || len(d.Links) != 0 || d.Wait >= 0 {
		t.Fatalf("links without the site = %+v, %v", d, err)
	}
}
