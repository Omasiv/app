package bridge

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/wire"
)

func TestPublishIsRefusedWhenTheDraftBreaksARuleAndOriginIsUnchanged(t *testing.T) {
	srv := testgit.New(t)
	url := readSite(t, srv, fstest.MapFS{
		"omasiv.yml":             {Data: []byte(validateBridgeConfig)},
		"content/posts/hello.md": {Data: []byte("---\ntitle: Hello\nslug: hello\n---\nText.\n")},
	})
	dir := cloneFor(t, url)
	base := entryOf(t, dir, "content/posts/hello.md").Base
	s := savedOf(t, SaveEntry(dir, "main", "omasiv", "", "", "posts", "content/posts/hello.md", base,
		`{"title":"","slug":"hello"}`, "", "Text.\n", true, writeName, writeEmail))

	r := Publish(dir, "main", "omasiv", "", "", "", "", s.Draft, "Edit hello", "", "", writeName, writeEmail)
	if r.Code != wire.CodeRulesFailed {
		t.Fatalf("publish: code %q, want %q (%s)", r.Code, wire.CodeRulesFailed, r.Message)
	}
	if r.Draft != s.Draft || !strings.Contains(r.DetailJSON, `"path":"content/posts/hello.md"`) ||
		!strings.Contains(r.DetailJSON, `"rule":"required"`) {
		t.Fatalf("detail = %s", r.DetailJSON)
	}
	if got := entryOf(t, cloneFor(t, url), "content/posts/hello.md").FieldsJSON; !strings.Contains(got, `"title":"Hello"`) {
		t.Fatalf("origin's entry = %s after a refused publish", got)
	}
}
