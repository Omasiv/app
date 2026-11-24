package gitsync_test

import (
	"context"
	"strings"
	"testing"

	git "github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/plumbing"

	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/internal/testgit"
)

// fakeAdvancer moves refs/heads/<branch> with a compare-and-swap, the way the shell's
// update-ref does, and records each call. before runs once before the first move.
type fakeAdvancer struct {
	dir    string
	calls  [][2]string
	before func() // e.g. a user commit that makes the first call stale
	sign   func(to string) string
}

func (f *fakeAdvancer) Advance(_ context.Context, branch, from, to string) (string, error) {
	f.calls = append(f.calls, [2]string{from, to})
	if f.before != nil {
		b := f.before
		f.before = nil
		b()
	}
	g, err := git.PlainOpen(f.dir)
	if err != nil {
		return "", err
	}
	name := plumbing.NewBranchReferenceName(branch)
	cur, err := g.Reference(name, true)
	if err != nil {
		return "", err
	}
	if cur.Hash().String() != from {
		return "", gitsync.ErrBranchMoved
	}
	if f.sign != nil {
		to = f.sign(to)
	}
	return to, g.Storer.SetReference(plumbing.NewHashReference(name, plumbing.NewHash(to)))
}

func openCheckoutRepo(
	t *testing.T,
) (*gitsync.Repo, *fakeAdvancer, func(map[string]string, string) string, string) {
	t.Helper()
	dir, commit := testgit.NewCheckout(t)
	commit(map[string]string{"content/posts/a.md": "# A\n"}, "first")
	adv := &fakeAdvancer{dir: dir}
	r, err := gitsync.OpenCheckout(dir, gitsync.Options{
		Branch: "main", DraftPrefix: prefix,
		Checkout: &gitsync.Checkout{Namespace: "s1", Advance: adv},
	})
	if err != nil {
		t.Fatalf("OpenCheckout: %v", err)
	}
	return r, adv, commit, dir
}

func checkoutRef(t *testing.T, dir, ref string) string {
	t.Helper()
	g, err := git.PlainOpen(dir)
	if err != nil {
		t.Fatal(err)
	}
	h, err := g.Reference(plumbing.ReferenceName(ref), true)
	if err != nil {
		t.Fatalf("ref %s: %v", ref, err)
	}
	return h.Hash().String()
}

func refNames(t *testing.T, dir string) []string {
	t.Helper()
	g, _ := git.PlainOpen(dir)
	it, _ := g.References()
	var out []string
	_ = it.ForEach(func(r *plumbing.Reference) error {
		out = append(out, r.Name().String())
		return nil
	})
	return out
}

func saveCheckoutDraft(t *testing.T, r *gitsync.Repo, path, body string) string {
	t.Helper()
	rev, err := r.SaveDraft(context.Background(), "posts/b", gitsync.Change{
		From: mustRev(t)(r.MainRev()), Files: map[string][]byte{path: []byte(body)},
		Message: "draft", Author: who("me"),
	})
	if err != nil {
		t.Fatalf("SaveDraft: %v", err)
	}
	return rev
}

func TestCheckoutReadsBranchTip(t *testing.T) {
	r, _, _, dir := openCheckoutRepo(t)
	if got := mustRev(t)(r.MainRev()); got != checkoutRef(t, dir, "refs/heads/main") {
		t.Fatalf("MainRev = %s, want the checkout's main", got)
	}
}

func TestCheckoutDraftsStayInNamespace(t *testing.T) {
	r, adv, _, dir := openCheckoutRepo(t)
	main := checkoutRef(t, dir, "refs/heads/main")
	saveCheckoutDraft(t, r, "content/posts/b.md", "# B\n")
	for _, n := range refNames(t, dir) {
		if strings.HasPrefix(n, "refs/heads/") && n != "refs/heads/main" {
			t.Fatalf("a draft made branch %s", n)
		}
		if strings.HasPrefix(n, "refs/pressroom/") && !strings.HasPrefix(n, "refs/pressroom/s1/") {
			t.Fatalf("ref %s is outside the site's namespace", n)
		}
	}
	if checkoutRef(t, dir, "refs/heads/main") != main || len(adv.calls) != 0 {
		t.Fatal("a draft save moved the user's branch")
	}
}

