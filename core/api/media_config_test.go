package api

import (
	"context"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/schema"
)

func TestSaveMediaConfig(t *testing.T) {
	srv, _, s, site := contentSite(t)
	ctx := context.Background()
	sc, err := s.GetSchema(site.ID)
	if err != nil {
		t.Fatal(err)
	}
	// Saving what is there commits nothing.
	if _, err := s.SaveMediaConfig(ctx, site.ID, MediaConfigEdit{Seen: sc.Media, Media: sc.Media}); err != nil {
		t.Fatal(err)
	}
	if onServer(t, srv, "main", "pressroom.yml") != contentConfig {
		t.Fatal("an unchanged save rewrote pressroom.yml")
	}
	// Two targets: a repository folder and a bucket. The collections block is untouched.
	two := []schema.Media{
		{
			Name:     "images",
			Input:    "static/images",
			Output:   "/images",
			Storage:  schema.StorageRepo,
			MaxWidth: 1600,
		},
		{
			Name:    "photos",
			Storage: schema.StorageS3,
			S3: &schema.S3Config{
				Bucket:    "photos",
				PublicURL: "https://cdn.example.com",
				Prefix:    "{year}/{month}",
			},
		},
	}
	got, err := s.SaveMediaConfig(ctx, site.ID, MediaConfigEdit{Seen: sc.Media, Media: two})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Media) != 2 || got.Media[1].S3 == nil || got.Media[1].S3.Bucket != "photos" ||
		got.Media[0].MaxWidth != 1600 {
		t.Fatalf("media = %+v", got.Media)
	}
	pushHeld(t, s, site.ID)
	file := onServer(t, srv, "main", "pressroom.yml")
	if !strings.Contains(file, "collections:") || !strings.Contains(file, "bucket: photos") ||
		!strings.Contains(file, "name: images") {
		t.Fatalf("pressroom.yml:\n%s", file)
	}
	// An old view is stale.
	if _, err := s.SaveMediaConfig(ctx, site.ID, MediaConfigEdit{Seen: sc.Media, Media: two}); err == nil {
		t.Fatal("stale save accepted")
	} else {
		wantConflict(t, err, ConflictStale)
	}
	// Invalid input never reaches git; two targets cannot share a name.
	dup := []schema.Media{two[0], two[0]}
	if _, err := s.SaveMediaConfig(ctx, site.ID, MediaConfigEdit{Seen: got.Media, Media: dup}); err == nil ||
		!strings.Contains(err.Error(), "named") {
		t.Fatalf("duplicate names: %v", err)
	}
	// Removing every target removes the key.
	none, err := s.SaveMediaConfig(ctx, site.ID, MediaConfigEdit{Seen: got.Media, Media: nil})
	if err != nil {
		t.Fatal(err)
	}
	pushHeld(t, s, site.ID)
	if strings.Contains(onServer(t, srv, "main", "pressroom.yml"), "media:") {
		t.Fatalf("media key left behind; schema media = %+v", none.Media)
	}
}
