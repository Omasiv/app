package api

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/secrets"
)

func jpegBytes(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := range img.Pix {
		img.Pix[i] = 200
	}
	img.Set(0, 0, color.RGBA{255, 0, 0, 255})
	var b bytes.Buffer
	if err := jpeg.Encode(&b, img, nil); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// mediaSite is the content site with a media section in its config and extra files.
func mediaSite(t *testing.T, mediaYAML string, extra map[string]string) (*Service, SiteSummary, string, func(rev, path string) string) {
	t.Helper()
	files := map[string]string{}
	for k, v := range contentFiles {
		files[k] = v
	}
	files["pressroom.yml"] = strings.Replace(contentConfig, "version: 1\n", "version: 1\n"+mediaYAML, 1)
	for k, v := range extra {
		files[k] = v
	}
	srv, url := seedFiles(t, files)
	s := newServiceWith(t, t.TempDir(), secrets.NewMemory())
	site, err := s.AddSite(context.Background(), url, "main", "")
	if err != nil {
		t.Fatal(err)
	}
	return s, site, url, func(rev, path string) string { return onServer(t, srv, rev, path) }
}

const repoMediaYAML = "media:\n  input: static/images\n  output: /images\n"

func addImage(t *testing.T, s *Service, siteID string, e Entry, name string) MediaRef {
	t.Helper()
	r, err := s.AddMedia(context.Background(), siteID, MediaUpload{Entry: e.Ref, Base: e.Base, Name: name, Data: jpegBytes(t, 30, 20)})
	if err != nil {
		t.Fatalf("AddMedia: %v", err)
	}
	return r
}

// Review Focus 1: an image-only draft claims the entry; the next save continues it.
func TestAddMediaThenSaveOneDraft(t *testing.T) {
	s, site, _, server := mediaSite(t, repoMediaYAML, nil)
	ctx := context.Background()
	e := open(t, s, site.ID, "posts", helloPath)
	r := addImage(t, s, site.ID, e, "My Photo.JPG")
	if r.URL != "/images/my-photo.jpg" || r.Path != "static/images/my-photo.jpg" || r.Draft == nil || r.Width != 30 {
		t.Fatalf("ref = %+v", r)
	}
	if server(draftBranch(r.Draft.Name), r.Path) == "" || server("main", r.Path) != "" {
		t.Fatal("image should be on the draft only")
	}
	again := open(t, s, site.ID, "posts", helloPath)
	if again.Source != "draft" || again.Base != r.Draft.Rev {
		t.Fatalf("entry after AddMedia = %s %s, want draft %s", again.Source, again.Base, r.Draft.Rev)
	}
	body := again.Body + "![](/images/my-photo.jpg)\n"
	saved := save(t, s, site.ID, EntryEdit{Ref: again.Ref, Base: r.Draft.Rev, Fields: map[string]any{}, Body: &body})
	if saved.Draft.Name != r.Draft.Name {
		t.Fatalf("save went to draft %s, want %s", saved.Draft.Name, r.Draft.Name)
	}
	if ds, _ := s.ListDrafts(site.ID); len(ds) != 1 {
		t.Fatalf("drafts = %+v", ds)
	}
	if _, err := s.Publish(ctx, site.ID, saved.Draft); err != nil {
		t.Fatal(err)
	}
	if server("main", r.Path) == "" || !strings.Contains(server("main", helloPath), "my-photo.jpg") {
		t.Fatal("publish did not ship both")
	}
	// A second image with the same name gets -2.
	e = open(t, s, site.ID, "posts", helloPath)
	if r2 := addImage(t, s, site.ID, e, "my photo.jpg"); r2.Path != "static/images/my-photo-2.jpg" {
		t.Fatalf("second = %+v", r2)
	}
}

// Review Focus 2.
func TestAddMediaDiscard(t *testing.T) {
	s, site, _, server := mediaSite(t, repoMediaYAML, nil)
	e := open(t, s, site.ID, "posts", helloPath)
	r := addImage(t, s, site.ID, e, "x.jpg")
	if err := s.DiscardDraft(context.Background(), site.ID, *r.Draft); err != nil {
		t.Fatal(err)
	}
	if server("main", r.Path) != "" || server(draftBranch(r.Draft.Name), r.Path) != "" {
		t.Fatal("image left behind")
	}
}

// Review Focus 5.
func TestAddMediaLFSRefused(t *testing.T) {
	s, site, _, server := mediaSite(t, repoMediaYAML, map[string]string{".gitattributes": "static/images/** filter=lfs diff=lfs merge=lfs -text\n"})
	e := open(t, s, site.ID, "posts", helloPath)
	if _, err := s.AddMedia(context.Background(), site.ID, MediaUpload{Entry: e.Ref, Base: e.Base, Name: "x.jpg", Data: jpegBytes(t, 4, 4)}); !errors.Is(err, ErrLFS) {
		t.Fatalf("err = %v, want ErrLFS", err)
	}
	if ds, _ := s.ListDrafts(site.ID); len(ds) != 0 {
		t.Fatal("a draft was made")
	}
	_ = server
}

// Review Focus 6.
func TestAddMediaStale(t *testing.T) {
	s, site, _, _ := mediaSite(t, repoMediaYAML, nil)
	e := open(t, s, site.ID, "posts", helloPath)
	editHello(t, s, site.ID, "Moved on")
	_, err := s.AddMedia(context.Background(), site.ID, MediaUpload{Entry: e.Ref, Base: e.Base, Name: "x.jpg", Data: jpegBytes(t, 4, 4)})
	wantConflict(t, err, ConflictStale)
}

func TestAddMediaRefusals(t *testing.T) {
	s, site, _, _ := mediaSite(t, "", nil) // the content site has no media folder and nothing to guess from
	e := open(t, s, site.ID, "posts", helloPath)
	if _, err := s.AddMedia(context.Background(), site.ID, MediaUpload{Entry: e.Ref, Base: e.Base, Name: "x.jpg", Data: jpegBytes(t, 4, 4)}); !errors.Is(err, ErrNoMedia) {
		t.Fatalf("no media: %v", err)
	}
	s2, site2, _, _ := mediaSite(t, repoMediaYAML, nil)
	e2 := open(t, s2, site2.ID, "posts", helloPath)
	if _, err := s2.AddMedia(context.Background(), site2.ID, MediaUpload{Entry: e2.Ref, Base: e2.Base, Name: "x.txt", Data: []byte("hello")}); err == nil {
		t.Fatal("non-image accepted")
	}
	if _, err := s2.AddMedia(context.Background(), "nope", MediaUpload{}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown site: %v", err)
	}
}

func TestGetMedia(t *testing.T) {
	big := "\xFF\xD8\xFF" + strings.Repeat("J", blobLimit+10) // left out of the partial clone
	s, site, _, _ := mediaSite(t, repoMediaYAML, map[string]string{"static/images/big.jpg": big})
	ctx := context.Background()
	e := open(t, s, site.ID, "posts", helloPath)
	r := addImage(t, s, site.ID, e, "fresh.jpg")
	for _, c := range []struct {
		ref  EntryRef
		src  string
		size int
	}{
		{e.Ref, "/images/fresh.jpg", -1},                                                      // draft only
		{e.Ref, "/images/big.jpg?v=1", len(big)},                                              // fetched on demand
		{EntryRef{Collection: "posts", Path: "content/posts/trip/index.md"}, "photo.jpg", -1}, // page bundle, but "jpg" is not an image
	} {
		got, err := s.GetMedia(ctx, site.ID, c.ref, c.src)
		if c.src == "photo.jpg" {
			if !errors.Is(err, ErrNotFound) {
				t.Errorf("%s: non-image served: %v", c.src, err)
			}
			continue
		}
		if err != nil || got.MIME != "image/jpeg" || (c.size >= 0 && len(got.Data) != c.size) {
			t.Errorf("%s: %s %d, %v", c.src, got.MIME, len(got.Data), err)
		}
	}
	if _, err := s.GetMedia(ctx, site.ID, e.Ref, "https://example.com/a.jpg"); !errors.Is(err, ErrNotFound) {
		t.Errorf("external: %v", err)
	}
	_ = r
}

func TestAddMediaS3(t *testing.T) {
	var puts []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		if !strings.Contains(r.Header.Get("Authorization"), "Credential=AKTEST/") {
			w.WriteHeader(403)
			return
		}
		puts = append(puts, r.URL.Path)
	}))
	defer srv.Close()
	s, site, _, _ := mediaSite(t, "media:\n  storage: s3\n  s3:\n    endpoint: "+srv.URL+"\n    bucket: site\n    publicUrl: https://img.example.com\n    prefix: uploads\n", nil)
	ctx := context.Background()
	e := open(t, s, site.ID, "posts", helloPath)
	up := MediaUpload{Entry: e.Ref, Base: e.Base, Name: "Cover.jpg", Data: jpegBytes(t, 8, 8)}
	if _, err := s.AddMedia(ctx, site.ID, up); !errors.Is(err, ErrNoMediaCredentials) {
		t.Fatalf("no keys: %v", err)
	}
	if st, _ := s.MediaStatus(site.ID); st.Storage != "s3" || st.HasCredentials {
		t.Fatalf("status = %+v", st)
	}
	if err := s.SetMediaCredentials(site.ID, "AKTEST", "secret"); err != nil {
		t.Fatal(err)
	}
	r, err := s.AddMedia(ctx, site.ID, up)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(r.URL, "https://img.example.com/uploads/cover-") || r.Draft != nil || len(puts) != 1 || !strings.HasPrefix(puts[0], "/site/uploads/cover-") {
		t.Fatalf("ref %+v puts %v", r, puts)
	}
	if ds, _ := s.ListDrafts(site.ID); len(ds) != 0 {
		t.Fatal("S3 upload made a draft")
	}
	if st, _ := s.MediaStatus(site.ID); !st.HasCredentials {
		t.Fatal("keys not reported")
	}
}
