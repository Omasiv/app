package gitsync_test

import (
	"errors"
	"fmt"
	"io/fs"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/gitsync"
)

// snapshotTree lists every path under dir with its size and modification time.
func snapshotTree(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		out[p] = info.ModTime().String() + "/" + fmt.Sprint(info.Size())
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestReadFileAtMainReturnsHeldCommit(t *testing.T) {
	_, url := seed(t)
	dir := t.TempDir()
	a := heldDevice(t, url, dir)

	got, err := gitsync.ReadFileAtMain(dir, "main", heldPath)
	if err != nil || string(got) == "held\n" {
		t.Fatalf("before the held commit = %q, %v", got, err)
	}
	commitMain(t, a, heldPath, "held\n", "fix typo")

	got, err = gitsync.ReadFileAtMain(dir, "main", heldPath)
	if err != nil || string(got) != "held\n" {
		t.Fatalf("ReadFileAtMain = %q, %v; want the held content", got, err)
	}
}

func TestReadFileAtMainNeedsBothHeldRefs(t *testing.T) {
	_, url := seed(t)
	dir := t.TempDir()
	a := heldDevice(t, url, dir)
	tracking, err := gitsync.ReadFileAtMain(dir, "main", heldPath)
	if err != nil {
		t.Fatal(err)
	}
	commitMain(t, a, heldPath, "held\n", "fix typo")

	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return string(out)
	}
	var synced string
	for _, line := range strings.Split(git("for-each-ref", "--format=%(refname)"), "\n") {
		if strings.HasSuffix(line, "/main/synced") {
			synced = line
		}
	}
	if synced == "" {
		t.Fatal("no synced ref found")
	}

	got, err := gitsync.ReadFileAtMain(dir, "main", heldPath)
	if err != nil || string(got) != "held\n" {
		t.Fatalf("both refs: %q, %v; want the held content", got, err)
	}
	git("update-ref", "-d", synced)
	got, err = gitsync.ReadFileAtMain(dir, "main", heldPath)
	if err != nil || string(got) != string(tracking) {
		t.Fatalf("local ref only: %q, %v; want the tracking content %q", got, err, tracking)
	}
}

func TestReadFileAtMainWritesNothing(t *testing.T) {
	_, url := seed(t)
	dir := t.TempDir()
	a := heldDevice(t, url, dir)
	commitMain(t, a, heldPath, "held\n", "fix typo")

	before := snapshotTree(t, dir)
	if _, err := gitsync.ReadFileAtMain(dir, "main", heldPath); err != nil {
		t.Fatal(err)
	}
	if _, err := gitsync.ReadFileAtMain(dir, "main", "nope.md"); !errors.Is(
		err,
		gitsync.ErrNotFound,
	) {
		t.Fatalf("missing file err = %v", err)
	}
	if after := snapshotTree(t, dir); !reflect.DeepEqual(before, after) {
		t.Fatal("ReadFileAtMain changed the clone")
	}
}

func TestReadFileAtMainNoRepo(t *testing.T) {
	_, err := gitsync.ReadFileAtMain(filepath.Join(t.TempDir(), "none"), "main", "a")
	if !errors.Is(err, gitsync.ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}
