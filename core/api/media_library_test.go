package api

import (
	"context"
	"strings"
	"testing"
)

func TestListMediaLocalInventory(t *testing.T) {
	pointer := "version https://git-lfs.github.com/spec/v1\noid sha256:" + strings.Repeat(
		"a",
		64,
	) + "\nsize 123456\n"
	s, site, _, _ := mediaSite(t, repoMediaYAML, map[string]string{
		".gitattributes":           "*.mp4 filter=lfs\n",
		"static/images/intro.mp4":  pointer,
		"static/images/empty.txt":  "",
		"static/images/remote.jpg": strings.Repeat("x", blobLimit+10),
		"private/secret.txt":       "outside media",
	})
	entry := open(t, s, site.ID, "posts", helloPath)
	upload := addImage(t, s, site.ID, entry, "draft.jpg")

	page, err := s.ListMedia(context.Background(), site.ID, MediaQuery{})
	if err != nil {
		t.Fatal(err)
	}
	items := make(map[string]MediaItem)
	for _, item := range page.Items {
		items[item.Path] = item
	}
	if len(items) != 4 {
		t.Fatalf("inventory = %+v", items)
	}
	video := items["static/images/intro.mp4"]
	if video.Kind != "video" || video.LFS != "pointer" || video.Size == nil ||
		*video.Size != 123456 {
		t.Fatalf("video = %+v", video)
	}
	if empty := items["static/images/empty.txt"]; empty.Size == nil || *empty.Size != 0 {
		t.Fatalf("empty file = %+v", empty)
	}
	if remote := items["static/images/remote.jpg"]; remote.Kind != "image" || remote.Size != nil {
		t.Fatalf("promised blob = %+v", remote)
	}
	if draft := items[upload.Path]; len(draft.Versions) != 1 ||
		draft.Versions[0].Draft != upload.Draft.Name {
		t.Fatalf("draft-only asset = %+v", draft)
	}
}

func TestListMediaUsage(t *testing.T) {
	s, site, _, _ := mediaSite(t, repoMediaYAML, map[string]string{
		helloPath:                    "+++\ntitle = 'Hello'\n+++\n![Mountain](/images/mountain.jpg)",
		"static/images/mountain.jpg": "mountain",
	})
	entry := open(t, s, site.ID, "posts", helloPath)
	body := "The new draft drops the image."
	save(t, s, site.ID, EntryEdit{Ref: entry.Ref, Base: entry.Base, Body: &body})
	page, err := s.ListMedia(context.Background(), site.ID, MediaQuery{})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 1 || len(page.Items[0].Usage) != 1 {
		t.Fatalf("inventory usage = %+v", page.Items)
	}
	if use := page.Items[0].Usage[0]; use.Entry != entry.Ref || use.Version.Draft != "" {
		t.Fatalf("expected the published reference, got %+v", use)
	}
}

func TestListMediaCursorScope(t *testing.T) {
	s, site, _, _ := mediaSite(t, repoMediaYAML, map[string]string{
		"static/images/a.jpg": "a",
		"static/images/b.jpg": "b",
	})
	ctx := context.Background()
	page, err := s.ListMedia(ctx, site.ID, MediaQuery{Limit: 1})
	if err != nil || len(page.Items) != 1 || page.Items[0].Path != "static/images/a.jpg" ||
		page.NextCursor == "" {
		t.Fatalf("first page = %+v, %v", page, err)
	}
	next, err := s.ListMedia(ctx, site.ID, MediaQuery{Limit: 1, Cursor: page.NextCursor})
	if err != nil || len(next.Items) != 1 || next.Items[0].Path != "static/images/b.jpg" ||
		next.NextCursor != "" {
		t.Fatalf("second page = %+v, %v", next, err)
	}
	if _, err := s.ListMedia(ctx, site.ID, MediaQuery{Kind: "image", Cursor: page.NextCursor}); err == nil {
		t.Fatal("accepted cursor from a different filter")
	}
}

func TestListMediaEscapedPathUsage(t *testing.T) {
	s, site, _, _ := mediaSite(t, repoMediaYAML, map[string]string{
		helloPath:               "+++\ntitle = 'Hello'\n+++\n![Photo](/images/a%20%23.jpg)",
		"static/images/a #.jpg": "a",
	})
	page, err := s.ListMedia(context.Background(), site.ID, MediaQuery{})
	if err != nil || len(page.Items) != 1 || page.Items[0].URL != "/images/a%20%23.jpg" ||
		len(page.Items[0].Usage) != 1 {
		t.Fatalf("inventory = %+v, %v", page, err)
	}
}
