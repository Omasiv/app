package gitsync_test

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"reflect"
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
