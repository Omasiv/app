package bridge

import (
	"testing"

	"github.com/Omasiv/app/core/wire"
)

func TestSiteCopyReviewThenCreate(t *testing.T) {
	src, dst := mediaSite(t), mediaSite(t)
	review := func(to string) *Reply {
		return SiteCopyPrepare(src, "main", "omasiv", "", "", "https://example.com", to, "main", "omasiv", "", "",
			"posts", "content/posts/hello.md", "posts")
	}
	create := func(p wire.SiteCopyPlan, slug string) *Reply {
		return SiteCopyCreate(src, "main", "omasiv", "", "", "https://example.com", dst, "main", "omasiv", "", "",
			"posts", "content/posts/hello.md", "posts", p.SourceRev, p.SourceBase, p.DestinationRev, slug, "Test", "t@example.invalid")
	}
	var plan wire.SiteCopyPlan
	mustValue(t, review(dst), &plan)
	if plan.SourceRev == "" || plan.DestinationRev == "" || plan.Slug != "hello" || plan.Pictures != 1 || plan.Folder != "static/images" {
		t.Fatalf("plan = %+v", plan)
	}
	if plan.Fields == nil || plan.LeftOut == nil || plan.Blockers == nil {
		t.Fatal("lists must not be null")
	}
	if r := create(plan, ""); r.Code == "" {
		t.Fatal("a name the other site has was not refused")
	}
	var saved wire.Saved
	mustValue(t, create(plan, "hello-there"), &saved)
	if saved.Path != "content/posts/hello-there.md" || saved.Draft == "" {
		t.Fatalf("saved = %+v", saved)
	}
	stale := plan
	stale.DestinationRev = plan.SourceBase + "0"
	if r := create(stale, "again"); r.Code != "stale" {
		t.Fatalf("moved site: code = %q, want stale", r.Code)
	}
	// The same folder twice is refused before anything is read.
	if r := review(src); r.Code != "invalid" {
		t.Fatalf("same site: code = %q, want invalid", r.Code)
	}
}
