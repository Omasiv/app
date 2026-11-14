package api

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// GetSchema and SaveDraft are not built yet: they must say so, not fake success.
func TestUnbuiltMethodsReportNotImplemented(t *testing.T) {
	_, url := seed(t)
	s := newService(t, t.TempDir())
	ctx := context.Background()
	site, err := s.AddSite(ctx, url, "main")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetSchema(site.ID); !errors.Is(err, ErrNotImplemented) {
		t.Errorf("GetSchema: want ErrNotImplemented, got %v", err)
	}
	if _, err := s.GetSchema("missing"); !errors.Is(err, ErrNotFound) {
		t.Errorf("GetSchema(missing): want ErrNotFound, got %v", err)
	}
	if _, err := s.SaveDraft(ctx, site.ID, Entry{}); !errors.Is(err, ErrNotImplemented) {
		t.Errorf("SaveDraft: want ErrNotImplemented, got %v", err)
	}
	if _, err := s.SaveDraft(ctx, "missing", Entry{}); !errors.Is(err, ErrNotFound) {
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
		_, err := s.AddSite(context.Background(), u, "main")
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
