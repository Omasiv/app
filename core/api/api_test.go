package api

import (
	"context"
	"errors"
	"testing"
)

func TestAddSiteThenSchema(t *testing.T) {
	_, url := seed(t)
	s := newService(t, t.TempDir())
	site, err := s.AddSite(context.Background(), url, "main")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetSchema(site.ID); err != nil {
		t.Fatalf("GetSchema: %v", err)
	}
	if _, err := s.GetSchema("missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}
