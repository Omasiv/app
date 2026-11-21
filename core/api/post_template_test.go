package api

import (
	"context"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/schema"
)

// The Open web settings preview a template on the collection's latest entry
// before anything is saved, with the same text builder the post uses.
func TestPreviewPostTemplate(t *testing.T) {
	_, _, s, site, _, _, _ := enabled(t, schema.PublishExplicit)
	ctx := context.Background()
	e := open(t, s, site.ID, "posts", helloPath)
	body := strings.Repeat("A long sentence about things. ", 20)
	d := save(t, s, site.ID, EntryEdit{
		Ref: e.Ref, Base: e.Base, Fields: map[string]any{"title": "Long one", "date": "2030-01-02"}, Body: &body,
	}).Draft
	if _, err := s.Publish(ctx, site.ID, d, PublishOptions{}); err != nil {
		t.Fatal(err)
	}
	in := PostTemplateInput{
		Kind: "bluesky", Collection: "posts", Template: "{body}\n\n{url}",
		SiteURL: "https://blog.example.com/", URLPattern: "/{year}/{slug}/",
	}
	p, err := s.PreviewPostTemplate(ctx, site.ID, in)
	link := "https://blog.example.com/2030/hello/"
	if err != nil || !p.HasEntry || p.Entry != "Long one" || p.Limit != 300 ||
		!strings.HasSuffix(p.Text, "…\n\n"+link) || p.Count > 300 || p.Count < 250 {
		t.Fatalf("bluesky = %+v, %v", p, err)
	}
	in.Kind = "fediverse"
	p, err = s.PreviewPostTemplate(ctx, site.ID, in)
	if err != nil || p.Limit != 500 || p.Count > 500 || p.Count < 450 {
		t.Fatalf("fediverse = %+v, %v", p, err)
	}
	in.Template = "{title} {nope}"
	if _, err := s.PreviewPostTemplate(ctx, site.ID, in); err == nil {
		t.Fatal("unknown token accepted")
	}
}
