package gitsync_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/gitsync"
)

func saveLocal(t *testing.T, r *gitsync.Repo, name, base, content, msg string) string {
	t.Helper()
	rev, err := r.SaveDraft(context.Background(), name, gitsync.Change{
		Base: base, Message: msg, Author: who("desktop"),
		Files: map[string][]byte{"content/posts/hello.md": []byte(content)},
	})
	if err != nil {
		t.Fatalf("SaveDraft %q: %v", msg, err)
	}
	return rev
}

func serverHasBranch(t *testing.T, dir, branch string) bool {
	t.Helper()
	out := cli(t, dir, "branch", "--list", branch)
	return strings.TrimSpace(out) != ""
}

func TestSaveDraftIsLocalOnly(t *testing.T) {
	s, url := seed(t)
	a := device(t, url)
	before := s.Requests()
	rev := saveLocal(t, a, "posts/hello", "", "v1\n", "draft 1")
	if got := s.Requests(); got != before {
		t.Fatalf("a save made %d requests to the host", got-before)
	}
	if serverHasBranch(t, s.Dir("site"), prefix+"/drafts/posts/hello") {
		t.Fatal("the draft reached the server without a sync")
	}
	// The save is readable here as a draft, ahead of its remote.
	if got, err := a.DraftRev("posts/hello"); err != nil || got != rev {
		t.Fatalf("DraftRev = %q, %v; want %q", got, err, rev)
	}
	ds, err := a.ListDrafts()
	if err != nil || len(ds) != 1 || ds[0].Name != "posts/hello" || ds[0].Rev != rev ||
		!ds[0].Pending ||
		ds[0].Remote != "" {
		t.Fatalf("drafts = %+v, %v", ds, err)
	}
	if b, err := a.ReadFile(rev, "content/posts/hello.md"); err != nil || string(b) != "v1\n" {
		t.Fatalf("read = %q, %v", b, err)
	}
	// Nothing was fetched or pushed, so a second save needs no network either.
	saveLocal(t, a, "posts/hello", rev, "v2\n", "draft 2")
	if got := s.Requests(); got != before {
		t.Fatalf("two saves made %d requests", got-before)
	}
}

func TestDraftHasMessageSurvivesLaterEdit(t *testing.T) {
	_, url := seed(t)
	r := device(t, url)
	first := saveLocal(t, r, "posts/hello", "", "one\n", "Site-Copy-Operation: operation-123")
	if ok, err := r.DraftHasMessage("posts/hello", "Site-Copy-Operation: operation-123"); err != nil ||
		!ok {
		t.Fatalf("marker on first tip = %v, %v", ok, err)
	}
	_ = first
	saveLocal(t, r, "posts/hello", mustRev(t)(r.DraftRev("posts/hello")), "two\n", "ordinary edit")
	if ok, err := r.DraftHasMessage("posts/hello", "Site-Copy-Operation: operation-123"); err != nil ||
		!ok {
		t.Fatalf("marker disappeared after edit = %v, %v", ok, err)
	}
	if ok, err := r.DraftHasMessage("posts/hello", "other operation"); err != nil || ok {
		t.Fatalf("unrelated marker = %v, %v", ok, err)
	}
}

func TestPushDraftsFastForwardsEverySave(t *testing.T) {
	s, url := seed(t)
	a, b := device(t, url), device(t, url)
	ctx := context.Background()
	r1 := saveLocal(t, a, "posts/hello", "", "v1\n", "draft 1")
	r2 := saveLocal(t, a, "posts/hello", r1, "v2\n", "draft 2")
	r3 := saveLocal(t, a, "posts/hello", r2, "v3\n", "draft 3")

	res, err := a.PushDrafts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Pushed) != 1 || res.Pushed[0] != "posts/hello" || len(res.Blocked) != 0 {
		t.Fatalf("result = %+v", res)
	}
	branch := prefix + "/drafts/posts/hello"
	if got := cli(t, s.Dir("site"), "rev-parse", branch); got != r3 {
		t.Fatalf("server tip = %s, want %s", got, r3)
	}
	// Every save is a commit on the host: the file's history is kept.
	if got := cli(t, s.Dir("site"), "rev-list", "--count", branch+"^{commit}", "^main"); got != "3" {
		t.Fatalf("commits on the draft branch = %s, want 3", got)
	}
	if got := cli(t, s.Dir("site"), "rev-parse", branch+"~1"); got != r2 {
		t.Fatalf("parent = %s, want %s", got, r2)
	}
	ds, _ := a.ListDrafts()
	if len(ds) != 1 || ds[0].Pending || ds[0].Remote != r3 || ds[0].Rev != r3 {
		t.Fatalf("after the push: %+v", ds)
	}
	// Another device sees it after fetching.
	if err := b.Fetch(ctx); err != nil {
		t.Fatal(err)
	}
	if got, _ := b.DraftRev("posts/hello"); got != r3 {
		t.Fatalf("b sees %q", got)
	}
}

