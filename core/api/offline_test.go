package api

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"syscall"
	"testing"

	"github.com/webxsid/pressroom/core/gitsync"
)

func TestIsNetworkError(t *testing.T) {
	_, dialErr := net.Dial("tcp", "127.0.0.1:1")
	if dialErr == nil {
		t.Skip("something listens on port 1")
	}
	for name, err := range map[string]error{
		"a refused connection":      dialErr,
		"wrapped like gitsync does": fmt.Errorf("gitsync: fetch: %w", dialErr),
		"a DNS failure":             &net.DNSError{Err: "no such host", Name: "git.example.test", IsNotFound: true},
		"unreachable":               fmt.Errorf("connect: %w", syscall.ENETUNREACH),
		"a timeout":                 fmt.Errorf("fetch: %w", context.DeadlineExceeded),
		"flattened to text":         errors.New(`gitsync: connect: Get "https://github.com/x/y.git/info/refs": dial tcp: lookup github.com: no such host`),
	} {
		if !isNetworkError(err) {
			t.Errorf("%s is not seen as a network error: %v", name, err)
		}
	}
	for name, err := range map[string]error{
		"nil":            nil,
		"a cancellation": context.Canceled,
		"an auth error":  fmt.Errorf("%w: bad token", gitsync.ErrAuth),
		"a conflict":     &gitsync.ConflictError{Kind: gitsync.ConflictStale, Msg: "moved"},
		"something else": errors.New("repository is busy"),
	} {
		if isNetworkError(err) {
			t.Errorf("%s is seen as a network error", name)
		}
	}
}

func TestRemoteErrTagsOfflineAndKeepsTheCause(t *testing.T) {
	_, dialErr := net.Dial("tcp", "127.0.0.1:1")
	err := authErr(fmt.Errorf("api: sync: %w", dialErr))
	if !errors.Is(err, ErrOffline) || !strings.HasSuffix(err.Error(), "[offline]") ||
		!strings.Contains(err.Error(), "refused") {
		t.Fatalf("err = %v", err)
	}
	var ne net.Error
	if !errors.As(err, &ne) {
		t.Error("the cause was lost")
	}
	if again := authErr(err); again != err {
		t.Error("tagging twice wrapped it again")
	}
	if errors.Is(authErr(errors.New("nope")), ErrOffline) {
		t.Error("an ordinary error was tagged")
	}
}

func TestSyncOfflineIsErrOfflineAndKeepsLocalWork(t *testing.T) {
	srv, _, s, site := contentSite(t)
	e := open(t, s, site.ID, "posts", "content/posts/crlf.md")
	save(
		t,
		s,
		site.ID,
		EntryEdit{Ref: e.Ref, Base: e.Base, Fields: map[string]any{"title": "Offline edit"}},
	)
	srv.Stop()
	_, err := s.Sync(context.Background(), site.ID)
	if !errors.Is(err, ErrOffline) {
		t.Fatalf("sync offline = %v", err)
	}
	// Editing goes on: opening and saving need no connection.
	again := open(t, s, site.ID, "posts", e.Ref.Path)
	if again.Source != "draft" || again.Fields["title"] != "Offline edit" {
		t.Fatalf("entry offline = %+v", again)
	}
	save(
		t,
		s,
		site.ID,
		EntryEdit{
			Ref:    again.Ref,
			Base:   again.Base,
			Fields: map[string]any{"title": "Still offline"},
		},
	)
	srv.Restart()
	res, err := s.Sync(context.Background(), site.ID)
	if err != nil || len(res.Pushed) != 1 || len(res.Blocked) != 0 {
		t.Fatalf("sync back online = %+v, %v", res, err)
	}
	if got := onServer(t, srv, draftBranch("posts/crlf"), e.Ref.Path); !strings.Contains(
		got,
		"Still offline",
	) {
		t.Fatalf("host has %q", got)
	}
}
