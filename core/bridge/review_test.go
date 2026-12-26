package bridge

import (
	"testing"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/wire"
)

func TestDraftReviewGivesTheTipAndBothVersions(t *testing.T) {
	dir := cloneFor(t, readSite(t, testgit.New(t), readFiles()))
	const hello = "content/posts/hello.md"
	var e wire.Entry
	mustValue(t, Entry(dir, "main", "omasiv", "", "", "posts", hello), &e)
	saved := savedOf(t, SaveEntry(dir, "main", "omasiv", "", "", "posts", hello, e.Base, "{}", "", "Changed.\n", true, writeName, writeEmail))
	var r wire.DraftReview
	mustValue(t, DraftReview(dir, "main", "omasiv", "", "", saved.Draft), &r)
	if r.Tip != saved.Rev || len(r.Entries) != 1 || len(r.Files) != 0 || len(r.Rules) != 0 {
		t.Fatalf("review = %+v", r)
	}
	got := r.Entries[0]
	if got.Title != "Hello" || !got.HasWas || !got.HasNow || got.Now.Body != "Changed.\n" || got.Was.Body != e.Body {
		t.Fatalf("entry = %+v", got)
	}
	if got.Change.Kind != "changed" || got.Change.Path != hello {
		t.Fatalf("change = %+v", got.Change)
	}
}
