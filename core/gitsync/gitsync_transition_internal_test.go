package gitsync

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/webxsid/pressroom/core/internal/testgit"
)

func transitionAuthor() Author {
	return Author{Name: "test", Email: "test@example.com", When: time.Unix(1_800_000_000, 0)}
}

func transitionAdd(t *testing.T, r *Repo, path, body string) {
	t.Helper()
	base, err := r.MainRev()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.CommitToMain(context.Background(), Change{Base: base, Files: map[string][]byte{path: []byte(body)}, Message: "edit " + path, Author: transitionAuthor()}); err != nil {
		t.Fatal(err)
	}
}

func transitionSite(t *testing.T, files map[string][]byte) (*testgit.Server, string, Options) {
	t.Helper()
	s := testgit.New(t)
	url := s.InitBare("site")
	localOpts := Options{Branch: "main", DraftPrefix: "cms", HoldMain: true}
	r, err := Init(t.TempDir(), localOpts, files, "Start", transitionAuthor())
	if err != nil {
		t.Fatal(err)
	}
	if err := r.AttachRemote(context.Background(), url, "main", nil, "Attach", transitionAuthor()); err != nil {
		t.Fatal(err)
	}
	return s, url, Options{
		URL:         url,
		Branch:      "main",
		DraftPrefix: "cms",
		HoldMain:    true,
		BlobLimit:   1,
	}
}

func TestResolveMainFilesRecoversAfterInterruptedRefPromotion(t *testing.T) {
	_, _, opts := transitionSite(
		t,
		map[string][]byte{"notes/shared.md": []byte("base"), "README.md": []byte("readme")},
	)
	opts.BlobLimit = 1 << 20 // Conflict resolution needs all compared blobs locally present.
	leftDir, rightDir := t.TempDir(), t.TempDir()
	left, err := Clone(context.Background(), leftDir, opts)
	if err != nil {
		t.Fatal(err)
	}
	right, err := Clone(context.Background(), rightDir, opts)
	if err != nil {
		t.Fatal(err)
	}
	transitionAdd(t, left, "notes/shared.md", "local")
	transitionAdd(t, right, "notes/shared.md", "remote")
	if _, err := right.PushMain(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if err := left.Fetch(context.Background()); err != nil {
		t.Fatal(err)
	}
	local, _ := left.MainRev()
	remote, _ := left.RemoteMainRev()
	failOnce := true
	left.transitionHook = func(stage string) error {
		if stage == "resolve:local" && failOnce {
			failOnce = false
			return errors.New("injected interruption")
		}
		return nil
	}
	resolveErr := left.ResolveMainFiles(
		local,
		remote,
		map[string]string{"notes/shared.md": "local"},
	)
	if resolveErr == nil {
		t.Fatal("injected interruption was not observed")
	}
	journal, _, journalErr := left.readTransition()
	if journalErr != nil || journal.Kind != "resolve" {
		t.Fatalf("pending resolution journal = %+v, %v", journal, journalErr)
	}
	left.transitionHook = nil
	reopened, err := Open(leftDir, opts)
	if err != nil {
		t.Fatalf("Open recovery: %v", err)
	}
	rev, err := reopened.MainRev()
	if err != nil {
		t.Fatal(err)
	}
	got, err := reopened.ReadFile(rev, "notes/shared.md")
	if err != nil || string(got) != "local" {
		t.Fatalf("effective resolved file = %q, %v", got, err)
	}
	if _, err := reopened.PushMain(context.Background(), nil); err != nil {
		t.Fatalf("sync after recovery: %v", err)
	}
}

func TestDetachRemoteRecoversPersistedSettingsAndHeldTree(t *testing.T) {
	_, url, opts := transitionSite(
		t,
		map[string][]byte{
			"README.md":        []byte("readme"),
			"static/large.bin": []byte(strings.Repeat("x", 4096)),
		},
	)
	dir := t.TempDir()
	r, err := Clone(context.Background(), dir, opts)
	if err != nil {
		t.Fatal(err)
	}
	transitionAdd(t, r, "notes/held.md", "held")
	failOnce := true
	r.transitionHook = func(stage string) error {
		if stage == "detach:remove-local" && failOnce {
			failOnce = false
			return errors.New("injected interruption")
		}
		return nil
	}
	if err := r.DetachRemote(context.Background()); err == nil {
		t.Fatal("injected interruption was not observed")
	}
	r.transitionHook = nil
	reopened, err := Open(
		dir,
		opts,
	) // linked config still names origin; journal rolls forward first.
	if err != nil {
		t.Fatalf("Open recovery with old config: %v", err)
	}
	if reopened.HasRemote() {
		t.Fatal("recovered repository still has a remote")
	}
	if !reopened.DetachPending() {
		t.Fatal("recovered detach lost its config reconciliation marker")
	}
	rev, err := reopened.MainRev()
	if err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{"notes/held.md": "held", "static/large.bin": strings.Repeat("x", 4096)} {
		got, err := reopened.ReadFile(rev, path)
		if err != nil || string(got) != want {
			t.Fatalf("recovered %s = %q, %v", path, got, err)
		}
	}
	if err := reopened.CompleteDetach(); err != nil {
		t.Fatal(err)
	}
	if err := reopened.AttachRemote(context.Background(), url, "main", nil, "Reattach", transitionAuthor()); err != nil {
		t.Fatalf("sync after detach recovery: %v", err)
	}
}
