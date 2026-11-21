package gitsync_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/internal/testgit"
)

func TestListRemote(t *testing.T) {
	s, url := seed(t)
	w := t.TempDir()
	cli(t, w, "clone", url, ".")
	cli(
		t,
		w,
		"push",
		"origin",
		"HEAD:refs/heads/next",
		"HEAD:refs/heads/cms/drafts/posts/x",
		"HEAD:refs/tags/v1",
	)

	got, err := gitsync.ListRemote(context.Background(), url, nil)
	if err != nil {
		t.Fatalf("ListRemote: %v", err)
	}
	want := gitsync.RemoteInfo{
		DefaultBranch: "main",
		Branches:      []string{"cms/drafts/posts/x", "main", "next"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ListRemote = %+v, want %+v", got, want)
	}

	// HEAD pointing at another branch is the default branch.
	cli(t, s.Dir("site"), "symbolic-ref", "HEAD", "refs/heads/next")
	got, err = gitsync.ListRemote(context.Background(), url, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got.DefaultBranch != "next" {
		t.Fatalf("DefaultBranch = %q, want next", got.DefaultBranch)
	}

	// HEAD pointing at a branch that does not exist gives no default branch.
	cli(t, s.Dir("site"), "symbolic-ref", "HEAD", "refs/heads/gone")
	got, err = gitsync.ListRemote(context.Background(), url, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got.DefaultBranch != "" || len(got.Branches) != 3 {
		t.Fatalf("ListRemote with an unborn HEAD = %+v", got)
	}
}

func TestListRemoteEmptyRepository(t *testing.T) {
	s := testgit.New(t)
	url := s.InitBare("empty")
	got, err := gitsync.ListRemote(context.Background(), url, nil)
	if err != nil {
		t.Fatalf("ListRemote of an empty repository: %v", err)
	}
	if got.DefaultBranch != "" || len(got.Branches) != 0 {
		t.Fatalf("ListRemote = %+v, want nothing", got)
	}
}

func TestListRemoteErrors(t *testing.T) {
	s, url := seed(t)
	ctx := context.Background()

	t.Run("missing repository", func(t *testing.T) {
		_, err := gitsync.ListRemote(ctx, s.URL("nope"), nil)
		if err == nil || errors.Is(err, gitsync.ErrAuth) {
			t.Fatalf("ListRemote = %v, want an error that is not ErrAuth", err)
		}
	})
	t.Run("not a url", func(t *testing.T) {
		for _, u := range []string{"not a url", "", "://x"} {
			if _, err := gitsync.ListRemote(ctx, u, nil); err == nil {
				t.Fatalf("ListRemote(%q) = nil error", u)
			}
		}
	})
	t.Run("cancelled", func(t *testing.T) {
		c, cancel := context.WithCancel(ctx)
		cancel()
		if _, err := gitsync.ListRemote(c, url, nil); !errors.Is(err, context.Canceled) {
			t.Fatalf("ListRemote = %v, want context.Canceled", err)
		}
	})

	s.RequireAuth(authUser, token1)
	for name, creds := range map[string]gitsync.CredentialsFunc{
		"no credentials": nil, "wrong password": fixed(authUser, "wrong-token"),
	} {
		t.Run(name, func(t *testing.T) {
			_, err := gitsync.ListRemote(ctx, url, creds)
			if !errors.Is(err, gitsync.ErrAuth) {
				t.Fatalf("ListRemote = %v, want ErrAuth", err)
			}
			noSecret(t, "ListRemote", err)
		})
	}
	t.Run("right credentials", func(t *testing.T) {
		got, err := gitsync.ListRemote(ctx, url, fixed(authUser, token1))
		if err != nil || got.DefaultBranch != "main" {
			t.Fatalf("ListRemote = %+v, %v", got, err)
		}
	})
	t.Run("credentials func fails", func(t *testing.T) {
		locked := errors.New("keychain locked")
		before := s.Requests()
		_, err := gitsync.ListRemote(ctx, url, func(context.Context) (gitsync.Credential, error) {
			return gitsync.Credential{}, locked
		})
		if !errors.Is(err, locked) || errors.Is(err, gitsync.ErrAuth) {
			t.Fatalf("ListRemote = %v, want the credentials func's error", err)
		}
		if s.Requests() != before {
			t.Fatal("a request was made after the credentials func failed")
		}
	})
}

func TestMissingRepositoryIsErrRepoNotFound(t *testing.T) {
	srv := testgit.New(t)
	srv.InitBare("site")
	ctx := context.Background()
	_, err := gitsync.ListRemote(ctx, srv.URL("nope"), nil)
	if !errors.Is(err, gitsync.ErrRepoNotFound) || errors.Is(err, gitsync.ErrAuth) {
		t.Errorf("ListRemote of a missing repository = %v, want ErrRepoNotFound", err)
	}
	_, err = gitsync.Clone(
		ctx,
		t.TempDir(),
		gitsync.Options{URL: srv.URL("nope"), Branch: "main", DraftPrefix: "pressroom"},
	)
	if !errors.Is(err, gitsync.ErrRepoNotFound) {
		t.Errorf("Clone of a missing repository = %v, want ErrRepoNotFound", err)
	}
}
