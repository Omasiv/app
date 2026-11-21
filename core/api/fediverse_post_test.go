package api

import (
	"context"
	"errors"
	"io/fs"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/internal/fakemasto"
	"github.com/webxsid/pressroom/core/internal/testgit"
)

var helloRef = EntryRef{Collection: "posts", Path: helloPath}

// fediverseOn is a site with fediverse posting on for the posts collection.
func fediverseOn(
	t *testing.T,
) (*testgit.Server, *fakemasto.Server, *Service, SiteSummary, FediverseIdentity) {
	t.Helper()
	srv, f, s, site, x := fediverseSite(t)
	if _, err := s.SaveFediverseSettings(context.Background(), site.ID, fediverseInput(x)); err != nil {
		t.Fatal(err)
	}
	return srv, f, s, site, x
}

const helloLinked = "---\ntitle: Hello\ndate: 2026-01-05\n# a comment\ntags: [a, b]\nfediverse:\n  id: s1\n  instance: https://masto.example.com\n  url: https://masto.example.com/@alice/s1\n---\n\nHello body.\n"

func TestPreviewFediversePost(t *testing.T) {
	_, _, s, site, _ := fediverseOn(t)
	p, err := s.PreviewFediversePost(context.Background(), site.ID, helloRef)
	if err != nil {
		t.Fatal(err)
	}
	if p.Text != "Hello\n\nhttps://blog.example.com/posts/hello/" || p.Visibility != "unlisted" ||
		p.Limit != 500 ||
		p.Used != 5+2+23 {
		t.Fatalf("preview = %+v", p)
	}
}

func TestFediversePostWritesLinkBack(t *testing.T) {
	srv, f, s, site, _ := fediverseOn(t)
	ctx := context.Background()
	before := commitCount(t, srv)
	prev, _ := s.PreviewFediversePost(ctx, site.ID, helloRef)
	post, err := s.PostEntryToFediverse(
		ctx,
		site.ID,
		helloRef,
		FediversePostInput{Text: prev.Text, Visibility: prev.Visibility},
	)
	if err != nil {
		t.Fatal(err)
	}
	if post.URL != "https://masto.example.com/@alice/s1" || post.ID != "s1" ||
		post.Instance != fakemasto.URL {
		t.Fatalf("post = %+v", post)
	}
	if ps := f.Posts(); len(ps) != 1 || ps[0].Text != prev.Text || ps[0].Visibility != "unlisted" {
		t.Fatalf("server posts = %+v", ps)
	}
	if commitCount(t, srv) != before+1 {
		t.Fatal("the link write-back should be one commit")
	}
	// Only the key's lines are added; every other byte stays.
	if got := onServer(t, srv, "main", helloPath); got != helloLinked {
		t.Fatalf("entry =\n%q\nwant\n%q", got, helloLinked)
	}
	// Other files are untouched.
	if got := onServer(t, srv, "main", "content/posts/crlf.md"); got != contentFiles["content/posts/crlf.md"] {
		t.Fatalf("another entry changed: %q", got)
	}
}

func TestFediversePostWritesLinkBackToml(t *testing.T) {
	srv, _, s, site, _ := fediverseOn(t)
	ref := EntryRef{Collection: "posts", Path: "content/posts/hugo.md"}
	if _, err := s.PostEntryToFediverse(context.Background(), site.ID, ref, FediversePostInput{Text: "Hugo https://blog.example.com/posts/hugo/", Visibility: "public"}); err != nil {
		t.Fatal(err)
	}
	want := "+++\ntitle = \"Hugo\"\nmenu.main.weight = 1\nfediverse = { id = \"s1\", instance = \"https://masto.example.com\", url = \"https://masto.example.com/@alice/s1\" }\n[params]\n  a = 1\n[[resources]]\n  src = \"a.jpg\"\n+++\nBody\n"
	if got := onServer(t, srv, "main", ref.Path); got != want {
		t.Fatalf("entry =\n%q\nwant\n%q", got, want)
	}
}

