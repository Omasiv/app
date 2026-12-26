package media

import (
	"context"
	"errors"
	"io/fs"
	"strings"
	"testing"

	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/storage"
)

func TestDeleteRefusesAFileInUseUnlessForced(t *testing.T) {
	s := baseSite(t, map[string][]byte{
		"static/images/logo.png": pngFile(t),
		"content/posts/hello.md": []byte(entryWithLogo),
	})
	ctx := context.Background()
	err := DeleteRepo(ctx, Target{Site: s}, liveSnap(t, s), []string{"static/images/logo.png"}, false, author)
	var inUse *InUse
	if !errors.As(err, &inUse) || !errors.Is(err, ErrInUse) {
		t.Fatalf("err = %v; a file an entry uses is refused with its uses", err)
	}
	if len(inUse.Files["static/images/logo.png"]) == 0 {
		t.Fatalf("the refusal does not name the entries: %+v", inUse.Files)
	}
	if _, err := fs.Stat(liveSnap(t, s).Main, "static/images/logo.png"); err != nil {
		t.Fatal("a refused delete removed the file")
	}
	if err := DeleteRepo(ctx, Target{Site: s}, liveSnap(t, s), []string{"static/images/logo.png"}, true, author); err != nil {
		t.Fatalf("forced delete: %v", err)
	}
	if _, err := fs.Stat(liveSnap(t, s).Main, "static/images/logo.png"); err == nil {
		t.Fatal("a forced delete left the file")
	}
}

func TestDeleteRemovesAnUnusedFileInOneCommit(t *testing.T) {
	s := baseSite(t, map[string][]byte{
		"static/images/a.png": pngFile(t),
		"static/images/b.png": pngFile(t),
	})
	if err := DeleteRepo(context.Background(), Target{Site: s}, liveSnap(t, s),
		[]string{"static/images/a.png", "static/images/b.png"}, false, author); err != nil {
		t.Fatal(err)
	}
	snap := liveSnap(t, s)
	for _, p := range []string{"static/images/a.png", "static/images/b.png"} {
		if _, err := fs.Stat(snap.Main, p); err == nil {
			t.Fatalf("%s was not removed", p)
		}
	}
}

func TestDeleteRefusesAFileOutsideTheMediaFolder(t *testing.T) {
	s := baseSite(t, nil)
	if err := DeleteRepo(context.Background(), Target{Site: s}, liveSnap(t, s), []string{"content/posts/hello.md"}, true, author); err == nil {
		t.Fatal("a post was deleted as a media file")
	}
}

func TestDeleteObjectsStaysInsideTheFolderAndRefusesUse(t *testing.T) {
	ts, objects := editStore(t)
	objects["uploads/photo.jpg"] = jpegOf(t, 4, 4)
	objects["uploads/unused.jpg"] = jpegOf(t, 4, 4)
	s := baseSite(t, map[string][]byte{"content/posts/hello.md": []byte("---\ntitle: Hello\n---\n![p](https://cdn.example.com/uploads/photo.jpg)\n")})
	id := &storage.S3{Endpoint: ts.URL, Region: "auto", AccessKey: "AKIAEXAMPLE", Secret: "s", Client: ts.Client()}
	ctx := context.Background()
	if err := DeleteObjects(ctx, liveSnap(t, s), "cdn", []string{"../etc/x"}, id, false); err == nil {
		t.Fatal("a key outside the folder was accepted")
	}
	if err := DeleteObjects(ctx, liveSnap(t, s), "cdn", []string{"uploads/photo.jpg"}, id, false); !errors.Is(err, ErrInUse) {
		t.Fatalf("an object in use: err = %v, want ErrInUse", err)
	}
	if err := DeleteObjects(ctx, liveSnap(t, s), "cdn", []string{"uploads/unused.jpg"}, id, false); err != nil {
		t.Fatalf("an unused object: %v", err)
	}
	if _, ok := objects["uploads/unused.jpg"]; ok {
		t.Fatal("the unused object was not deleted")
	}
}

func TestExportReturnsTheWholeFileWithItsType(t *testing.T) {
	ctx := context.Background()
	s := baseSite(t, map[string][]byte{"static/images/logo.png": pngFile(t)})
	ex, err := Export(ctx, liveSnap(t, s), EditSource{Path: "static/images/logo.png"})
	if err != nil {
		t.Fatal(err)
	}
	if ex.Name != "logo.png" || ex.MIME != "image/png" || len(ex.Data) == 0 || !strings.HasPrefix(string(ex.Data), "\x89PNG") {
		t.Fatalf("export = %q %q %d bytes", ex.Name, ex.MIME, len(ex.Data))
	}
	if _, err := Export(ctx, liveSnap(t, s), EditSource{Path: "content/posts/hello.md"}); err == nil {
		t.Fatal("a post was exported as a media file")
	}
}

func TestExportReadsAFileThatOnlyADraftHas(t *testing.T) {
	ctx := context.Background()
	s := baseSite(t, map[string][]byte{"static/images/logo.png": pngFile(t)})
	if _, err := s.Save("posts/hello", []repo.Change{{Path: "static/images/new.png", Content: pngFile(t)}}, author); err != nil {
		t.Fatal(err)
	}
	ex, err := Export(ctx, liveSnap(t, s), EditSource{Path: "static/images/new.png"})
	if err != nil || ex.Name != "new.png" || ex.MIME != "image/png" {
		t.Fatalf("export = %q %q, %v; a post's new picture is only in its draft", ex.Name, ex.MIME, err)
	}
	if _, err := Export(ctx, liveSnap(t, s), EditSource{Path: "static/images/none.png"}); !errors.Is(err, ErrNotInMedia) {
		t.Fatalf("err = %v; a file nothing has is refused", err)
	}
}
