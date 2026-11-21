package api

import (
	"context"
	"errors"
	"testing"
)

func TestSaveMediaMetadata(t *testing.T) {
	ctx := context.Background()
	s, site, _, _ := mediaSite(t, repoMediaYAML, map[string]string{"static/images/a.jpg": "image"})
	list := func() MediaItem {
		t.Helper()
		page, err := s.ListMedia(ctx, site.ID, MediaQuery{})
		if err != nil || len(page.Items) != 1 {
			t.Fatalf("list = %+v, %v", page, err)
		}
		return page.Items[0]
	}
	item := list()
	alt := ""
	edit := MediaMetadataEdit{
		ID:       item.ID,
		Base:     item.MetadataBase,
		Metadata: MediaMetadata{Alt: &alt, Focal: &MediaFocalPoint{X: 0.25, Y: 0.75}},
	}
	ref, err := s.SaveMediaMetadata(ctx, site.ID, edit)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SaveMediaMetadata(ctx, site.ID, edit); !errors.Is(err, ErrConflict) {
		t.Fatalf("stale edit = %v", err)
	}
	item = list()
	if item.Metadata.Alt == nil || *item.Metadata.Alt != "" || item.Metadata.Focal == nil ||
		item.Metadata.Focal.Y != 0.75 {
		t.Fatalf("metadata = %+v", item.Metadata)
	}
	if _, err := s.Publish(ctx, site.ID, ref, PublishOptions{}); err != nil {
		t.Fatal(err)
	}
	if item := list(); item.Metadata.Alt == nil || *item.Metadata.Alt != "" {
		t.Fatalf("published metadata = %+v", item.Metadata)
	}
}

func TestSaveMediaMetadataDraftOnly(t *testing.T) {
	ctx := context.Background()
	s, site, _, _ := mediaSite(t, repoMediaYAML, nil)
	entry := open(t, s, site.ID, "posts", helloPath)
	uploaded := addImage(t, s, site.ID, entry, "draft.jpg")
	page, err := s.ListMedia(ctx, site.ID, MediaQuery{})
	if err != nil || len(page.Items) != 1 {
		t.Fatalf("list = %+v, %v", page, err)
	}
	item := page.Items[0]
	alt := "Draft image"
	edit := MediaMetadataEdit{
		ID:       item.ID,
		Base:     item.MetadataBase,
		Owner:    item.MetadataOwner,
		Metadata: MediaMetadata{Alt: &alt},
	}
	if edit.Owner != uploaded.Draft.Name {
		t.Fatalf("owner = %q, want %q", edit.Owner, uploaded.Draft.Name)
	}
	revised, err := s.SaveMediaMetadata(ctx, site.ID, edit)
	if err != nil || revised.Name != edit.Owner || revised.Entry != entry.Ref {
		t.Fatalf("save = %+v, %v", revised, err)
	}
	if err := s.DiscardDraft(ctx, site.ID, revised); err != nil {
		t.Fatal(err)
	}
	page, err = s.ListMedia(ctx, site.ID, MediaQuery{})
	if err != nil || len(page.Items) != 0 {
		t.Fatalf("list after discard = %+v, %v", page, err)
	}
}