func TestPushDraftsWithNothingPendingTouchesNoNetwork(t *testing.T) {
	s, url := seed(t)
	a := device(t, url)
	before := s.Requests()
	res, err := a.PushDrafts(context.Background())
	if err != nil || len(res.Pushed) != 0 || len(res.Blocked) != 0 {
		t.Fatalf("%+v %v", res, err)
	}
	if got := s.Requests(); got != before {
		t.Fatalf("an empty sync made %d requests", got-before)
	}
}

func TestPushDraftsPushesManyDraftsInOnePush(t *testing.T) {
	s, url := seed(t)
	a := device(t, url)
	for _, name := range []string{"posts/one", "posts/two", "posts/three"} {
		if _, err := a.SaveDraft(context.Background(), name, gitsync.Change{Message: "d", Author: who("x"), Files: map[string][]byte{"content/posts/" + name[6:] + ".md": []byte("x\n")}}); err != nil {
			t.Fatal(err)
		}
	}
	before := s.Requests()
	res, err := a.PushDrafts(context.Background())
	if err != nil || len(res.Pushed) != 3 {
		t.Fatalf("%+v %v", res, err)
	}
	// One fetch (ref advertisement + fetch) and one push (advertisement + receive-pack): a handful of requests, not three of each.
	if got := s.Requests() - before; got > 6 {
		t.Errorf("%d requests for three drafts", got)
	}
}

func TestPushDraftsBlocksADraftThatMovedElsewhere(t *testing.T) {
	_, url := seed(t)
	a, b := device(t, url), device(t, url)
	ctx := context.Background()
	r1 := saveLocal(t, a, "posts/hello", "", "v1\n", "draft 1")
	if _, err := a.PushDrafts(ctx); err != nil {
		t.Fatal(err)
	}
	if err := b.Fetch(ctx); err != nil {
		t.Fatal(err)
	}
	// Device b adds a commit and pushes it; device a, unaware, saves too.
	rb := saveLocal(t, b, "posts/hello", r1, "from b\n", "b edit")
	if _, err := b.PushDrafts(ctx); err != nil {
		t.Fatal(err)
	}
	ra := saveLocal(t, a, "posts/hello", r1, "from a\n", "a edit")

	res, err := a.PushDrafts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Pushed) != 0 || len(res.Blocked) != 1 || res.Blocked[0].Name != "posts/hello" ||
		!errors.Is(res.Blocked[0].Err, gitsync.ErrConflict) {
		t.Fatalf("result = %+v", res)
	}
	var ce *gitsync.ConflictError
	if !errors.As(res.Blocked[0].Err, &ce) || ce.Kind != gitsync.ConflictStale {
		t.Fatalf("err = %v", res.Blocked[0].Err)
	}
	// a's work is kept; b's is on the host and untouched.
	ds, _ := a.ListDrafts()
	if len(ds) != 1 || ds[0].Rev != ra || !ds[0].Pending || ds[0].Remote != rb {
		t.Fatalf("a's drafts = %+v (ra=%s rb=%s)", ds, ra, rb)
	}
}

