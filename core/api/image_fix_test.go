package api

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestFixImageMarkdownAndHTML(t *testing.T) {
	for _, tc := range []struct{ name, line, want string }{
		{"markdown", `![alt](/old.png "caption") and [link](/old.png)`, `![alt](/new.png "caption") and [link](/old.png)`},
		{"html", `<img alt="hello" src="/old.png">`, `<img alt="hello" src="/new.png">`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, site := fixSite(t, "\r\n"+tc.line+"\r\nTail\r\n")
			entry := open(t, s, site.ID, "posts", helloPath)
			result, err := s.FixImage(
				context.Background(),
				site.ID,
				ImageFix{
					Ref:      entry.Ref,
					BodyLine: 2,
					Col:      strings.Index(tc.line, "/old.png"),
					Old:      "/old.png",
					New:      "/new.png",
				},
			)
			if err != nil || !result.Changed {
				t.Fatalf("fix=%+v, %v", result, err)
			}
			if got := open(t, s, site.ID, "posts", helloPath).Body; got != "\r\n"+tc.want+"\r\nTail\r\n" {
				t.Fatalf("body=%q", got)
			}
		})
	}
}

func TestFixImageRefusesStaleAndNonImage(t *testing.T) {
	body := "\n![alt](/old.png) [link](/old.png) `![code](/old.png)`\n"
	s, site := fixSite(t, body)
	entry := open(t, s, site.ID, "posts", helloPath)
	for _, col := range []int{strings.Index(strings.Split(body, "\n")[1], "/old.png") + 1, strings.LastIndex(strings.Split(body, "\n")[1], "/old.png")} {
		_, err := s.FixImage(
			context.Background(),
			site.ID,
			ImageFix{Ref: entry.Ref, BodyLine: 2, Col: col, Old: "/old.png", New: "/new.png"},
		)
		if !errors.Is(err, ErrConflict) {
			t.Fatalf("col %d: %v", col, err)
		}
	}
	drafts, err := s.ListDrafts(site.ID)
	if err != nil || len(drafts) != 0 {
		t.Fatalf("drafts=%+v %v", drafts, err)
	}
}

func TestEntryImagesReportsLocations(t *testing.T) {
	line := `![one](/a.png) <img src='/b.png'>`
	s, site := fixSite(t, "\n"+line+"\n`![code](/hidden.png)`\n")
	entry := open(t, s, site.ID, "posts", helloPath)
	images, err := s.EntryImages(site.ID, entry.Ref)
	if err != nil || len(images) != 2 {
		t.Fatalf("images=%+v %v", images, err)
	}
	if images[0].BodyLine != 2 || images[0].Col != strings.Index(line, "/a.png") ||
		images[1].Col != strings.Index(line, "/b.png") {
		t.Fatalf("images=%+v", images)
	}
}

func TestImageReferencesRespectHTMLAttributesAndParentheses(t *testing.T) {
	body := "\n<img data-src=\"/placeholder.png\" src=\"/real.png\"> ![x](/img/foo(bar).png)\n"
	s, site := fixSite(t, body)
	entry := open(t, s, site.ID, "posts", helloPath)
	images, err := s.EntryImages(site.ID, entry.Ref)
	if err != nil || len(images) != 2 || images[0].URL != "/real.png" ||
		images[1].URL != "/img/foo(bar).png" {
		t.Fatalf("images=%+v %v", images, err)
	}
	fix := ImageFix{
		Ref:      entry.Ref,
		BodyLine: images[1].BodyLine,
		Col:      images[1].Col,
		Old:      images[1].URL,
		New:      "/new.png",
	}
	if _, err = s.FixImage(context.Background(), site.ID, fix); err != nil {
		t.Fatal(err)
	}
	want := "\n<img data-src=\"/placeholder.png\" src=\"/real.png\"> ![x](/new.png)\n"
	if got := open(t, s, site.ID, "posts", helloPath).Body; got != want {
		t.Fatalf("body=%q", got)
	}
}

func TestImageReferencesNeverPartiallyMatchDestinations(t *testing.T) {
	body := "\n![nested](/img/foo(bar(baz)).png) ![escape](/img/foo\\(bar\\).png) <img alt=\"example src='/wrong'\" src='/right'>\n"
	s, site := fixSite(t, body)
	entry := open(t, s, site.ID, "posts", helloPath)
	images, err := s.EntryImages(site.ID, entry.Ref)
	if err != nil {
		t.Fatal(err)
	}
	for _, image := range images {
		if image.URL != "/right" {
			t.Fatalf("unsafe partial match: %+v", images)
		}
	}
	if len(images) != 1 {
		t.Fatalf("images=%+v", images)
	}
}

func TestImageReferencesIgnoreLiteralMarkup(t *testing.T) {
	body := `\![literal](/no.png) <div title="![text](/no2.png)"> ![real](/yes.png)`
	images := imageLocations(body, EntryRef{})
	if len(images) != 1 || images[0].URL != "/yes.png" {
		t.Fatalf("images=%+v", images)
	}
}

func TestFixImageEscapesHTMLAddress(t *testing.T) {
	body := "\n<img src=\"/old.png\">\n"
	s, site := fixSite(t, body)
	entry := open(t, s, site.ID, "posts", helloPath)
	_, err := s.FixImage(
		context.Background(),
		site.ID,
		ImageFix{Ref: entry.Ref, BodyLine: 2, Col: 10, Old: "/old.png", New: "/new.png?x=1&copy=2"},
	)
	if err != nil {
		t.Fatal(err)
	}
	if got := open(t, s, site.ID, "posts", helloPath).Body; got != "\n<img src=\"/new.png?x=1&amp;copy=2\">\n" {
		t.Fatalf("body=%q", got)
	}
}

func TestFixImageEscapesMarkdownAddress(t *testing.T) {
	body := "\n![alt](/old.png)\n"
	s, site := fixSite(t, body)
	entry := open(t, s, site.ID, "posts", helloPath)
	_, err := s.FixImage(
		context.Background(),
		site.ID,
		ImageFix{
			Ref:      entry.Ref,
			BodyLine: 2,
			Col:      7,
			Old:      "/old.png",
			New:      "/new(1).png?x=1&copy=2",
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if got := open(t, s, site.ID, "posts", helloPath).Body; got != "\n![alt](/new%281%29.png?x=1&amp;copy=2)\n" {
		t.Fatalf("body=%q", got)
	}
}
