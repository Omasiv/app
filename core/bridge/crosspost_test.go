package bridge

import (
	"testing"

	"github.com/Omasiv/app/core/wire"
)

func TestCrossPostPreviewsReadTheDraft(t *testing.T) {
	dir, _, _, _ := bskySite(t)
	saved := savedOf(t, NewEntry(dir, "main", "omasiv", "", "", "posts", "fresh", `{"title":"Fresh one"}`, "New text.\n",
		writeName, writeEmail))
	var got []wire.CrossPostPreview
	mustValue(t, CrossPostPreviews(dir, "main", "omasiv", "", "", saved.Draft, "posts", saved.Path), &got)
	if len(got) != 1 || got[0].Dest != "bluesky" || got[0].Mode != "explicit" ||
		got[0].Text != "Fresh one https://example.com/blog/fresh/" || got[0].Limit != 300 || got[0].Posted != "" {
		t.Fatalf("previews = %+v", got)
	}
	if got[0].Count != len([]rune(got[0].Text)) || got[0].Warnings == nil {
		t.Fatalf("count %d, warnings %v", got[0].Count, got[0].Warnings)
	}
	// The published entry reads the same without a draft.
	mustValue(t, CrossPostPreviews(dir, "main", "omasiv", "", "", "", "posts", "content/posts/hello.md"), &got)
	if len(got) != 1 || got[0].Text != "Hello https://example.com/blog/hello/" {
		t.Fatalf("published previews = %+v", got)
	}
	if r := CrossPostPreviews(dir, "main", "omasiv", "", "", "", "posts", saved.Path); r.Code != "notFound" {
		t.Fatalf("a draft-only entry read from the publish branch: code %q", r.Code)
	}
}

func TestCrossPostCountCountsLinksAsTheServiceDoes(t *testing.T) {
	text := "Hi https://example.com/a/very/long/path/that/is/long"
	var c wire.CrossPostCount
	mustValue(t, CrossPostCount("fediverse", text), &c)
	if c.Count != 3+23 || c.Limit != 500 {
		t.Fatalf("fediverse: %+v", c)
	}
	mustValue(t, CrossPostCount("bluesky", text), &c)
	if c.Count != len(text) || c.Limit != 300 {
		t.Fatalf("bluesky: %+v", c)
	}
	if r := CrossPostCount("devto", text); r.Code != "invalid" {
		t.Fatalf("devto: code %q", r.Code)
	}
}