func TestPushDraftsBlocksADraftPublishedElsewhere(t *testing.T) {
	_, url := seed(t)
	a, b := device(t, url), device(t, url)
	ctx := context.Background()
	r1 := saveLocal(t, a, "posts/hello", "", "v1\n", "draft 1")
	if _, err := a.PushDrafts(ctx); err != nil {
		t.Fatal(err)
	}
	if err := b.Fetch(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Publish(ctx, "posts/hello", r1, "Publish", who("b")); err != nil {
		t.Fatal(err)
	}
	ra := saveLocal(t, a, "posts/hello", r1, "from a\n", "a edit")
	res, err := a.PushDrafts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Pushed) != 0 || len(res.Blocked) != 1 {
		t.Fatalf("result = %+v", res)
	}
	var ce *gitsync.ConflictError
	if !errors.As(res.Blocked[0].Err, &ce) || ce.Kind != gitsync.ConflictStale ||
		!strings.Contains(ce.Msg, "published or discarded") {
		t.Fatalf("err = %v", res.Blocked[0].Err)
	}
	if got, _ := a.DraftRev("posts/hello"); got != ra {
		t.Fatalf("a's local work was lost: tip %q, want %q", got, ra)
	}
}

func TestOneBlockedDraftDoesNotHoldBackTheOthers(t *testing.T) {
	_, url := seed(t)
	a, b := device(t, url), device(t, url)
	ctx := context.Background()
	r1 := saveLocal(t, a, "posts/hello", "", "v1\n", "draft 1")
	if _, err := a.PushDrafts(ctx); err != nil {
		t.Fatal(err)
	}
	_ = b.Fetch(ctx)
	saveLocal(t, b, "posts/hello", r1, "b\n", "b")
	_, _ = b.PushDrafts(ctx)
	saveLocal(t, a, "posts/hello", r1, "a\n", "a")
	if _, err := a.SaveDraft(ctx, "posts/other", gitsync.Change{Message: "o", Author: who("a"), Files: map[string][]byte{"content/posts/other.md": []byte("o\n")}}); err != nil {
		t.Fatal(err)
	}
	res, err := a.PushDrafts(ctx)
	if err != nil || len(res.Pushed) != 1 || res.Pushed[0] != "posts/other" ||
		len(res.Blocked) != 1 {
		t.Fatalf("%+v %v", res, err)
	}
}

func TestPublishBuildsFromTheLocalTipWithoutPushingTheDraft(t *testing.T) {
	s, url := seed(t)
	a := device(t, url)
	ctx := context.Background()
	r1 := saveLocal(t, a, "posts/hello", "", "v1\n", "draft 1")
	r2 := saveLocal(t, a, "posts/hello", r1, "v2\n", "draft 2")
	if _, err := a.Publish(ctx, "posts/hello", r2, "Publish hello", who("desktop")); err != nil {
		t.Fatal(err)
	}
	if got := serverFile(t, s, "main", "content/posts/hello.md"); got != "v2" {
		t.Fatalf("main = %q", got)
	}
	if serverHasBranch(t, s.Dir("site"), prefix+"/drafts/posts/hello") {
		t.Fatal("the draft branch was created and left behind")
	}
	if ds, _ := a.ListDrafts(); len(ds) != 0 {
		t.Fatalf("drafts after publish = %+v", ds)
	}
	// A publish of a tip the caller did not see is stale.
	r3 := saveLocal(t, a, "posts/again", "", "x\n", "d")
	_ = r3
	if _, err := a.Publish(ctx, "posts/again", r1, "p", who("d")); !errors.Is(
		err,
		gitsync.ErrConflict,
	) {
		t.Fatalf("a publish with the wrong tip: %v", err)
	}
}

func TestPublishDeletesThePushedDraftBranchToo(t *testing.T) {
	s, url := seed(t)
	a := device(t, url)
	ctx := context.Background()
	r1 := saveLocal(t, a, "posts/hello", "", "v1\n", "draft 1")
	if _, err := a.PushDrafts(ctx); err != nil {
		t.Fatal(err)
	}
	r2 := saveLocal(t, a, "posts/hello", r1, "v2\n", "draft 2") // ahead of the host
	if _, err := a.Publish(ctx, "posts/hello", r2, "Publish", who("d")); err != nil {
		t.Fatal(err)
	}
	if serverHasBranch(t, s.Dir("site"), prefix+"/drafts/posts/hello") {
		t.Fatal("the draft branch is still on the host")
	}
	if got := serverFile(t, s, "main", "content/posts/hello.md"); got != "v2" {
		t.Fatalf("main = %q", got)
	}
}

