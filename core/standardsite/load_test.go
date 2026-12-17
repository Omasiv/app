package standardsite

import (
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

func TestLoadSettingsMissingIsOff(t *testing.T) {
	_, found, err := LoadSettings(fstest.MapFS{})
	if err != nil || found {
		t.Fatalf("no file = found %t, %v; atproto is off", found, err)
	}
}

func TestLoadSettingsNamesAnInvalidFile(t *testing.T) {
	site := fstest.MapFS{SettingsFile: {Data: []byte("did: [unclosed\n")}}
	_, found, err := LoadSettings(site)
	if !found || err == nil || !strings.HasPrefix(err.Error(), SettingsFile+":") {
		t.Fatalf("invalid file = found %t, %v; the error must name the file", found, err)
	}
}

func TestDocumentFromEntryFields(t *testing.T) {
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	fields := map[string]any{
		"title":   "A title",
		"summary": "The summary",
		"date":    "2026-01-05",
		"tags":    []any{"go", "", "  swift  "},
		"bluesky": map[string]any{"uri": "at://did:plc:x/app.bsky.feed.post/1", "cid": "bafy"},
	}
	d := DocumentFromEntry("hello", fields, "# Hi\n\nBody **text**.\n", now, "bluesky")
	if d.Title != "A title" || d.Description != "The summary" || d.Slug != "hello" {
		t.Fatalf("document = %+v", d)
	}
	if !d.Published.Equal(time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC)) || !d.Updated.Equal(now) {
		t.Fatalf("dates: published %v, updated %v", d.Published, d.Updated)
	}
	if strings.Join(d.Tags, ",") != "go,swift" {
		t.Fatalf("tags = %v", d.Tags)
	}
	if d.Text != "Hi\n\nBody text." {
		t.Fatalf("text = %q", d.Text)
	}
	if d.BskyPost == nil || d.BskyPost.CID != "bafy" {
		t.Fatalf("bsky ref = %+v", d.BskyPost)
	}
}

func TestDocumentFromEntryFallsBackToSlugAndNow(t *testing.T) {
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	d := DocumentFromEntry("untitled", map[string]any{}, "", now, "")
	if d.Title != "untitled" || !d.Published.Equal(now) || d.BskyPost != nil {
		t.Fatalf("fallbacks = %+v", d)
	}
}
