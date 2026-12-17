package standardsite

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Omasiv/app/core/atproto"
	"github.com/Omasiv/app/core/internal/fakepds"
	"github.com/Omasiv/app/core/repo"
)

// signedIn returns a fake PDS, a client for it and a session for the test account.
func signedIn(t *testing.T) (*fakepds.Server, *atproto.Client, atproto.Session) {
	t.Helper()
	f := fakepds.New()
	c := atproto.New(atproto.Options{HTTP: &http.Client{Transport: f.Transport()}, LookupTXT: f.LookupTXT})
	ctx := context.Background()
	id, err := c.ResolveHandle(ctx, fakepds.Handle)
	if err != nil {
		t.Fatal(err)
	}
	p, authURL, err := c.Begin(ctx, id, fakepds.Redirect, atproto.ScopesFor(atproto.CapabilityStandardSitePublication, atproto.CapabilityBlobs, atproto.CapabilityBlueskyPosting))
	if err != nil {
		t.Fatal(err)
	}
	code, state, iss, err := f.Approve(authURL)
	if err != nil {
		t.Fatal(err)
	}
	s, err := c.Finish(ctx, p, atproto.Callback{Code: code, State: state, Issuer: iss})
	if err != nil {
		t.Fatal(err)
	}
	return f, c, s
}

func TestPublicationDocumentAndPostLifecycle(t *testing.T) {
	_, c, s := signedIn(t)
	ctx := context.Background()
	var clock atproto.TIDClock
	pubKey := clock.Next(time.Now())

	pub := PublicationRecord("https://example.com", "My Site", "notes")
	res, s, err := PutPublication(ctx, c, s, pubKey, pub)
	if err != nil || res.URI != atproto.RecordURI(fakepds.DID, CollectionPublication, pubKey) {
		t.Fatalf("PutPublication = %+v, %v", res, err)
	}

	settings := goodSettings()
	settings.Publication = res.URI
	docKey := clock.Next(time.Now())
	doc, err := DocumentRecord(settings, "posts", Document{Slug: "hello", Title: "Hello", Published: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	if _, s, err = PutDocument(ctx, c, s, docKey, doc); err != nil {
		t.Fatalf("PutDocument = %v", err)
	}
	// Writing the same key again replaces the record: still one document.
	doc["title"] = "Hello again"
	if _, s, err = PutDocument(ctx, c, s, docKey, doc); err != nil {
		t.Fatalf("PutDocument again = %v", err)
	}
	got, s, err := c.GetRecord(ctx, s, fakepds.DID, CollectionDocument, docKey)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got.Value), "Hello again") {
		t.Fatalf("the stored document = %s", got.Value)
	}

	blob, s, err := UploadThumb(ctx, c, s, append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 32)...))
	if err != nil || blob == nil {
		t.Fatalf("UploadThumb = %v", err)
	}
	post, err := PostRecord("Hello from the site", time.Now(), &Card{URI: "https://example.com/blog/hello/", Title: "Hello", Thumb: blob}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, s, err = PutPost(ctx, c, s, docKey, post); err != nil {
		t.Fatalf("PutPost = %v", err)
	}

	if s, err = DeleteDocument(ctx, c, s, docKey); err != nil {
		t.Fatalf("DeleteDocument = %v", err)
	}
	if _, _, err := c.GetRecord(ctx, s, fakepds.DID, CollectionDocument, docKey); !errors.Is(err, atproto.ErrRecordNotFound) {
		t.Fatalf("the document survived deletion: %v", err)
	}
	if _, err := DeletePublication(ctx, c, s, pubKey); err != nil {
		t.Fatalf("DeletePublication = %v", err)
	}
}

func TestUploadThumbRefusesNonImages(t *testing.T) {
	_, c, s := signedIn(t)
	if _, _, err := UploadThumb(context.Background(), c, s, []byte("<html>")); repo.CodeOf(err) != repo.CodeInvalid {
		t.Fatalf("UploadThumb(html) = %v, want invalid", err)
	}
}
