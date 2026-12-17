package bridge

import (
	"testing"

	"github.com/Omasiv/app/core/wire"
)

func TestSiteCopyReviewThenCreate(t *testing.T) {
	src := mediaSite(t)
	dst := mediaSite(t)
	var plan wire.SiteCopyPlan
	mustValue(t, SiteCopyPrepare(src, "main", "omasiv", "", "", dst, "main", "omasiv", "", "",
		"posts", "content/posts/hello.md", "posts"), &plan)
	if plan.SourceRev == "" || plan.DestinationRev == "" || plan.SourcePath != "content/posts/hello.md" {
		t.Fatalf("plan = %+v", plan)
	}
	if plan.SuggestedMappings == nil || plan.Diagnostics == nil {
		t.Fatal("lists must not be null")
	}
	// The same folder twice is refused before anything is read.
	if r := SiteCopyPrepare(src, "main", "omasiv", "", "", src, "main", "omasiv", "", "", "posts", "content/posts/hello.md", "posts"); r.Code != "invalid" {
		t.Fatalf("same site: code = %q, want invalid", r.Code)
	}
}
