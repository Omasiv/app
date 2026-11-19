package api

import (
	"context"
	"os/exec"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/internal/testgit"
)

func commitSubject(t *testing.T, srv *testgit.Server, rev string) string {
	t.Helper()
	cmd := exec.Command("git", "log", "-1", "--format=%B", rev)
	cmd.Dir = srv.Dir("site")
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(out))
}

func TestPublishUsesTheGivenMessage(t *testing.T) {
	srv, _, s, site := contentSite(t)
	d := editHello(t, s, site.ID, "Published")
	if _, err := s.Publish(context.Background(), site.ID, d, PublishOptions{Message: "  Fix the title\n\nIt was wrong.  "}); err != nil {
		t.Fatal(err)
	}
	if got := commitSubject(t, srv, "main"); got != "Fix the title\n\nIt was wrong." {
		t.Fatalf("message = %q", got)
	}
}

func TestPublishDefaultMessageNamesTheEntry(t *testing.T) {
	srv, _, s, site := contentSite(t)
	d := editHello(t, s, site.ID, "Published")
	ch, err := s.GetDraftChanges(context.Background(), site.ID, d)
	if err != nil {
		t.Fatal(err)
	}
	if ch.Message != "Publish "+helloPath {
		t.Fatalf("suggested message = %q", ch.Message)
	}
	if _, err := s.Publish(context.Background(), site.ID, d, PublishOptions{Message: "   "}); err != nil {
		t.Fatal(err)
	}
	if got := commitSubject(t, srv, "main"); got != ch.Message {
		t.Fatalf("message = %q, want the suggestion %q", got, ch.Message)
	}
}

func TestDefaultPublishMessage(t *testing.T) {
	for _, c := range []struct {
		n    int
		want string
	}{{1, "Publish a.md"}, {2, "Publish a.md and 1 other file"}, {4, "Publish a.md and 3 other files"}} {
		if got := defaultPublishMessage("a.md", c.n); got != c.want {
			t.Errorf("n=%d: %q, want %q", c.n, got, c.want)
		}
	}
}
