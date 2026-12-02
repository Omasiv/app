package api

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResetLocalDataForgetsAccountsAndMarksTheFolder(t *testing.T) {
	store := newFakeStore()
	dir := filepath.Join(t.TempDir(), "omasiv")
	s := newServiceWith(t, dir, store)
	if _, err := s.AddAccount(
		AddAccountRequest{Host: "https://github.com/me/blog.git", Token: "test-token-1"},
	); err != nil {
		t.Fatalf("AddAccount: %v", err)
	}
	if store.len() != 1 {
		t.Fatalf("stored secrets = %d, want 1", store.len())
	}

	if err := s.ResetLocalData(); err != nil {
		t.Fatalf("ResetLocalData: %v", err)
	}
	if got := mustAccounts(t, s); len(got) != 0 {
		t.Fatalf("accounts after reset = %+v", got)
	}
	if store.len() != 0 {
		t.Fatalf("stored secrets after reset = %d, want 0", store.len())
	}
	if _, err := os.Stat(filepath.Join(dir, resetMarker)); err != nil {
		t.Fatalf("reset marker: %v", err)
	}

	// The next launch deletes the folder before anything opens it; a second run has nothing to do.
	if err := ApplyPendingReset(dir); err != nil {
		t.Fatalf("ApplyPendingReset: %v", err)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("data folder still there: %v", err)
	}
	if err := ApplyPendingReset(dir); err != nil {
		t.Fatalf("second ApplyPendingReset: %v", err)
	}
}

func TestApplyPendingResetKeepsTheFolderWithoutAMarker(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "keep.json"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := ApplyPendingReset(dir); err != nil {
		t.Fatalf("ApplyPendingReset: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "keep.json")); err != nil {
		t.Fatalf("folder was removed without a marker: %v", err)
	}
}