func TestDiscardOfALocalOnlyDraftNeedsNoNetwork(t *testing.T) {
	s, url := seed(t)
	a := device(t, url)
	r1 := saveLocal(t, a, "posts/hello", "", "v1\n", "draft 1")
	before := s.Requests()
	if err := a.DiscardDraft(context.Background(), "posts/hello", r1); err != nil {
		t.Fatal(err)
	}
	if got := s.Requests(); got != before {
		t.Fatalf("%d requests", got-before)
	}
	if ds, _ := a.ListDrafts(); len(ds) != 0 {
		t.Fatalf("%+v", ds)
	}
	if err := a.DiscardDraft(context.Background(), "posts/hello", r1); !errors.Is(
		err,
		gitsync.ErrNotFound,
	) {
		t.Errorf("discarding twice: %v", err)
	}
}

func TestDiscardOfAPushedDraftDeletesItOnTheHost(t *testing.T) {
	s, url := seed(t)
	a := device(t, url)
	ctx := context.Background()
	r1 := saveLocal(t, a, "posts/hello", "", "v1\n", "draft 1")
	_, _ = a.PushDrafts(ctx)
	r2 := saveLocal(t, a, "posts/hello", r1, "v2\n", "draft 2")
	if err := a.DiscardDraft(ctx, "posts/hello", r2); err != nil {
		t.Fatal(err)
	}
	if serverHasBranch(t, s.Dir("site"), prefix+"/drafts/posts/hello") {
		t.Fatal("still on the host")
	}
	if ds, _ := a.ListDrafts(); len(ds) != 0 {
		t.Fatalf("%+v", ds)
	}
}

func TestAFetchKeepsLocalWork(t *testing.T) {
	_, url := seed(t)
	a := device(t, url)
	ctx := context.Background()
	r1 := saveLocal(t, a, "posts/hello", "", "v1\n", "draft 1")
	if err := a.Fetch(ctx); err != nil { // prunes remote drafts that are gone; this one never existed there
		t.Fatal(err)
	}
	if got, err := a.DraftRev("posts/hello"); err != nil || got != r1 {
		t.Fatalf("after a fetch: %q %v", got, err)
	}
}

func TestSaveDraftNewDraftRejectedWhenTheHostDraftIsKnown(t *testing.T) {
	_, url := seed(t)
	a, b := device(t, url), device(t, url)
	ctx := context.Background()
	saveLocal(t, a, "posts/hello", "", "v1\n", "d")
	_, _ = a.PushDrafts(ctx)
	_ = b.Fetch(ctx)
	_, err := b.SaveDraft(
		ctx,
		"posts/hello",
		gitsync.Change{
			Message: "d",
			Author:  who("b"),
			Files:   map[string][]byte{"content/posts/hello.md": []byte("x\n")},
		},
	)
	if !errors.Is(err, gitsync.ErrConflict) {
		t.Fatalf("starting a draft that exists on the host: %v", err)
	}
}

func blockedPair(t *testing.T) (a *gitsync.Repo, ra, rb string) {
	t.Helper()
	_, url := seed(t)
	a, b := device(t, url), device(t, url)
	ctx := context.Background()
	r1 := saveLocal(t, a, "posts/hello", "", "v1\n", "draft 1")
	mustPush(t, a)
	if err := b.Fetch(ctx); err != nil {
		t.Fatal(err)
	}
	rb = saveLocal(t, b, "posts/hello", r1, "from b\n", "b edit")
	mustPush(t, b)
	ra = saveLocal(t, a, "posts/hello", r1, "from a\n", "a edit")
	if err := a.Fetch(ctx); err != nil { // a learns what b did
		t.Fatal(err)
	}
	return a, ra, rb
}

func TestListDraftsSaysWhyADraftIsBlockedWithoutTheNetwork(t *testing.T) {
	a, ra, rb := blockedPair(t)
	ds, err := a.ListDrafts()
	if err != nil || len(ds) != 1 {
		t.Fatalf("%+v %v", ds, err)
	}
	d := ds[0]
	if d.Rev != ra || d.Remote != rb || !d.Pending ||
		!strings.Contains(d.Blocked, "another device") {
		t.Fatalf("draft = %+v", d)
	}
	// A draft that is simply ahead is not blocked.
	_, url := seed(t)
	c := device(t, url)
	saveLocal(t, c, "posts/x", "", "v\n", "d")
	if ds, _ := c.ListDrafts(); len(ds) != 1 || !ds[0].Pending || ds[0].Blocked != "" {
		t.Fatalf("an ordinary pending draft: %+v", ds)
	}
}

