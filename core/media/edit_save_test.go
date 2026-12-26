package media

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Omasiv/app/core/storage"
)

// resizeTo20 is an edit that shrinks the picture to 20 pixels wide, keeping PNG.
func resizeTo20() Edit { return Edit{Width: 20, Format: "png"} }

func TestEditPreviewShrinksAndSavesNothing(t *testing.T) {
	s := baseSite(t, map[string][]byte{"static/images/logo.png": pngFile(t)})
	snap := liveSnap(t, s)
	res, err := EditPreview(snap, "static/images/logo.png", Edit{Width: 2, Format: "png"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Width != 2 || res.Ext != ".png" {
		t.Fatalf("preview = %dx%d %s", res.Width, res.Height, res.Ext)
	}
	if _, err := fsStat(liveSnap(t, s), "static/images/logo-edited.png"); err == nil {
		t.Fatal("a preview saved a file")
	}
}

func TestSaveEditKeepsTheOriginalAndNamesTheCopy(t *testing.T) {
	ctx := context.Background()
	s := baseSite(t, map[string][]byte{"static/images/logo.png": pngFile(t)})
	ref, err := SaveEdit(ctx, Target{Site: s}, liveSnap(t, s), EditSource{Path: "static/images/logo.png"}, resizeTo20(), author, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if ref.Path != "static/images/logo-edited.png" || ref.Width != 3 {
		t.Fatalf("ref = %+v; the edit is named -edited, and a 3-pixel image is not enlarged", ref)
	}
	if _, err := fsStat(liveSnap(t, s), "static/images/logo.png"); err != nil {
		t.Fatalf("the original was removed: %v", err)
	}
	// Another format takes the original's name with the new extension.
	ref, err = SaveEdit(ctx, Target{Site: s}, liveSnap(t, s), EditSource{Path: "static/images/logo.png"},
		Edit{Format: "jpeg"}, author, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if ref.Path != "static/images/logo.jpg" {
		t.Fatalf("path = %q", ref.Path)
	}
	// A taken name takes a number.
	ref, err = SaveEdit(ctx, Target{Site: s}, liveSnap(t, s), EditSource{Path: "static/images/logo.png"}, resizeTo20(), author, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if ref.Path != "static/images/logo-edited-2.png" {
		t.Fatalf("second edit path = %q", ref.Path)
	}
}

// editStore is an object store that serves what it holds, and keeps the first object at each key.
func editStore(t *testing.T) (*httptest.Server, map[string][]byte) {
	t.Helper()
	objects := map[string][]byte{}
	var mu sync.Mutex
	ts := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		key := strings.TrimPrefix(r.URL.Path, "/blog/")
		switch r.Method {
		case http.MethodGet:
			data, ok := objects[key]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			_, _ = w.Write(data)
		case http.MethodPut:
			body, _ := io.ReadAll(r.Body)
			if _, ok := objects[key]; ok && r.Header.Get("If-None-Match") == "*" {
				w.WriteHeader(http.StatusPreconditionFailed)
				return
			}
			objects[key] = body
			w.WriteHeader(http.StatusOK)
		case http.MethodDelete:
			delete(objects, key)
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))
	t.Cleanup(ts.Close)
	return ts, objects
}

func TestSaveEditOfAnObjectSavesACopyBesideIt(t *testing.T) {
	ts, objects := editStore(t)
	objects["uploads/photo.jpg"] = jpegOf(t, 40, 20)
	s := baseSite(t, nil)
	id := &storage.S3{Endpoint: ts.URL, Region: "auto", AccessKey: "AKIAEXAMPLE", Secret: "s", Client: ts.Client()}
	ref, err := SaveEdit(context.Background(), Target{Site: s}, liveSnap(t, s),
		EditSource{Target: "cdn", Key: "uploads/photo.jpg", S3: id}, Edit{Width: 10, Format: "jpeg"}, author, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if ref.Key != "uploads/photo-edited.jpg" || ref.Width != 10 {
		t.Fatalf("ref = %+v", ref)
	}
	if _, ok := objects["uploads/photo.jpg"]; !ok {
		t.Fatal("the original object was removed")
	}
	if _, ok := objects["uploads/photo-edited.jpg"]; !ok {
		t.Fatalf("the copy was not created; objects: %v", keysOf(objects))
	}
}

func TestEditRefusesAFileOutsideTheMediaFolder(t *testing.T) {
	s := baseSite(t, nil)
	if _, err := SaveEdit(context.Background(), Target{Site: s}, liveSnap(t, s),
		EditSource{Path: "content/posts/hello.md"}, resizeTo20(), author, time.Now()); err == nil {
		t.Fatal("an edit of a post was saved as an image")
	}
}

func TestMetadataSavesADraftAndReadsItBack(t *testing.T) {
	s := baseSite(t, map[string][]byte{"static/images/logo.png": pngFile(t)})
	id := "repo:static/images/logo.png"
	alt := "The company logo"
	focal := &Focal{X: 0.5, Y: 0.25}
	saved, err := SaveMetadata(liveSnap(t, s), Target{Site: s}, MetadataEdit{ID: id, Metadata: Metadata{Alt: &alt, Focal: focal}}, author)
	if err != nil {
		t.Fatal(err)
	}
	if !saved.Changed || !strings.HasPrefix(saved.Draft, "media/") {
		t.Fatalf("saved = %+v; metadata is saved in a draft", saved)
	}
	m, base, owner, err := ReadMetadata(liveSnap(t, s), id)
	if err != nil {
		t.Fatal(err)
	}
	if m.Alt == nil || *m.Alt != alt || m.Focal == nil || m.Focal.Y != 0.25 || owner != saved.Draft || base == "" {
		t.Fatalf("read = %+v, base %q, owner %q", m, base, owner)
	}
	// The library shows the same record for the asset.
	page, err := Library(context.Background(), liveSnap(t, s), nil, Query{Target: "default"})
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range page.Assets {
		if a.ID == id && (a.Metadata.Alt == nil || *a.Metadata.Alt != alt || a.MetaOwner != saved.Draft) {
			t.Fatalf("library metadata = %+v", a)
		}
	}
	// Saving the same record again changes nothing.
	again, err := SaveMetadata(liveSnap(t, s), Target{Site: s}, MetadataEdit{ID: id, Base: base, Metadata: Metadata{Alt: &alt, Focal: focal}}, author)
	if err != nil {
		t.Fatal(err)
	}
	if again.Changed {
		t.Fatalf("an unchanged record was saved again: %+v", again)
	}
}

func TestMetadataSaveFromAStaleBaseIsRefused(t *testing.T) {
	s := baseSite(t, map[string][]byte{"static/images/logo.png": pngFile(t)})
	id := "repo:static/images/logo.png"
	first := "first"
	if _, err := SaveMetadata(liveSnap(t, s), Target{Site: s}, MetadataEdit{ID: id, Metadata: Metadata{Alt: &first}}, author); err != nil {
		t.Fatal(err)
	}
	second := "second"
	_, err := SaveMetadata(liveSnap(t, s), Target{Site: s}, MetadataEdit{ID: id, Base: "", Metadata: Metadata{Alt: &second}}, author)
	if err == nil || !strings.Contains(fmt.Sprint(err), "reload") {
		t.Fatalf("err = %v; a save from an old base is refused, and says to reload", err)
	}
}

func TestSaveEditInEntriesPointsThePostsAtTheCopy(t *testing.T) {
	s := baseSite(t, map[string][]byte{
		"static/images/logo.png": pngFile(t),
		"content/posts/hello.md": []byte("---\ntitle: Hello\n---\n![a](/images/logo.png)\n"),
	})
	res, err := SaveEditInEntries(context.Background(), Target{Site: s}, liveSnap(t, s), "static/images/logo.png",
		Edit{Rotate: 90, Format: "png"}, author)
	if err != nil || res.Ref.Path != "static/images/logo-edited.png" || len(res.Entries) != 1 {
		t.Fatalf("res = %+v, err %v", res, err)
	}
	for _, d := range liveSnap(t, s).Drafts {
		if b, _ := fs.ReadFile(d.FS, "content/posts/hello.md"); !strings.Contains(string(b), "(/images/logo-edited.png)") {
			t.Fatalf("the draft has:\n%s", b)
		}
	}
	if b, _ := fs.ReadFile(liveSnap(t, s).Main, "content/posts/hello.md"); !strings.Contains(string(b), "(/images/logo.png)") {
		t.Fatalf("the published post changed:\n%s", b)
	}
}

func TestReplaceWithEditKeepsTheNameAndTheFormat(t *testing.T) {
	const p = "static/images/logo.png"
	s := baseSite(t, map[string][]byte{p: pngFile(t)})
	before, _, err := Decode(pngFile(t))
	if err != nil {
		t.Fatal(err)
	}
	ref, err := ReplaceWithEdit(context.Background(), Target{Site: s}, liveSnap(t, s), p, Edit{Rotate: 90, Format: "png"}, author)
	if err != nil || ref.Path != p || ref.Width != before.Bounds().Dy() || ref.Height != before.Bounds().Dx() {
		t.Fatalf("ref = %+v, err %v", ref, err)
	}
	if b, _ := fs.ReadFile(liveSnap(t, s).Main, p); Sniff(b) != "png" {
		t.Fatalf("the file is %s", Sniff(b))
	}
	if _, err := ReplaceWithEdit(context.Background(), Target{Site: s}, liveSnap(t, s), p, Edit{Format: "webp"}, author); err == nil {
		t.Fatal("a WebP went into a .png file")
	}
}
