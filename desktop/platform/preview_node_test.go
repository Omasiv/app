package platform

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func fakeNode(t *testing.T, bin string) {
	t.Helper()
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "node"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestNodeBinFollowsTheSitesPin(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("version managers' folders are for macOS and Linux")
	}
	home, site := t.TempDir(), t.TempDir()
	nvm := func(v string) string { return filepath.Join(home, ".nvm", "versions", "node", "v"+v, "bin") }
	for _, v := range []string{"20.11.0", "22.13.1", "22.23.4", "24.4.1"} {
		fakeNode(t, nvm(v))
	}
	fnm := filepath.Join(
		home,
		".local",
		"share",
		"fnm",
		"node-versions",
		"v22.23.3",
		"installation",
		"bin",
	)
	fakeNode(t, fnm)

	if got := nodeBin(site, home); got != "" {
		t.Fatalf("no pin and no nvm default = %q, want the PATH left alone", got)
	}
	for pin, want := range map[string]string{
		"22.23.3\n": fnm,            // exact, from fnm
		"v22.13.1":  nvm("22.13.1"), // exact, with a v
		"22":        nvm("22.23.4"), // newest 22
		"22.20.0":   nvm("22.23.4"), // not installed: the newest 22
		"18":        "",             // nothing fits
		"lts/iron":  "",             // an alias isn't a version
	} {
		if err := os.WriteFile(filepath.Join(site, ".node-version"), []byte(pin), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := nodeBin(site, home); got != want {
			t.Errorf("pin %q = %q, want %q", pin, got, want)
		}
	}
	_ = os.Remove(filepath.Join(site, ".node-version"))
	if err := os.MkdirAll(filepath.Join(home, ".nvm", "alias"), 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(home, ".nvm", "alias", "default"), []byte("24\n"), 0o644)
	if got := nodeBin(site, home); got != nvm("24.4.1") {
		t.Errorf("nvm default = %q", got)
	}
}
