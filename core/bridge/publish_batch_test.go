package bridge

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/wire"
)

func batchJSON(t *testing.T, drafts ...wire.PublishBatchDraft) string {
	t.Helper()
	b, err := json.Marshal(drafts)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestPublishBatchPublishesEveryDraftInOnePush(t *testing.T) {
	srv := testgit.New(t)
	dir := cloneFor(t, readSite(t, srv, astroFiles()))
	const hello = "content/posts/hello.md"
	var e wire.Entry
	mustValue(t, Entry(dir, "main", "omasiv", "", "", "posts", hello), &e)
	saved := SaveEntry(dir, "main", "omasiv", "", "", "posts", hello, e.Base, "{}", "", "Changed.\n", true, writeName, writeEmail)
	if saved.Code != "" {
		t.Fatalf("save entry: %s (%s)", saved.Code, saved.Message)
	}
	general := SavePublicSettings(dir, "main", "omasiv", "", "", "", "content", writeName, writeEmail)
	if general.Code != "" {
		t.Fatalf("save general: %s (%s)", general.Code, general.Message)
	}
	r := PublishBatch(dir, "main", "omasiv", "", "", "", "",
		batchJSON(t, wire.PublishBatchDraft{Draft: savedOf(t, saved).Draft}, wire.PublishBatchDraft{Draft: GeneralDraft, ExpectTip: general.Value}),
		writeName, writeEmail)
	if r.Code != "" || len(r.Value) != 40 {
		t.Fatalf("batch: %s (%s)", r.Code, r.Message)
	}
	mustValue(t, Entry(dir, "main", "omasiv", "", "", "posts", hello), &e)
	var pub wire.PublicSettings
	mustValue(t, PublicSettings(dir, "main", "omasiv", "", ""), &pub)
	if !strings.Contains(e.Body, "Changed.") || pub.Folder != "content" {
		t.Fatalf("after: body %q, public %+v", e.Body, pub)
	}
}

func TestPublishBatchRefusesTwoDraftsOfOneFile(t *testing.T) {
	srv := testgit.New(t)
	dir := cloneFor(t, readSite(t, srv, astroFiles()))
	if r := SavePublicSettings(dir, "main", "omasiv", "", "", "", "content", writeName, writeEmail); r.Code != "" {
		t.Fatalf("save general: %s (%s)", r.Code, r.Message)
	}
	var m wire.MediaSchema
	mustValue(t, MediaSettings(dir, "main", "omasiv", "", ""), &m)
	media := `[{"name":"images","input":"public/images","output":"/images","storage":"repo"}]`
	if r := SaveMediaSettings(dir, "main", "omasiv", "", "", m.Media, media, writeName, writeEmail); r.Code != "" {
		t.Fatalf("save media: %s (%s)", r.Code, r.Message)
	}
	r := PublishBatch(dir, "main", "omasiv", "", "", "", "",
		batchJSON(t, wire.PublishBatchDraft{Draft: GeneralDraft}, wire.PublishBatchDraft{Draft: MediaDraft}), writeName, writeEmail)
	if r.Code != wire.CodeConflict || r.Draft != MediaDraft {
		t.Fatalf("batch: code %q draft %q (%s)", r.Code, r.Draft, r.Message)
	}
	// Nothing went: the first draft is still waiting.
	var pub wire.PublicSettings
	mustValue(t, PublicSettings(dir, "main", "omasiv", "", ""), &pub)
	if !pub.Inferred {
		t.Fatalf("a refused batch published: %+v", pub)
	}
	if r := PublishBatch(dir, "main", "omasiv", "", "", "", "", "[]", writeName, writeEmail); r.Code != "invalid" {
		t.Fatalf("empty batch: code %q", r.Code)
	}
}
