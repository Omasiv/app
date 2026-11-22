package api

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/webxsid/pressroom/core/schema"
)

var (
	crlfRef = EntryRef{Collection: "posts", Path: "content/posts/crlf.md"}
	tripRef = EntryRef{Collection: "posts", Path: "content/posts/trip/index.md"}
)

// settle waits for the scheduler to go idle and returns the queue.
func settle(t *testing.T, s *Service, site string) OutboxState {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		st, err := s.GetOutbox(site)
		if err != nil {
			t.Fatal(err)
		}
		if !st.Running {
			return st
		}
		if time.Now().After(deadline) {
			t.Fatalf("the Outbox never went idle: %+v", st)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func byState(st OutboxState) map[string]int {
	m := map[string]int{}
	for _, j := range st.Jobs {
		m[j.State]++
	}
	return m
}

func items(dest string, refs ...EntryRef) []OutboxItem {
	var out []OutboxItem
	for _, r := range refs {
		out = append(out, OutboxItem{Ref: r, Dest: dest, Title: r.Path})
	}
	return out
}

func TestOutboxSendsEachPostOnce(t *testing.T) {
	_, _, masto, s, site := crossSite(t, schema.BlueskyPostExplicit, schema.FediversePostExplicit)
	ctx := context.Background()
	in := append(items("fediverse", helloRef, crlfRef, tripRef), items("bluesky", helloRef)...)
	if _, err := s.EnqueueCrosspost(ctx, site.ID, in); err != nil {
		t.Fatal(err)
	}
	// the same posts again, while they are in the queue, add nothing
	if st, _ := s.EnqueueCrosspost(ctx, site.ID, items("fediverse", helloRef)); st.Total != 4 {
		t.Fatalf("a duplicate was queued: %+v", st)
	}
	st := settle(t, s, site.ID)
	if got := byState(st); got[JobPosted] != 4 || st.Done != 4 || st.Total != 4 {
		t.Fatalf("states = %v, %+v", got, st)
	}
	if n := len(masto.Posts()); n != 3 {
		t.Fatalf("the fediverse got %d posts, want 3", n)
	}
	// run it again: everything is posted, so nothing is sent
	if _, err := s.EnqueueCrosspost(ctx, site.ID, items("fediverse", helloRef)); err != nil {
		t.Fatal(err)
	}
	st = settle(t, s, site.ID)
	if n := len(masto.Posts()); n != 3 {
		t.Fatalf("a posted entry was sent again: %d", n)
	}
	for _, j := range st.Jobs {
		if j.Dest == "fediverse" && j.Path == helloRef.Path && j.State != JobLeftOut {
			t.Fatalf("job = %+v", j)
		}
	}
}

func TestOutboxLeavesOutWhatChanged(t *testing.T) {
	_, _, masto, s, site := crossSite(t, schema.BlueskyPostOff, schema.FediversePostExplicit)
	ctx := context.Background()
	// the entry was posted by hand after the review
	if _, err := s.PostEntryToFediverse(ctx, site.ID, helloRef, FediversePostInput{Text: "x"}); err != nil {
		t.Fatal(err)
	}
	// and this one has a draft
	draftOf(t, s, site.ID, "Unpublished", nil)
	if _, err := s.EnqueueCrosspost(ctx, site.ID, items("fediverse", helloRef)); err != nil {
		t.Fatal(err)
	}
	st := settle(t, s, site.ID)
	if got := byState(st); got[JobLeftOut] != 1 || len(masto.Posts()) != 1 {
		t.Fatalf("states = %v, posts = %d", got, len(masto.Posts()))
	}
}

func TestOutboxSignedOutThenRetry(t *testing.T) {
	_, _, masto, s, site := crossSite(t, schema.BlueskyPostOff, schema.FediversePostExplicit)
	ctx := context.Background()
	masto.Revoke()
	if _, err := s.EnqueueCrosspost(ctx, site.ID, items("fediverse", helloRef)); err != nil {
		t.Fatal(err)
	}
	st := settle(t, s, site.ID)
	if got := byState(st); got[JobSignedOut] != 1 && got[JobFailed] != 1 {
		t.Fatalf("states = %v", got)
	}
	masto.Restore()
	signInFediverse(t, s, masto) // signing in again is what clears "signed out"
	// a signed-out job is retried by ID once the user has signed in again
	var ids []string
	for _, j := range st.Jobs {
		ids = append(ids, j.ID)
	}
	if _, err := s.RetryOutbox(ctx, site.ID, ids); err != nil {
		t.Fatal(err)
	}
	st = settle(t, s, site.ID)
	if byState(st)[JobPosted] != 1 || len(masto.Posts()) != 1 {
		t.Fatalf("after retry: %v, posts %d", byState(st), len(masto.Posts()))
	}
}

func TestOutboxStopFinishesTheSendInFlightThenResumes(t *testing.T) {
	_, _, masto, s, site := crossSitePaced(
		t, schema.BlueskyPostOff, schema.FediversePostExplicit, 300*time.Millisecond)
	ctx := context.Background()
	if _, err := s.EnqueueCrosspost(ctx, site.ID, items("fediverse", helloRef, crlfRef, tripRef)); err != nil {
		t.Fatal(err)
	}
	for i := 0; len(masto.Posts()) < 1; i++ {
		if i > 500 {
			t.Fatal("nothing was sent")
		}
		time.Sleep(5 * time.Millisecond)
	}
	if _, err := s.StopOutbox(site.ID); err != nil {
		t.Fatal(err)
	}
	st := settle(t, s, site.ID)
	sent := len(masto.Posts())
	time.Sleep(700 * time.Millisecond)
	if len(masto.Posts()) != sent {
		t.Fatalf("it kept sending after Stop: %d -> %d", sent, len(masto.Posts()))
	}
	got := byState(st)
	if got[JobStopped] != 3-sent || got[JobPosted] != sent || got[JobSending] != 0 {
		t.Fatalf("after stop: %v, sent %d", got, sent)
	}
	if _, err := s.ResumeOutbox(site.ID); err != nil {
		t.Fatal(err)
	}
	st = settle(t, s, site.ID)
	if byState(st)[JobPosted] != 3 || len(masto.Posts()) != 3 {
		t.Fatalf("after resume: %v, posts %d", byState(st), len(masto.Posts()))
	}
}

func TestOutboxRelaunchNeverResendsAnInterruptedPost(t *testing.T) {
	_, _, masto, s, site := crossSite(t, schema.BlueskyPostOff, schema.FediversePostExplicit)
	// a job left `sending` by a quit
	dir, _ := s.outboxPath(site.ID)
	_ = dir
	s.outboxMu.Lock()
	err := s.writeOutbox(site.ID, []OutboxJob{{
		ID: "a", Collection: "posts", Path: helloRef.Path, Dest: "fediverse",
		State: JobSending, At: time.Now(),
	}})
	s.outboxMu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	st, err := s.GetOutbox(site.ID)
	if err != nil || st.Jobs[0].State != JobFailed || st.Jobs[0].Reason == "" {
		t.Fatalf("recovered = %+v, %v", st.Jobs, err)
	}
	time.Sleep(50 * time.Millisecond)
	if len(masto.Posts()) != 0 {
		t.Fatal("an interrupted post was sent again by itself")
	}
}

func TestOutboxRateLimitPausesOnlyThatDestination(t *testing.T) {
	_, _, masto, s, site := crossSite(t, schema.BlueskyPostExplicit, schema.FediversePostExplicit)
	ctx := context.Background()
	s.outboxRateWait = 800 * time.Millisecond // longer than a Bluesky post takes
	masto.RateLimitNext(1)
	in := append(items("fediverse", helloRef), items("bluesky", helloRef)...)
	if _, err := s.EnqueueCrosspost(ctx, site.ID, in); err != nil {
		t.Fatal(err)
	}
	// Bluesky is not held up by the fediverse's wait
	deadline := time.Now().Add(5 * time.Second)
	for {
		st, _ := s.GetOutbox(site.ID)
		done := map[string]string{}
		for _, j := range st.Jobs {
			done[j.Dest] = j.State
		}
		if done["bluesky"] == JobPosted && done["fediverse"] == JobRateLimited {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("states = %+v", st.Jobs)
		}
		time.Sleep(5 * time.Millisecond)
	}
	// after its wait the fediverse goes on by itself
	st := settle(t, s, site.ID)
	if byState(st)[JobPosted] != 2 || len(masto.Posts()) != 1 {
		t.Fatalf("after the wait: %v, posts %d", byState(st), len(masto.Posts()))
	}
}

func TestOutboxResumesWaitingJobsAfterARestart(t *testing.T) {
	_, _, masto, s, site := crossSite(t, schema.BlueskyPostOff, schema.FediversePostExplicit)
	s.outboxMu.Lock()
	err := s.writeOutbox(site.ID, []OutboxJob{{
		ID: "w", Collection: "posts", Path: helloRef.Path, Dest: "fediverse",
		State: JobWaiting, At: time.Now(),
	}})
	s.outboxMu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetOutbox(site.ID); err != nil { // the first look after launch
		t.Fatal(err)
	}
	st := settle(t, s, site.ID)
	if byState(st)[JobPosted] != 1 || len(masto.Posts()) != 1 {
		t.Fatalf("a waiting job was not resumed: %v", byState(st))
	}
}

func TestOutboxAndAutoPostNeverBothPostTheSameEntry(t *testing.T) {
	_, _, masto, s, site := crossSite(t, schema.BlueskyPostOff, schema.FediversePostAuto)
	ctx := context.Background()
	release, ok := s.claimPost(site.ID, helloRef, "fediverse") // an automatic post in flight
	if !ok {
		t.Fatal("could not claim")
	}
	if _, err := s.EnqueueCrosspost(ctx, site.ID, items("fediverse", helloRef)); err != nil {
		t.Fatal(err)
	}
	time.Sleep(100 * time.Millisecond)
	if len(masto.Posts()) != 0 {
		t.Fatal("the Outbox posted while another send held the entry")
	}
	release()
	st := settle(t, s, site.ID)
	if len(masto.Posts()) > 1 || byState(st)[JobFailed] != 0 {
		t.Fatalf("posts %d, %v", len(masto.Posts()), byState(st))
	}
}

func TestAHandMadePostRefusesWhileTheOutboxHoldsTheEntry(t *testing.T) {
	_, _, masto, s, site := crossSite(t, schema.BlueskyPostOff, schema.FediversePostExplicit)
	release, ok := s.claimPost(site.ID, helloRef, "fediverse")
	if !ok {
		t.Fatal("no claim")
	}
	_, err := s.PostEntryToFediverse(
		context.Background(),
		site.ID,
		helloRef,
		FediversePostInput{Text: "x"},
	)
	release()
	if !errors.Is(err, ErrPostBusy) || len(masto.Posts()) != 0 {
		t.Fatalf("err = %v, posts %d", err, len(masto.Posts()))
	}
	if _, err := s.PostEntryToFediverse(context.Background(), site.ID, helloRef, FediversePostInput{Text: "x"}); err != nil {
		t.Fatal(err)
	}
}

func TestOutboxDoesNotSendWhenItCannotRecordThatItIs(t *testing.T) {
	_, _, masto, s, site := crossSite(t, schema.BlueskyPostOff, schema.FediversePostExplicit)
	s.outboxMu.Lock()
	err := s.writeOutbox(site.ID, []OutboxJob{{
		ID: "a", Collection: "posts", Path: helloRef.Path, Dest: "fediverse",
		State: JobWaiting, At: time.Now(),
	}})
	r := s.outboxRunFor(site.ID)
	s.outboxMu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	dir, _ := s.outboxPath(site.ID)
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(dir, 0o755)
	job, _ := s.nextOutboxJob(site.ID, r)
	if job != nil || len(masto.Posts()) != 0 {
		t.Fatalf("a job was handed out although its state could not be saved: %+v", job)
	}
}
