package media

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/site"
	"github.com/Omasiv/app/core/storage"
)

var seeds struct {
	sync.Mutex
	n int
}

// gitIn runs git in dir, failing the test on error.
func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// seedSite pushes files as one commit to a new bare repository and returns its URL.
func seedSite(t *testing.T, srv *testgit.Server, files map[string][]byte) string {
	t.Helper()
	seeds.Lock()
	seeds.n++
	name := fmt.Sprintf("media-%d", seeds.n)
	seeds.Unlock()
	url := srv.InitBare(name)
	src := t.TempDir()
	gitIn(t, src, "init", "-q", "-b", "main")
	for p, c := range files {
		full := filepath.Join(src, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, c, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	gitIn(t, src, "add", "-A")
	gitIn(t, src, "commit", "-q", "-m", "seed")
	gitIn(t, src, "push", "-q", url, "main")
	return url
}

// openSite clones url and opens the site on main.
func openSite(t *testing.T, url string) *site.Site {
	t.Helper()
	r, err := repo.Clone(context.Background(), url, filepath.Join(t.TempDir(), "clone.git"), repo.Options{})
	if err != nil {
		t.Fatalf("Clone: %v", err)
	}
	s, err := site.New(r, site.Config{Branch: "main", Prefix: "omasiv"})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// liveSnap is the site as this device shows it now.
func liveSnap(t *testing.T, s *site.Site) content.Snapshot {
	t.Helper()
	snap, err := content.Current(context.Background(), s)
	if err != nil {
		t.Fatal(err)
	}
	return snap
}

// mediaYAML is a site with a repository media folder, a second repository folder, and an S3 target.
const mediaYAML = `version: 1
media:
  - name: default
    input: static/images
    output: /images
  - name: docs
    input: static/docs
    output: /docs
  - name: cdn
    storage: s3
    s3:
      bucket: blog
      publicUrl: https://cdn.example.com
      prefix: uploads/
      endpoint: https://s3.example.com
collections:
  - name: posts
    path: content/posts
    filename: "{slug}.md"
    url: /blog/{slug}/
    fields:
      - {name: title, type: string}
`

func baseSite(t *testing.T, extra map[string][]byte) *site.Site {
	t.Helper()
	files := map[string][]byte{"omasiv.yml": []byte(mediaYAML), "content/posts/hello.md": []byte("---\ntitle: Hello\n---\nText.\n")}
	for k, v := range extra {
		files[k] = v
	}
	return openSite(t, seedSite(t, testgit.New(t), files))
}

// jpegOf makes a JPEG of the given width and height.
func jpegOf(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for x := 0; x < w; x++ {
		img.Set(x, 0, color.RGBA{R: 200, A: 255})
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, img, nil); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

var author = repo.Signature{Name: "Test", Email: "t@example.com"}

func TestUploadStoresAShrunkImageOnThePublishBranch(t *testing.T) {
	s := baseSite(t, nil)
	snap := liveSnap(t, s)
	ref, err := Upload(context.Background(), Target{Site: s}, snap,
		UploadInput{Name: "My Photo.jpg", Data: jpegOf(t, 2600, 1000)}, author, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if ref.Path != "static/images/my-photo.jpg" || ref.URL != "/images/my-photo.jpg" || ref.Width != DefaultMaxWidth {
		t.Fatalf("ref = %+v; the image is shrunk to %d and named as a slug", ref, DefaultMaxWidth)
	}
	after := liveSnap(t, s)
	if _, err := fsStat(after, ref.Path); err != nil {
		t.Fatalf("the file is not on the publish branch: %v", err)
	}
}

func TestUploadTakesAFreeNameWhenOneIsTaken(t *testing.T) {
	s := baseSite(t, map[string][]byte{"static/images/a.jpg": jpegOf(t, 10, 10)})
	ref, err := Upload(context.Background(), Target{Site: s}, liveSnap(t, s),
		UploadInput{Name: "a.jpg", Data: jpegOf(t, 10, 10)}, author, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if ref.Path != "static/images/a-2.jpg" {
		t.Fatalf("path = %q; the name a.jpg is taken", ref.Path)
	}
}

func TestUploadAttachmentAndRefusals(t *testing.T) {
	s := baseSite(t, nil)
	ctx := context.Background()
	if _, err := Upload(ctx, Target{Site: s}, liveSnap(t, s),
		UploadInput{Media: "docs", Name: "report.pdf", Data: []byte("%PDF-1.4 x"), Attachment: true}, author, time.Now()); err != nil {
		t.Fatalf("a valid PDF: %v", err)
	}
	if _, err := Upload(ctx, Target{Site: s}, liveSnap(t, s),
		UploadInput{Media: "docs", Name: "bad.pdf", Data: []byte("not a pdf"), Attachment: true}, author, time.Now()); err == nil {
		t.Fatal("a PDF without its header was stored")
	}
	if _, err := Upload(ctx, Target{Site: s}, liveSnap(t, s),
		UploadInput{Name: "notes.txt", Data: []byte("text")}, author, time.Now()); err == nil {
		t.Fatal("a text file was stored as an image")
	}
	if _, err := Upload(ctx, Target{Site: s}, liveSnap(t, s),
		UploadInput{Media: "nope", Name: "a.jpg", Data: jpegOf(t, 4, 4)}, author, time.Now()); err == nil {
		t.Fatal("an unknown target was used")
	}
	if _, err := Upload(ctx, Target{Site: s}, liveSnap(t, s),
		UploadInput{Folder: "../escape", Name: "a.jpg", Data: jpegOf(t, 4, 4)}, author, time.Now()); err == nil {
		t.Fatal("a folder outside the media folder was used")
	}
}

func TestUploadRefusesAnLFSTrackedFolderAndWritesNothing(t *testing.T) {
	s := baseSite(t, map[string][]byte{".gitattributes": []byte("static/images/*.jpg filter=lfs diff=lfs merge=lfs\n")})
	snap := liveSnap(t, s)
	_, err := Upload(context.Background(), Target{Site: s}, snap, UploadInput{Name: "big.jpg", Data: jpegOf(t, 4, 4)}, author, time.Now())
	if err != ErrLFS {
		t.Fatalf("err = %v, want ErrLFS", err)
	}
	if _, err := fsStat(liveSnap(t, s), "static/images/big.jpg"); err == nil {
		t.Fatal("an LFS-tracked file was written")
	}
}

func TestUploadFromAStaleSnapshotIsRefused(t *testing.T) {
	s := baseSite(t, nil)
	stale := liveSnap(t, s)
	// Another save moves the publish branch on, after the snapshot was taken.
	if _, err := Upload(context.Background(), Target{Site: s}, liveSnap(t, s),
		UploadInput{Name: "first.jpg", Data: jpegOf(t, 4, 4)}, author, time.Now()); err != nil {
		t.Fatal(err)
	}
	if _, err := Upload(context.Background(), Target{Site: s}, stale,
		UploadInput{Name: "second.jpg", Data: jpegOf(t, 4, 4)}, author, time.Now()); err == nil {
		t.Fatal("an upload from a stale snapshot was committed")
	}
}

func TestReplaceKeepsTheNameAndTheFormat(t *testing.T) {
	s := baseSite(t, map[string][]byte{
		"static/images/a.jpg": jpegOf(t, 10, 10), "static/images/b.webp": []byte("old"),
		"static/images/c.jpeg": jpegOf(t, 10, 10), "static/images/d.svg": []byte("<svg/>"),
	})
	ctx := context.Background()
	ref, err := Replace(ctx, Target{Site: s}, liveSnap(t, s), "static/images/a.jpg",
		UploadInput{Name: "new.jpg", Data: jpegOf(t, 12, 12)}, author, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if ref.Path != "static/images/a.jpg" || ref.Width != 12 {
		t.Fatalf("ref = %+v", ref)
	}
	for _, p := range []string{"static/images/a.jpg", "static/images/b.webp", "static/images/c.jpeg"} {
		if _, err := Replace(ctx, Target{Site: s}, liveSnap(t, s), p,
			UploadInput{Name: "x.png", Data: pngFile(t)}, author, time.Now()); err != nil {
			t.Fatalf("a PNG over %s: %v", p, err)
		}
		data, err := fs.ReadFile(liveSnap(t, s).Main, p)
		if err != nil || !sameFormat("."+Sniff(data), path.Ext(p)) {
			t.Fatalf("%s holds %s, err %v; want its own format", p, Sniff(data), err)
		}
	}
	if _, err := Replace(ctx, Target{Site: s}, liveSnap(t, s), "static/images/c.jpeg",
		UploadInput{Name: "x.jpg", Data: jpegOf(t, 4, 4)}, author, time.Now()); err != nil {
		t.Fatalf("a JPEG over a .jpeg: %v", err)
	}
	if _, err := Replace(ctx, Target{Site: s}, liveSnap(t, s), "static/images/d.svg",
		UploadInput{Name: "x.png", Data: pngFile(t)}, author, time.Now()); !errors.Is(err, ErrFormat) {
		t.Fatalf("a PNG over an SVG: err = %v, want ErrFormat", err)
	}
	if _, err := Replace(ctx, Target{Site: s}, liveSnap(t, s), "content/posts/hello.md",
		UploadInput{Name: "a.jpg", Data: jpegOf(t, 4, 4)}, author, time.Now()); !errors.Is(err, ErrNotInMedia) {
		t.Fatalf("a file outside the media folder: err = %v, want ErrNotInMedia", err)
	}
}

func pngFile(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 3, 3))
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// fsStat is fs.Stat over the snapshot's publish branch.
func fsStat(snap content.Snapshot, p string) (fs.FileInfo, error) {
	return fs.Stat(snap.Main, p)
}

// s3Fake is an object store that keeps the first object at each key and refuses a conditional create over one.
func s3Fake(t *testing.T) (*httptest.Server, map[string][]byte) {
	t.Helper()
	objects := map[string][]byte{}
	var mu sync.Mutex
	ts := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		defer mu.Unlock()
		key := strings.TrimPrefix(r.URL.Path, "/blog/")
		if r.Header.Get("If-None-Match") == "*" {
			if _, ok := objects[key]; ok {
				w.WriteHeader(http.StatusPreconditionFailed)
				return
			}
		}
		objects[key] = body
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(ts.Close)
	return ts, objects
}

func TestUploadToS3CreatesAnObjectAndNeverOverwrites(t *testing.T) {
	ts, objects := s3Fake(t)
	s := baseSite(t, nil)
	id := &storage.S3{Endpoint: ts.URL, Region: "auto", AccessKey: "AKIAEXAMPLE", Secret: "s", Client: ts.Client()}
	in := UploadInput{Media: "cdn", Name: "photo.jpg", Data: jpegOf(t, 4, 4), S3: id}
	ref, err := Upload(context.Background(), Target{Site: s}, liveSnap(t, s), in, author, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if ref.Key != "uploads/photo.jpg" || !strings.HasPrefix(ref.URL, "https://cdn.example.com/") {
		t.Fatalf("ref = %+v", ref)
	}
	if _, ok := objects["uploads/photo.jpg"]; !ok {
		t.Fatalf("objects = %v", keysOf(objects))
	}
	again, err := Upload(context.Background(), Target{Site: s}, liveSnap(t, s), in, author, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if again.Key == ref.Key {
		t.Fatalf("the second upload reused %q", ref.Key)
	}
}

func TestUploadToS3WithoutDeviceStorageIsRefused(t *testing.T) {
	s := baseSite(t, nil)
	_, err := Upload(context.Background(), Target{Site: s}, liveSnap(t, s),
		UploadInput{Media: "cdn", Name: "photo.jpg", Data: jpegOf(t, 4, 4)}, author, time.Now())
	if err != ErrNoStorage {
		t.Fatalf("err = %v, want ErrNoStorage", err)
	}
}

func keysOf(m map[string][]byte) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	return out
}