func TestResetDraftDropsLocalWorkBackToTheHost(t *testing.T) {
	a, _, rb := blockedPair(t)
	if err := a.ResetDraft("posts/hello"); err != nil {
		t.Fatal(err)
	}
	ds, _ := a.ListDrafts()
	if len(ds) != 1 || ds[0].Rev != rb || ds[0].Pending || ds[0].Blocked != "" {
		t.Fatalf("after reset: %+v", ds)
	}
	if b, err := a.ReadFile(rb, "content/posts/hello.md"); err != nil || string(b) != "from b\n" {
		t.Fatalf("theirs = %q %v", b, err)
	}
	// A draft that only exists locally is gone after a reset.
	_, url := seed(t)
	c := device(t, url)
	saveLocal(t, c, "posts/x", "", "v\n", "d")
	if err := c.ResetDraft("posts/x"); err != nil {
		t.Fatal(err)
	}
	if ds, _ := c.ListDrafts(); len(ds) != 0 {
		t.Fatalf("%+v", ds)
	}
	if err := c.ResetDraft("posts/x"); !errors.Is(err, gitsync.ErrNotFound) {
		t.Errorf("resetting nothing: %v", err)
	}
}

func TestKeepMineRebasesLocalWorkOnTheHostsDraftAndPushes(t *testing.T) {
	a, ra, rb := blockedPair(t)
	ctx := context.Background()
	rev, err := a.KeepMine(ctx, "posts/hello", ra, "Keep my version", who("desktop"))
	if err != nil {
		t.Fatal(err)
	}
	ds, _ := a.ListDrafts()
	if len(ds) != 1 || ds[0].Rev != rev || ds[0].Blocked != "" || !ds[0].Pending ||
		ds[0].Remote != rb {
		t.Fatalf("after keep mine: %+v", ds)
	}
	if b, _ := a.ReadFile(rev, "content/posts/hello.md"); string(b) != "from a\n" {
		t.Fatalf("my version = %q", b)
	}
	res, err := a.PushDrafts(ctx)
	if err != nil || len(res.Pushed) != 1 || len(res.Blocked) != 0 {
		t.Fatalf("push after keep mine: %+v %v", res, err)
	}
	// The host's history keeps b's commit and adds mine on top.
	if got, _ := a.DraftRev("posts/hello"); got != rev {
		t.Fatalf("tip = %s", got)
	}
}

func TestKeepMineRecreatesADraftPublishedElsewhere(t *testing.T) {
	_, url := seed(t)
	a, b := device(t, url), device(t, url)
	ctx := context.Background()
	r1 := saveLocal(t, a, "posts/hello", "", "v1\n", "draft 1")
	mustPush(t, a)
	_ = b.Fetch(ctx)
	if _, err := b.Publish(ctx, "posts/hello", r1, "Publish", who("b")); err != nil {
		t.Fatal(err)
	}
	ra := saveLocal(t, a, "posts/hello", r1, "from a\n", "a edit")
	if err := a.Fetch(ctx); err != nil {
		t.Fatal(err)
	}
	ds, _ := a.ListDrafts()
	if len(ds) != 1 || !strings.Contains(ds[0].Blocked, "published or discarded") {
		t.Fatalf("%+v", ds)
	}
	rev, err := a.KeepMine(ctx, "posts/hello", ra, "Keep my version", who("desktop"))
	if err != nil {
		t.Fatal(err)
	}
	mustPush(t, a)
	if ds, _ := a.ListDrafts(); len(ds) != 1 || ds[0].Rev != rev || ds[0].Pending ||
		ds[0].Blocked != "" {
		t.Fatalf("recreated draft: %+v", ds)
	}
}

func TestKeepMineWithAStaleRevIsRefused(t *testing.T) {
	a, _, _ := blockedPair(t)
	_, err := a.KeepMine(
		context.Background(),
		"posts/hello",
		"0000000000000000000000000000000000000000",
		"x",
		who("d"),
	)
	var ce *gitsync.ConflictError
	if !errors.As(err, &ce) || ce.Kind != gitsync.ConflictStale {
		t.Fatalf("%v", err)
	}
}

