package api

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestSitesRoundTrip(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "not-yet-created")
	when := time.Date(2026, 11, 14, 9, 30, 0, 0, time.UTC)
	in := map[string]SiteSummary{
		"b": {
			ID:       "b",
			Name:     "Blog",
			Host:     "github",
			RepoURL:  "https://example.com/b.git",
			Branch:   "main",
			LastSync: when,
		},
		"a": {
			ID:      "a",
			Name:    "Docs",
			Host:    "gitlab",
			RepoURL: "https://example.com/a.git",
			Branch:  "trunk",
		},
	}
	if err := saveSites(dir, in); err != nil {
		t.Fatalf("saveSites: %v", err)
	}
	out, err := loadSites(dir)
	if err != nil {
		t.Fatalf("loadSites: %v", err)
	}
	if len(out) != 2 || !reflect.DeepEqual(out["a"], in["a"]) || !out["b"].LastSync.Equal(when) ||
		out["b"].RepoURL != in["b"].RepoURL {
		t.Fatalf("round trip = %+v, want %+v", out, in)
	}

	b, _ := os.ReadFile(filepath.Join(dir, sitesFile))
	if strings.Index(string(b), `"id": "a"`) > strings.Index(string(b), `"id": "b"`) {
		t.Fatalf("sites not sorted by ID:\n%s", b)
	}
	if left, _ := filepath.Glob(filepath.Join(dir, "*.tmp")); len(left) != 0 {
		t.Fatalf("temp files left behind: %v", left)
	}
}

func TestLoadSitesMissingFileIsEmpty(t *testing.T) {
	out, err := loadSites(t.TempDir())
	if err != nil || len(out) != 0 {
		t.Fatalf("loadSites on empty dir = %v, %v; want empty, nil", out, err)
	}
}

func TestLoadSitesRejectsBadFiles(t *testing.T) {
	tests := []struct{ name, body string }{
		{"not JSON", "{oops"},
		{"newer version", `{"version": 99, "sites": []}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			os.WriteFile(filepath.Join(dir, sitesFile), []byte(tt.body), 0o600)
			if _, err := loadSites(dir); err == nil {
				t.Fatal("loadSites: want error, got nil")
			}
		})
	}
}

func TestSaveSitesReplacesOldList(t *testing.T) {
	dir := t.TempDir()
	saveSites(dir, map[string]SiteSummary{"a": {ID: "a"}, "b": {ID: "b"}})
	if err := saveSites(dir, map[string]SiteSummary{"b": {ID: "b"}}); err != nil {
		t.Fatalf("saveSites: %v", err)
	}
	out, _ := loadSites(dir)
	if _, ok := out["a"]; ok || len(out) != 1 {
		t.Fatalf("after replace = %+v, want only b", out)
	}
}