func TestCheckoutPublishAdvances(t *testing.T) {
	r, adv, _, dir := openCheckoutRepo(t)
	old := checkoutRef(t, dir, "refs/heads/main")
	rev := saveCheckoutDraft(t, r, "content/posts/b.md", "# B\n")
	if _, err := r.Publish(context.Background(), "posts/b", rev, "Publish b", who("me")); err != nil {
		t.Fatalf("Publish: %v", err)
	}
	if len(adv.calls) != 1 || adv.calls[0][0] != old {
		t.Fatalf("Advance calls = %v, want one from %s", adv.calls, old)
	}
	tip := mustRev(t)(r.MainRev())
	if tip != checkoutRef(t, dir, "refs/heads/main") {
		t.Fatal("MainRev is not the user's branch after publish")
	}
	if b, err := r.ReadFile(tip, "content/posts/b.md"); err != nil || string(b) != "# B\n" {
		t.Fatalf("published file = %q, %v", b, err)
	}
}

func TestCheckoutRetriesWhenBranchMoved(t *testing.T) {
	r, adv, commit, _ := openCheckoutRepo(t)
	rev := saveCheckoutDraft(t, r, "content/posts/b.md", "# B\n")
	var users string
	adv.before = func() { users = commit(map[string]string{"layouts/x.html": "<x>"}, "user's work") }
	if _, err := r.Publish(context.Background(), "posts/b", rev, "Publish b", who("me")); err != nil {
		t.Fatalf("Publish: %v", err)
	}
	if len(adv.calls) != 2 || adv.calls[1][0] != users {
		t.Fatalf(
			"Advance calls = %v, want a second one from the user's commit %s",
			adv.calls,
			users,
		)
	}
	tip := mustRev(t)(r.MainRev())
	for p, want := range map[string]string{"content/posts/b.md": "# B\n", "layouts/x.html": "<x>"} {
		if b, err := r.ReadFile(tip, p); err != nil || string(b) != want {
			t.Fatalf("%s = %q, %v", p, b, err)
		}
	}
}

func TestCheckoutUsesReturnedRev(t *testing.T) {
	r, adv, commit, _ := openCheckoutRepo(t)
	var signed string
	adv.sign = func(string) string {
		signed = commit(map[string]string{"content/posts/b.md": "# B\n"}, "signed copy")
		return signed
	}
	rev := saveCheckoutDraft(t, r, "content/posts/b.md", "# B\n")
	pub, err := r.Publish(context.Background(), "posts/b", rev, "Publish b", who("me"))
	if err != nil {
		t.Fatalf("Publish: %v", err)
	}
	if pub != signed {
		t.Fatalf("Publish returned %s, want the commit on the branch %s", pub, signed)
	}
	if got := mustRev(t)(r.MainRev()); got != signed {
		t.Fatalf("MainRev = %s, want the shell's commit %s", got, signed)
	}
}

func TestCheckoutFetchIsNoop(t *testing.T) {
	r, _, _, _ := openCheckoutRepo(t)
	if err := r.Fetch(context.Background()); err != nil {
		t.Fatalf("Fetch: %v", err)
	}
}

func TestOpenCheckoutRejectsHoldMain(t *testing.T) {
	dir, commit := testgit.NewCheckout(t)
	commit(map[string]string{"a.md": "a"}, "first")
	_, err := gitsync.OpenCheckout(dir, gitsync.Options{
		Branch: "main", DraftPrefix: prefix, HoldMain: true,
		Checkout: &gitsync.Checkout{Namespace: "s1", Advance: &fakeAdvancer{dir: dir}},
	})
	if err == nil {
		t.Fatal("OpenCheckout with HoldMain succeeded")
	}
}
