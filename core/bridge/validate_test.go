package bridge

import (
	"testing"
	"testing/fstest"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/wire"
)

const validateBridgeConfig = `version: 1
collections:
  - name: posts
    path: content/posts
    filename: "{slug}.md"
    fields:
      - {name: title, type: string, required: true}
      - {name: slug, type: string, unique: true}
`

func TestValidateEntryOverTheBridge(t *testing.T) {
	srv := testgit.New(t)
	url := readSite(t, srv, fstest.MapFS{
		"omasiv.yml":             {Data: []byte(validateBridgeConfig)},
		"content/posts/hello.md": {Data: []byte("---\ntitle: Hello\nslug: hello\n---\nText.\n")},
	})
	dir := cloneFor(t, url)

	var issues []wire.ValidationIssue
	mustValue(t, ValidateEntry(dir, "main", "omasiv", "", "", "posts", "content/posts/new.md", `{"title":"","slug":"hello"}`), &issues)
	if len(issues) != 2 || issues[0].Rule != "required" || issues[1].Rule != "unique" || issues[1].Message != "Slug is already used by content/posts/hello.md" {
		t.Fatalf("issues = %+v", issues)
	}

	var none []wire.ValidationIssue
	mustValue(t, ValidateEntry(dir, "main", "omasiv", "", "", "posts", "content/posts/hello.md", `{"title":"Hello","slug":"hello"}`), &none)
	if none == nil || len(none) != 0 {
		t.Fatalf("a clean entry: issues = %#v, want an empty list", none)
	}
}
