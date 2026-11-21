package api

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSaveDraftUnknownSite(t *testing.T) {
	s := newService(t, t.TempDir())
	if _, err := s.SaveDraft(context.Background(), "missing", EntryEdit{}); !errors.Is(
		err,
		ErrNotFound,
	) {
		t.Errorf("SaveDraft(missing): want ErrNotFound, got %v", err)
	}
}

func TestAddSiteRejectsCredentialsInURL(t *testing.T) {
	const secret = "s3cr3t-token"
	urls := []string{
		"https://" + secret + "@github.com/example/blog.git",
		"https://user:" + secret + "@github.com/example/blog.git",
		"ssh://git:" + secret + "@github.com/example/blog.git",
	}
	dir := t.TempDir()
	s := newService(t, dir)
	for _, u := range urls {
		_, err := s.AddSite(context.Background(), u, "main", "", "")
		if !errors.Is(err, ErrCredentialsInURL) {
			t.Errorf("AddSite(%q): want ErrCredentialsInURL, got %v", u, err)
		}
		if err != nil && strings.Contains(err.Error(), secret) {
			t.Errorf("error leaks the secret: %v", err)
		}
	}
	if sites, _ := s.ListSites(); len(sites) != 0 {
		t.Errorf("sites = %v, want none", sites)
	}
	// Nothing may reach the disk: no site list, no clone folder.
	if _, err := os.Stat(filepath.Join(dir, sitesFile)); !os.IsNotExist(err) {
		t.Errorf("site list written: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "sites")); !os.IsNotExist(err) {
		t.Errorf("clone folder created: %v", err)
	}
}
