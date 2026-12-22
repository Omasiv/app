package bridge

import (
	"testing"

	"github.com/Omasiv/app/core/wire"
)

func TestPostTemplatePreviewFillsTheTemplate(t *testing.T) {
	dir := mediaSite(t)
	var got wire.PostTemplatePreview
	mustValue(t, PostTemplatePreview(dir, "main", "omasiv", "", "", "bluesky", "posts", "{title} {url}",
		"https://example.com", "/p/{slug}/"), &got)
	if !got.HasEntry || got.Limit == 0 || got.Text == "" || got.Fields == nil {
		t.Fatalf("preview = %+v", got)
	}
	if r := PostTemplatePreview(dir, "main", "omasiv", "", "", "bluesky", "posts", "{nope}", "", ""); r.Code != "invalid" {
		t.Fatalf("an unknown token: code %q", r.Code)
	}
}