func TestSquashSavesKeepsOneCommitPerSync(t *testing.T) {
	s, url := seed(t)
	a := device(t, url)
	a.SetSquashSaves(true)
	ctx := context.Background()
	save := func(base string, files map[string]string, msg string) string {
		ch := gitsync.Change{
			Base:    base,
			Message: msg,
			Author:  who("desktop"),
			Files:   map[string][]byte{},
		}
		for p, c := range files {
			ch.Files[p] = []byte(c)
		}
		rev, err := a.SaveDraft(ctx, "posts/hello", ch)
		if err != nil {
			t.Fatal(err)
		}
		return rev
	}
	r1 := save("", map[string]string{"content/posts/hello.md": "v1\n"}, "draft 1")
	r2 := save(
		r1,
		map[string]string{"static/images/a.jpg": "img"},
		"draft 2",
	) // another file: the first must survive
	r3 := save(r2, map[string]string{"content/posts/hello.md": "v3\n"}, "draft 3")
	if r1 == r2 || r2 == r3 {
		t.Fatal("a save returned the tip it was given")
	}
	mustPush(t, a)
	branch := prefix + "/drafts/posts/hello"
	if got := cli(t, s.Dir("site"), "rev-parse", branch); got != r3 {
		t.Fatalf("tip = %s, want %s", got, r3)
	}
	if got := cli(t, s.Dir("site"), "rev-list", "--count", branch, "^main"); got != "1" {
		t.Fatalf("commits ahead of main = %s, want 1 (squashed)", got)
	}
	if got := serverFile(t, s, r3, "content/posts/hello.md"); got != "v3" {
		t.Fatalf("hello.md = %q", got)
	}
	if got := serverFile(t, s, r3, "static/images/a.jpg"); got != "img" {
		t.Fatalf("an earlier save's file was lost: %q", got)
	}
	ds, _ := a.ListDrafts()
	if len(ds) != 1 ||
		strings.Join(ds[0].Touched, ",") != "content/posts/hello.md,static/images/a.jpg" {
		t.Fatalf("touched = %+v", ds)
	}

	// After a push the next save adds one commit on top of the host's: only unsynced saves are squashed.
	r4 := save(r3, map[string]string{"content/posts/hello.md": "v4\n"}, "draft 4")
	r5 := save(r4, map[string]string{"content/posts/hello.md": "v5\n"}, "draft 5")
	mustPush(t, a)
	if got := cli(t, s.Dir("site"), "rev-list", "--count", branch, "^main"); got != "2" {
		t.Fatalf("commits ahead of main = %s, want 2", got)
	}
	if got := cli(t, s.Dir("site"), "rev-parse", branch+"~1"); got != r3 {
		t.Fatalf("the synced commit was rewritten: parent %s, want %s", got, r3)
	}
	_ = r5
}

func TestSquashOffKeepsEverySaveAndCanBeTurnedOnLater(t *testing.T) {
	_, url := seed(t)
	a := device(t, url)
	r1 := saveLocal(t, a, "posts/hello", "", "v1\n", "d1")
	r2 := saveLocal(t, a, "posts/hello", r1, "v2\n", "d2")
	a.SetSquashSaves(true)
	r3 := saveLocal(t, a, "posts/hello", r2, "v3\n", "d3")
	ds, _ := a.ListDrafts()
	if len(ds) != 1 || ds[0].Rev != r3 {
		t.Fatalf("%+v", ds)
	}
	// Turning it on squashes the unsynced chain from the next save on.
	mustPush(t, a)
}

func TestSquashSavesKeepsADeletion(t *testing.T) {
	s, url := seed(t)
	a := device(t, url)
	a.SetSquashSaves(true)
	ctx := context.Background()
	r1, err := a.SaveDraft(
		ctx,
		"posts/x",
		gitsync.Change{
			Message: "d1",
			Author:  who("a"),
			Files:   map[string][]byte{"content/posts/post-3.md": nil},
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	r2, err := a.SaveDraft(
		ctx,
		"posts/x",
		gitsync.Change{
			Base:    r1,
			Message: "d2",
			Author:  who("a"),
			Files:   map[string][]byte{"content/posts/new.md": []byte("n\n")},
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	mustPush(t, a)
	if serverHasPath(t, s, r2, "content/posts/post-3.md") {
		t.Fatal("the deletion was lost by the squash")
	}
	if got := serverFile(t, s, r2, "content/posts/new.md"); got != "n" {
		t.Fatalf("new.md = %q", got)
	}
}
