package main

import (
	"path/filepath"
	"testing"
)

func TestResolveDataDir_flagWins(t *testing.T) {
	if got := resolveDataDir("/custom/dir"); got != "/custom/dir" {
		t.Errorf("resolveDataDir = %q, want the flag value", got)
	}
}

func TestResolveDataDir_defaultsToTheAppDirectory(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	t.Setenv("AppData", t.TempDir())
	got := resolveDataDir("")
	if got == "" || filepath.Base(got) != appDataDirName {
		t.Errorf("resolveDataDir(\"\") = %q, want a path ending in %q", got, appDataDirName)
	}
}
