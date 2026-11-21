package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
	"time"
)

func TestHeadingAnchorsSetext(t *testing.T) {
	got := headingAnchors(
		"Setext One\n==========\n\ntext\n\nSetext Two\n---\n\n# Atx\n\nSetext One\n===\n",
	)
	for _, k := range []string{"setext-one", "setext-two", "atx", "setext-one-1"} {
		if !got[k] {
			t.Errorf("missing %q in %v", k, got)
		}
	}
	// A rule after a blank line, or a list, is not a heading.
	if got := headingAnchors("text\n\n---\n\n- item\n- other\n"); len(got) != 0 {
		t.Errorf("thematic break or list read as a heading: %v", got)
	}
}

func TestZolaAnchorSlugsCollapseDashes(t *testing.T) {
	files := map[string]*fstest.MapFile{
		"config.toml":            {Data: []byte("base_url = \"https://x.test\"\n")},
		"content/_index.md":      {Data: []byte("+++\ntitle = \"Home\"\n+++\n")},
		"content/posts/hello.md": entryFile("Hello", "", "[a](@/posts/other.md#step-1-install)"),
		"content/posts/other.md": entryFile("Other", "", "## Step 1 - Install"),
	}
	if got := scanTestSite(files, "/posts/{slug}/"); len(got.Internal) != 0 {
		t.Errorf("Zola slug: %+v", got.Internal)
	}
	// The same text on a Hugo site keeps the run of dashes.
	files["hugo.toml"] = &fstest.MapFile{Data: []byte("baseURL = \"https://x.test\"\n")}
	delete(files, "config.toml")
	delete(files, "content/_index.md")
	files["content/posts/hello.md"] = entryFile("Hello", "", "[a](/posts/other/#step-1---install)")
	if got := scanTestSite(files, "/posts/{slug}/"); len(got.Internal) != 0 {
		t.Errorf("Hugo slug: %+v", got.Internal)
	}
}

func TestExtractLinksSkipsIndentedCode(t *testing.T) {
	body := "text\n\n    [x](/in/code/)\n\tand [y](/in/tab/)\n\nafter\n\n- item\n    [z](/in/list/)\n\npara\n    [w](/in/lazy/)"
	var urls []string
	for _, l := range extractLinks(body) {
		urls = append(urls, l.URL)
	}
	// Indented code is skipped; a continuation of a list item or paragraph is not code.
	want := "/in/list/,/in/lazy/"
	if got := joinStr(urls); got != want {
		t.Errorf("urls = %s, want %s", got, want)
	}
}

func joinStr(s []string) string {
	out := ""
	for i, x := range s {
		if i > 0 {
			out += ","
		}
		out += x
	}
	return out
}

func TestCheckURLConfirmsHead404WithGet(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead {
			w.WriteHeader(404)
			return
		}
		if r.URL.Path == "/real404" {
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()
	if r := checkURL(context.Background(), plainClient(time.Second), srv.URL+"/headonly", true); r.Status != "ok" {
		t.Errorf("HEAD-only 404: %+v", r)
	}
	if r := checkURL(context.Background(), plainClient(time.Second), srv.URL+"/real404", true); r.Status != "broken" {
		t.Errorf("real 404: %+v", r)
	}
}

func TestCheckURLMovedKeepsFragment(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/old" {
			http.Redirect(w, r, "/new", 301)
		}
	}))
	defer srv.Close()
	r := checkURL(context.Background(), plainClient(time.Second), srv.URL+"/old#sec", true)
	if r.Status != "moved" || r.To != srv.URL+"/new#sec" {
		t.Errorf("%+v", r)
	}
}

func TestScanLinksUnaddressableEntriesAreNotBroken(t *testing.T) {
	// Entry "hello" has no date, so the rule gives it no address: a link to it can't be judged.
	got := scanTestSite(map[string]*fstest.MapFile{
		"content/posts/hello.md": entryFile("Hello", "", "[a](/posts/hello/2024/)"),
		"content/posts/dated.md": entryFile(
			"Dated",
			"date: 2024-01-02\n",
			"[b](/posts/nothing/2024/)",
		),
	}, "/posts/{slug}/{year}/")
	for _, l := range got.Internal {
		if l.Status == "broken" {
			t.Errorf("reported broken: %+v", l)
		}
	}
	if len(got.Internal) != 2 {
		t.Errorf("want both links unknown, got %+v", got.Internal)
	}
}
