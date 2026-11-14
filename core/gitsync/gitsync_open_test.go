package gitsync_test

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/gitsync"
)

func opts(url string) gitsync.Options {
	return gitsync.Options{URL: url, Branch: "main", DraftPrefix: prefix, BlobLimit: 1 << 10}
}

func TestOpenReadsExistingClone(t *testing.T) {
	_, url := seed(t)
	dir := t.TempDir()
	if _, err := gitsync.Clone(context.Background(), dir, opts(url)); err != nil {
		t.Fatalf("Clone: %v", err)
	}

	r, err := gitsync.Open(dir, opts(url))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	got, err := r.ReadFile(mustRev(t)(r.MainRev()), "content/posts/post-1.md")
	if err != nil || !strings.Contains(string(got), "Body 1") {
		t.Fatalf("ReadFile after Open = %q, %v", got, err)
	}
}

func TestOpenThenFetchSeesOtherDevice(t *testing.T) {
	_, url := seed(t)
	dir := t.TempDir()
	if _, err := gitsync.Clone(context.Background(), dir, opts(url)); err != nil {
		t.Fatalf("Clone: %v", err)
	}
	other := device(t, url)
	want, err := other.CommitToMain(context.Background(), gitsync.Change{
		Base:    mustRev(t)(other.MainRev()),
		Files:   map[string][]byte{"content/posts/post-4.md": []byte("Body 4\n")},
		Message: "add post 4",
		Author:  who("other"),
	})
	if err != nil {
		t.Fatalf("CommitToMain: %v", err)
	}

	r, err := gitsync.Open(dir, opts(url))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if err := r.Fetch(context.Background()); err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if got := mustRev(t)(r.MainRev()); got != want {
		t.Fatalf("MainRev after Fetch = %s, want %s", got, want)
	}
}

func TestOpenErrors(t *testing.T) {
	_, url := seed(t)
	cloned := t.TempDir()
	if _, err := gitsync.Clone(context.Background(), cloned, opts(url)); err != nil {
		t.Fatalf("Clone: %v", err)
	}

	tests := []struct {
		name string
		dir  string
		opts gitsync.Options
		want error // sentinel err must match via errors.Is; nil = any error
	}{
		{"missing dir", filepath.Join(t.TempDir(), "nope"), opts(url), gitsync.ErrNotFound},
		{"empty dir, not a repo", t.TempDir(), opts(url), gitsync.ErrNotFound},
		{"remote URL mismatch", cloned, opts(url + "-other"), gitsync.ErrRemoteMismatch},
		{"missing Branch", cloned, gitsync.Options{URL: url, DraftPrefix: prefix}, nil},
	}
	sentinels := []error{gitsync.ErrNotFound, gitsync.ErrRemoteMismatch}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, err := gitsync.Open(tt.dir, tt.opts)
			if err == nil {
				t.Fatalf("Open = %v, want error", r)
			}
			for _, s := range sentinels {
				if got, want := errors.Is(err, s), s == tt.want; got != want {
					t.Fatalf("errors.Is(err, %v) = %v, want %v (err: %v)", s, got, want, err)
				}
			}
		})
	}
}