func TestFediversePostRetryNoDuplicate(t *testing.T) {
	srv, f, s, site, _ := fediverseOn(t)
	ctx := context.Background()
	in := FediversePostInput{
		Text:       "Hello https://blog.example.com/posts/hello/",
		Visibility: "public",
	}
	f.DropNextResponse()
	if _, err := s.PostEntryToFediverse(ctx, site.ID, helloRef, in); err == nil {
		t.Fatal("the first call should fail: the response was lost")
	}
	if got := onServer(t, srv, "main", helloPath); strings.Contains(got, "fediverse:") {
		t.Fatalf("a failed post left a link: %q", got)
	}
	post, err := s.PostEntryToFediverse(ctx, site.ID, helloRef, in)
	if err != nil {
		t.Fatal(err)
	}
	if n := len(f.Posts()); n != 1 || post.ID != f.Posts()[0].ID {
		t.Fatalf("posts on the server = %d, retry returned %q", n, post.ID)
	}
	if _, err := s.PostEntryToFediverse(ctx, site.ID, helloRef, in); !errors.Is(
		err,
		ErrFediverseAlreadyPosted,
	) {
		t.Fatalf("third call = %v, want ErrFediverseAlreadyPosted", err)
	}
	if len(f.Posts()) != 1 {
		t.Fatal("posted twice")
	}
}

func TestFediversePostRefused(t *testing.T) {
	srv, f, s, site, x := fediverseOn(t)
	ctx := context.Background()
	ok := FediversePostInput{Text: "x https://blog.example.com/p/", Visibility: "public"}

	if _, err := s.PostEntryToFediverse(ctx, site.ID, EntryRef{Collection: "posts", Path: "content/posts/missing.md"}, ok); !errors.Is(
		err,
		ErrNotFound,
	) {
		t.Errorf("unpublished entry = %v, want ErrNotFound", err)
	}
	if _, err := s.PostEntryToFediverse(ctx, site.ID, helloRef, FediversePostInput{Text: "  ", Visibility: "public"}); err == nil {
		t.Error("an empty post was accepted")
	}
	if _, err := s.PostEntryToFediverse(ctx, site.ID, helloRef, FediversePostInput{Text: strings.Repeat("x", 600), Visibility: "public"}); err == nil ||
		!strings.Contains(err.Error(), "500") {
		t.Errorf("a 600-character post = %v, want a too-long message naming the limit", err)
	}
	if _, err := s.PostEntryToFediverse(ctx, site.ID, helloRef, FediversePostInput{Text: "x", Visibility: "followers"}); err == nil {
		t.Error("an unknown visibility was accepted")
	}
	// A draft is not published yet.
	e := open(t, s, site.ID, "posts", helloPath)
	save(
		t,
		s,
		site.ID,
		EntryEdit{Ref: e.Ref, Base: e.Base, Fields: map[string]any{"title": "Changed"}},
	)
	if _, err := s.PostEntryToFediverse(ctx, site.ID, helloRef, ok); !errors.Is(err, ErrConflict) {
		t.Errorf("entry with a draft = %v, want a conflict", err)
	}
	if len(f.Posts()) != 0 {
		t.Fatalf("a refused post reached the server: %+v", f.Posts())
	}
	// A collection that does not post.
	in := fediverseInput(x)
	in.Collections["posts"] = fediverseInput(x).Collections["posts"]
	c := in.Collections["posts"]
	c.Post = "off"
	in.Collections["posts"] = c
	if _, err := s.SaveFediverseSettings(ctx, site.ID, in); err != nil {
		t.Fatal(err)
	}
	if _, err := s.PostEntryToFediverse(ctx, site.ID, EntryRef{Collection: "posts", Path: "content/posts/hugo.md"}, ok); err == nil ||
		!strings.Contains(err.Error(), "does not post") {
		t.Errorf("collection off = %v", err)
	}
	_ = srv
}

func TestFediversePostSignedOut(t *testing.T) {
	srv, f, s, site, _ := fediverseOn(t)
	f.Revoke()
	_, err := s.PostEntryToFediverse(
		context.Background(),
		site.ID,
		helloRef,
		FediversePostInput{Text: "x https://blog.example.com/p/", Visibility: "public"},
	)
	if !errors.Is(err, ErrFediverseNoSession) {
		t.Fatalf("revoked token = %v, want ErrFediverseNoSession", err)
	}
	if got := onServer(t, srv, "main", helloPath); got != contentFiles[helloPath] {
		t.Fatalf("a failed post changed the entry: %q", got)
	}
}

