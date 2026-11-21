package api

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/internal/fakepds"
	"github.com/webxsid/pressroom/core/schema"
)

func enabled(
	t *testing.T,
	publish string,
) (srvFn func(string) string, pds *fakepds.Server, s *Service, site SiteSummary, store *fakeStore, x AtprotoIdentity, url string) {
	t.Helper()
	srv, url := seedFiles(t, contentFiles)
	pds = fakepds.New()
	store = newFakeStore()
	s = atprotoService(t, pds, t.TempDir(), store)
	site, err := s.AddSite(context.Background(), url, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	x = signInAtproto(t, s, pds)
	in := enableInput(x)
	in.Collections["posts"] = schema.AtprotoCollection{Publish: publish, URL: "/{year}/{slug}/"}
	if _, err := s.EnableAtproto(context.Background(), site.ID, in); err != nil {
		t.Fatal(err)
	}
	return func(p string) string { return onServer(t, srv, "main", p) }, pds, s, site, store, x, url
}

func docRecord(t *testing.T, pds *fakepds.Server, uri string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(pds.Record(uri), &m); err != nil {
		t.Fatalf("record %s: %v", uri, err)
	}
	return m
}

func TestPublishWritesDocument(t *testing.T) {
	main, pds, s, site, _, _, _ := enabled(t, schema.PublishAll)
	ctx := context.Background()
	r, err := s.Publish(ctx, site.ID, editHello(t, s, site.ID, "On atproto"), PublishOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if r.Atproto == nil || r.Atproto.State != AtprotoPublished {
		t.Fatalf("outcome = %+v", r.Atproto)
	}
	// Golden: only the app's key is added; the rest is byte-identical.
	want := "---\ntitle: On atproto\ndate: 2026-01-05\n# a comment\ntags: [a, b]\natproto:\n  uri: " + r.Atproto.URI + "\n---\n\nHello body.\n"
	if got := main(helloPath); got != want {
		t.Fatalf("file:\n%s\nwant:\n%s", got, want)
	}
	rec := docRecord(t, pds, r.Atproto.URI)
	if rec["title"] != "On atproto" || rec["path"] != "/2026/hello/" ||
		rec["publishedAt"] != "2026-01-05T00:00:00Z" ||
		rec["textContent"] != "Hello body." ||
		rec["site"] == "" ||
		len(rec["tags"].([]any)) != 2 {
		t.Fatalf("record = %v", rec)
	}

	// Publishing again keeps the record key.
	r2, err := s.Publish(ctx, site.ID, editHello(t, s, site.ID, "Again"), PublishOptions{})
	if err != nil || r2.Atproto.URI != r.Atproto.URI || len(pds.Records(collDocument)) != 1 {
		t.Fatalf("republish: %+v, %v", r2.Atproto, err)
	}
	// A direct save rewrites the record.
	e := open(t, s, site.ID, "posts", helloPath)
	d, err := s.SaveDirect(
		ctx,
		site.ID,
		EntryEdit{Ref: e.Ref, Base: e.Base, Fields: map[string]any{"title": "Direct"}},
	)
	if err != nil || d.Atproto == nil || d.Atproto.State != AtprotoPublished ||
		docRecord(t, pds, r.Atproto.URI)["title"] != "Direct" {
		t.Fatalf("direct: %+v, %v", d, err)
	}
	st, err := s.GetEntryAtproto(ctx, site.ID, e.Ref, "")
	if err != nil || st.State != AtprotoPublished || st.URI != r.Atproto.URI || !st.OptedIn {
		t.Fatalf("state = %+v, %v", st, err)
	}
}

func TestPublishDocumentPendingAndRetry(t *testing.T) {
	main, pds, s, site, store, x, _ := enabled(t, schema.PublishAll)
	ctx := context.Background()
	pds.FailNext("com.atproto.repo.putRecord", 1)
	r, err := s.Publish(ctx, site.ID, editHello(t, s, site.ID, "Pending"), PublishOptions{})
	if err != nil || r.Atproto.State != AtprotoPending {
		t.Fatalf("publish: %+v, %v", r.Atproto, err)
	}
	if !strings.Contains(main(helloPath), r.Atproto.URI) {
		t.Fatal("URI not committed")
	}
	ref := EntryRef{Collection: "posts", Path: helloPath}
	if st, _ := s.GetEntryAtproto(ctx, site.ID, ref, ""); st.State != AtprotoPending {
		t.Fatalf("state = %+v", st)
	}
	out, err := s.RetryAtproto(ctx, site.ID, ref)
	if err != nil || out.State != AtprotoPublished || out.URI != r.Atproto.URI {
		t.Fatalf("retry: %+v, %v", out, err)
	}

	// Signed out on this device: the entry still publishes; the record waits.
	_ = store.Delete(atprotoSecretKey(x.ID))
	r, err = s.Publish(ctx, site.ID, editHello(t, s, site.ID, "Signed out"), PublishOptions{})
	if err != nil || r.Atproto.State != AtprotoSignedOut {
		t.Fatalf("signed out: %+v, %v", r.Atproto, err)
	}
}

func TestPublishExplicitCollection(t *testing.T) {
	main, pds, s, site, _, _, _ := enabled(t, schema.PublishExplicit)
	ctx := context.Background()
	r, err := s.Publish(ctx, site.ID, editHello(t, s, site.ID, "Not opted in"), PublishOptions{})
	if err != nil || r.Atproto != nil || strings.Contains(main(helloPath), "atproto") ||
		len(pds.Records(collDocument)) != 0 {
		t.Fatalf("explicit without opt-in: %+v, %v", r.Atproto, err)
	}
	yes := true
	r, err = s.Publish(
		ctx,
		site.ID,
		editHello(t, s, site.ID, "Opted in"),
		PublishOptions{Atproto: &yes},
	)
	if err != nil || r.Atproto == nil || r.Atproto.State != AtprotoPublished {
		t.Fatalf("opt in: %+v, %v", r.Atproto, err)
	}
	if got := main(helloPath); !strings.Contains(
		got,
		"atproto:\n  publish: true\n  uri: "+r.Atproto.URI+"\n",
	) {
		t.Fatalf("file:\n%s", got)
	}
	// Later publishes keep the opt-in without being asked.
	r2, err := s.Publish(ctx, site.ID, editHello(t, s, site.ID, "Still in"), PublishOptions{})
	if err != nil || r2.Atproto == nil || r2.Atproto.URI != r.Atproto.URI {
		t.Fatalf("republish: %+v, %v", r2.Atproto, err)
	}
}

func TestMarkdownText(t *testing.T) {
	in := "# Title\n\nSome **bold** and _em_ with a [link](https://x) and ![alt](a.png).\n\n```go\ncode()\n```\n\n> quote\n- item\n{{< figure src=\"x\" >}}\n<div>html</div>\n"
	want := "Title\n\nSome bold and em with a link and alt.\n\ncode()\nquote\nitem\n\nhtml"
	if got := markdownText([]byte(in)); got != want {
		t.Fatalf("got %q\nwant %q", got, want)
	}
}

func TestPublishConflictLeavesDraftAlone(t *testing.T) {
	_, pds, s, site, _, _, url := enabled(t, schema.PublishAll)
	ctx := context.Background()
	d := editHello(t, s, site.ID, "Mine")
	other := otherDevice(t, url)
	if _, err := other.CommitToMain(ctx, gitChangeOn(t, other, helloPath, "---\ntitle: Theirs\n---\n")); err != nil {
		t.Fatal(err)
	}
	_, err := s.Publish(ctx, site.ID, d, PublishOptions{})
	wantConflict(t, err, ConflictPath)
	// The draft is as the editor saw it, so "keep my draft" can restart it.
	if _, err := s.RestartDraft(ctx, site.ID, d, mustMain(t, other)); err != nil {
		t.Fatalf("restart after a failed atproto publish: %v", err)
	}
	if len(pds.Records(collDocument)) != 0 {
		t.Fatal("a record was written for a failed publish")
	}
}

func TestInvalidAtprotoFileKeepsSiteUsable(t *testing.T) {
	srv, url := seedFiles(t, contentFiles)
	_ = srv
	pds := fakepds.New()
	s := atprotoService(t, pds, t.TempDir(), newFakeStore())
	other := otherDevice(t, url)
	if _, err := other.CommitToMain(context.Background(), gitChangeOn(t, other, schema.AtprotoFile, "did: did:plc:alicetestuserabcdefghijk\nurl: https://x.example\ncollections:\n  gone: {publish: all, url: \"/g/{slug}/\"}\n")); err != nil {
		t.Fatal(err)
	}
	site, err := s.AddSite(context.Background(), url, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	open(t, s, site.ID, "posts", helloPath)
	st, err := s.AtprotoStatus(context.Background(), site.ID)
	if err != nil || st.Settings != nil || !strings.Contains(st.Error, "gone") {
		t.Fatalf("status = %+v, %v", st, err)
	}
	if err := s.DisableAtproto(context.Background(), site.ID); err != nil {
		t.Fatalf("turning off an invalid file: %v", err)
	}
}

func TestUpdateAtprotoKeepsKeyAndName(t *testing.T) {
	_, _, s, site, _, x, _ := enabled(t, schema.PublishAll)
	ctx := context.Background()
	st, err := s.AtprotoStatus(ctx, site.ID)
	if err != nil || st.Name != "My blog" {
		t.Fatalf("status = %+v, %v", st, err)
	}
	in := enableInput(x)
	in.Key = "other"
	if _, err := s.UpdateAtproto(ctx, site.ID, in); err == nil {
		t.Fatal("key changed")
	}
	in.Key = ""
	if st, err := s.UpdateAtproto(ctx, site.ID, in); err != nil || st.Settings.Key != "atproto" {
		t.Fatalf("update: %+v, %v", st, err)
	}
}
