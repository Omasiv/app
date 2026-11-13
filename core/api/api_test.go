package api

import (
	"context"
	"testing"
)

func TestAddSiteThenSchema(t *testing.T) {
	s := New()
	site, err := s.AddSite(context.Background(), "https://github.com/example/site.git", "main")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetSchema(site.ID); err != nil {
		t.Fatalf("GetSchema: %v", err)
	}
	if _, err := s.GetSchema("missing"); err != ErrNotFound {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}