func TestFediverseStates(t *testing.T) {
	_, f, s, site, x := fediverseSite(t)
	ctx := context.Background()
	state := func() EntryFediverse {
		t.Helper()
		st, err := s.GetEntryFediverse(ctx, site.ID, helloRef)
		if err != nil {
			t.Fatal(err)
		}
		return st
	}
	if st := state(); st.State != "off" {
		t.Fatalf("no settings: %+v", st)
	}
	if _, err := s.SaveFediverseSettings(ctx, site.ID, fediverseInput(x)); err != nil {
		t.Fatal(err)
	}
	if st := state(); st.State != "ready" || st.Post != nil {
		t.Fatalf("ready: %+v", st)
	}
	post, err := s.PostEntryToFediverse(
		ctx,
		site.ID,
		helloRef,
		FediversePostInput{
			Text:       "Hello https://blog.example.com/posts/hello/",
			Visibility: "public",
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	f.AddReply(post.ID, "bob@other.example", "Bob", "<p>nice</p>")
	f.SetCounts(post.ID, 1, 4, 2)
	st := state()
	if st.State != "posted" || st.Post == nil || st.Post.URL != post.URL || st.Gone ||
		st.Counts.Replies != 1 || st.Counts.Favourites != 4 || st.Counts.Boosts != 2 ||
		len(
			st.Replies,
		) != 1 || st.Replies[0].AuthorAcct != "bob@other.example" || st.Replies[0].HTML != "<p>nice</p>" {
		t.Fatalf("posted: %+v", st)
	}
	f.DeletePost(post.ID)
	if st := state(); st.State != "posted" || !st.Gone || st.Post == nil || len(st.Replies) != 0 {
		t.Fatalf("deleted on the server: %+v", st)
	}
	f.Revoke()
	if st := state(); st.State != "signedout" || st.Post == nil {
		t.Fatalf("revoked: %+v", st)
	}
}

func TestFediverseStateWithoutSecretIsSignedOut(t *testing.T) {
	_, _, s, site, x := fediverseOn(t)
	// Another device has the committed settings but no sign-in; the keychain value is the same as absent.
	if err := s.store.Delete(fediverseSecretKey(x.ID)); err != nil {
		t.Fatal(err)
	}
	st, err := s.GetEntryFediverse(context.Background(), site.ID, helloRef)
	if err != nil || st.State != "signedout" {
		t.Fatalf("no sign-in on this device: %+v, %v", st, err)
	}
	if _, err := s.PostEntryToFediverse(context.Background(), site.ID, helloRef, FediversePostInput{Text: "x https://blog.example.com/p/", Visibility: "public"}); !errors.Is(
		err,
		ErrFediverseNoSession,
	) {
		t.Fatalf("post without a sign-in = %v", err)
	}
}

func TestFediverseStateForUnpublishedEntry(t *testing.T) {
	_, _, s, site, _ := fediverseOn(t)
	ctx := context.Background()
	ref := EntryRef{Collection: "posts", Path: "content/posts/brand-new.md"}
	// A new entry has no file on the publish branch yet, but it can be posted once it is published.
	st, err := s.GetEntryFediverse(ctx, site.ID, ref)
	if err != nil || st.State != "ready" || st.Post != nil {
		t.Fatalf("unpublished entry = %+v, %v; want ready", st, err)
	}
	// Previewing or posting it before it is published is still refused.
	if _, err := s.PreviewFediversePost(ctx, site.ID, ref); !errors.Is(err, ErrNotFound) {
		t.Errorf("preview before publish = %v, want ErrNotFound", err)
	}
	if _, err := s.PostEntryToFediverse(ctx, site.ID, ref, FediversePostInput{Text: "x https://blog.example.com/p/", Visibility: "public"}); !errors.Is(
		err,
		ErrNotFound,
	) {
		t.Errorf("post before publish = %v, want ErrNotFound", err)
	}
}

func TestFediversePostRefusedWhenTheLinkCannotBeSaved(t *testing.T) {
	_, f, s, site, _ := fediverseOn(t)
	ctx := context.Background()
	ref := EntryRef{
		Collection: "posts",
		Path:       "content/posts/data.md",
	} // JSON frontmatter is read-only
	_, err := s.PostEntryToFediverse(
		ctx,
		site.ID,
		ref,
		FediversePostInput{Text: "x https://blog.example.com/posts/data/", Visibility: "public"},
	)
	if err == nil || !strings.Contains(err.Error(), "can't be edited") {
		t.Fatalf("post for a JSON entry = %v, want a refusal before anything is posted", err)
	}
	if len(f.Posts()) != 0 {
		t.Fatalf("a post was made although its link could not be saved: %+v", f.Posts())
	}
	if st, err := s.GetEntryFediverse(ctx, site.ID, ref); err != nil || st.State != "off" {
		t.Fatalf("state for a JSON entry = %+v, %v; want off", st, err)
	}
}

func TestFediversePostRemembersWhenTheLinkWriteBackFails(t *testing.T) {
	srv, f, s, site, _ := fediverseOn(t)
	ctx := context.Background()
	in := FediversePostInput{
		Text:       "Hello https://blog.example.com/posts/hello/",
		Visibility: "public",
	}
	srv.FailNextPush()
	if _, err := s.PostEntryToFediverse(ctx, site.ID, helloRef, in); err == nil ||
		!strings.Contains(err.Error(), "posted (") {
		t.Fatalf("first call = %v, want an error naming the post", err)
	}
	if len(f.Posts()) != 1 {
		t.Fatalf("posts = %d", len(f.Posts()))
	}
	// The post is known even though the entry has no link yet.
	st, err := s.GetEntryFediverse(ctx, site.ID, helloRef)
	if err != nil || st.State != "posted" || !st.LinkPending || st.Post == nil ||
		st.Post.ID != f.Posts()[0].ID {
		t.Fatalf("state after a failed write-back = %+v, %v", st, err)
	}
	// Saving the link again does not post again, whatever the text.
	post, err := s.PostEntryToFediverse(ctx, site.ID, helloRef, FediversePostInput{})
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Posts()) != 1 || post.ID != f.Posts()[0].ID {
		t.Fatalf("retry posted again: %d posts", len(f.Posts()))
	}
	if got := onServer(t, srv, "main", helloPath); !strings.Contains(got, "fediverse:") {
		t.Fatalf("link not written: %q", got)
	}
	if st, _ := s.GetEntryFediverse(ctx, site.ID, helloRef); st.LinkPending ||
		st.State != "posted" {
		t.Fatalf("state after saving the link = %+v", st)
	}
}

func TestFediverseRepostAfterTheLinkIsRemoved(t *testing.T) {
	srv, f, s, site, _ := fediverseOn(t)
	ctx := context.Background()
	in := FediversePostInput{
		Text:       "Hello https://blog.example.com/posts/hello/",
		Visibility: "public",
	}
	if _, err := s.PostEntryToFediverse(ctx, site.ID, helloRef, in); err != nil {
		t.Fatal(err)
	}
	// The user removes the link (and the post) and posts again with new text, within the server's idempotency window.
	f.DeletePost("s1")
	author, _ := s.siteAuthor(site.ID)
	if err := s.withSiteRepo(site.ID, "remove link", func(repo *gitsync.Repo, mainRev string, _ fs.FS) error {
		_, err := repo.CommitToMain(ctx, gitsync.Change{Base: mainRev, Files: map[string][]byte{helloPath: []byte(contentFiles[helloPath])}, Message: "remove the link", Author: author})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	post, err := s.PostEntryToFediverse(
		ctx,
		site.ID,
		helloRef,
		FediversePostInput{
			Text:       "New words https://blog.example.com/posts/hello/",
			Visibility: "public",
		},
	)
	if err != nil {
		t.Fatalf("posting again after removing the link: %v", err)
	}
	if ps := f.Posts(); len(ps) != 1 ||
		ps[0].Text != "New words https://blog.example.com/posts/hello/" ||
		post.ID != ps[0].ID {
		t.Fatalf("server posts = %+v, returned %+v", ps, post)
	}
	if got := onServer(t, srv, "main", helloPath); !strings.Contains(got, post.ID) {
		t.Fatalf("new link not written: %q", got)
	}
}

func TestFediversePostFromAnotherServerIsNotAskedAboutHere(t *testing.T) {
	srv, f, s, site, _ := fediverseOn(t)
	ctx := context.Background()
	post, err := s.PostEntryToFediverse(
		ctx,
		site.ID,
		helloRef,
		FediversePostInput{
			Text:       "Hello https://blog.example.com/posts/hello/",
			Visibility: "public",
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	f.AddReply(post.ID, "bob@other.example", "Bob", "<p>an unrelated post's reply</p>")
	// The site later moved to an account on another server: this entry's post is from the old one.
	linked := onServer(t, srv, "main", helloPath)
	moved := strings.Replace(
		linked,
		"instance: "+post.Instance,
		"instance: https://old.example.org",
		1,
	)
	if moved == linked {
		t.Fatalf("link not found in %q", linked)
	}
	author, _ := s.siteAuthor(site.ID)
	if err := s.withSiteRepo(site.ID, "move link", func(repo *gitsync.Repo, mainRev string, _ fs.FS) error {
		_, err := repo.CommitToMain(ctx, gitsync.Change{Base: mainRev, Files: map[string][]byte{helloPath: []byte(moved)}, Message: "older server", Author: author})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	st, err := s.GetEntryFediverse(ctx, site.ID, helloRef)
	if err != nil {
		t.Fatal(err)
	}
	if st.State != "posted" || st.Post == nil || !st.Elsewhere || st.Gone || len(st.Replies) != 0 ||
		st.Counts.Replies != 0 {
		t.Fatalf("a post from another server: %+v", st)
	}
}
