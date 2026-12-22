package fediversepost

import (
	"strings"
	"testing"
	"time"

	"github.com/Omasiv/app/core/internal/testgit"
)

func TestPreviewTemplateUsesTheNewestPublishedEntry(t *testing.T) {
	srv := testgit.New(t)
	s := open(t, seed(t, srv, base()))
	now := time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC)
	got, err := PreviewTemplate(snap(t, s), TemplateInput{
		Kind: "fediverse", Collection: "posts", Template: "{title}: {summary} {url}",
		SiteURL: "https://example.com/", URLPattern: "/notes/{slug}/",
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	if !got.HasEntry || got.Entry != "Hello" || got.Text != "Hello: A short one https://example.com/notes/hello/" {
		t.Fatalf("preview = %+v", got)
	}
	if got.Limit != DefaultLimit || got.Count != len("Hello: A short one ")+DefaultURLChars {
		t.Fatalf("count %d of %d", got.Count, got.Limit)
	}
	if len(got.Fields) != 0 {
		t.Fatalf("fields = %v, want none beyond the values every template has", got.Fields)
	}
}

func TestPreviewTemplateWithNoEntryUsesExamplesAndRefusesAnUnknownToken(t *testing.T) {
	srv := testgit.New(t)
	files := base()
	delete(files, "content/posts/hello.md")
	files["content/posts/.keep"] = ""
	s := open(t, seed(t, srv, files))
	sn := snap(t, s)
	got, err := PreviewTemplate(sn, TemplateInput{
		Kind: "micropub", Collection: "posts", Template: "{title} {url}", SiteURL: "https://example.com",
		URLPattern: "/{slug}/",
	}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if got.HasEntry || got.Limit != 0 || !strings.HasPrefix(got.Text, "Your entry's title https://example.com/") {
		t.Fatalf("preview = %+v", got)
	}
	if _, err := PreviewTemplate(sn, TemplateInput{Kind: "bluesky", Collection: "posts", Template: "{nope}"}, time.Now()); err == nil {
		t.Fatal("an unknown token should be refused")
	}
	if _, err := PreviewTemplate(sn, TemplateInput{Kind: "x", Collection: "posts", Template: "{title}"}, time.Now()); err == nil {
		t.Fatal("an unknown service should be refused")
	}
}
