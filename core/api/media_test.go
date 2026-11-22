package api

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/webxsid/pressroom/core/internal/testgit"
	"github.com/webxsid/pressroom/core/media"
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

func pngBytes(t *testing.T, w, h int) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, w, h))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// mediaSite is the content site with a media section in its config and extra files.
func mediaSite(
	t *testing.T,
	mediaYAML string,
	extra map[string]string,
) (*Service, SiteSummary, string, func(rev, path string) string) {
	t.Helper()
	_, s, site, url, read := mediaSiteServer(t, mediaYAML, extra)
	return s, site, url, read
}

// mediaSiteServer is mediaSite that also hands back the git server.
func mediaSiteServer(
	t *testing.T,
	mediaYAML string,
	extra map[string]string,
) (*testgit.Server, *Service, SiteSummary, string, func(rev, path string) string) {
	t.Helper()
	files := map[string]string{}
	for k, v := range contentFiles {
		files[k] = v
	}
	files["pressroom.yml"] = strings.Replace(
		contentConfig,
		"version: 1\n",
		"version: 1\n"+mediaYAML,
		1,
	)
	for k, v := range extra {
		files[k] = v
	}
	srv, url := seedFiles(t, files)
	s := newServiceWith(t, t.TempDir(), secrets.NewMemory())
	site, err := s.AddSite(context.Background(), url, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	return srv, s, site, url, func(rev, path string) string { return onServer(t, srv, rev, path) }
}

const repoMediaYAML = "media:\n  input: static/images\n  output: /images\n"

func addImage(t *testing.T, s *Service, siteID string, e Entry, name string) MediaRef {
	t.Helper()
	r, err := s.AddMedia(
		context.Background(),
		siteID,
		MediaUpload{Entry: e.Ref, Base: e.Base, Name: name, Data: jpegBytes(t, 30, 20)},
	)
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
	if r.URL != "/images/my-photo.jpg" || r.Path != "static/images/my-photo.jpg" ||
		r.Draft == nil ||
		r.Width != 30 {
		t.Fatalf("ref = %+v", r)
	}
	syncUp(t, s, site.ID)
	if server(draftBranch(r.Draft.Name), r.Path) == "" || server("main", r.Path) != "" {
		t.Fatal("image should be on the draft only")
	}
	again := open(t, s, site.ID, "posts", helloPath)
	if again.Source != "draft" || again.Base != r.Draft.Rev {
		t.Fatalf(
			"entry after AddMedia = %s %s, want draft %s",
			again.Source,
			again.Base,
			r.Draft.Rev,
		)
	}
	body := again.Body + "![](/images/my-photo.jpg)\n"
	saved := save(
		t,
		s,
		site.ID,
		EntryEdit{Ref: again.Ref, Base: r.Draft.Rev, Fields: map[string]any{}, Body: &body},
	)
	if saved.Draft.Name != r.Draft.Name {
		t.Fatalf("save went to draft %s, want %s", saved.Draft.Name, r.Draft.Name)
	}
	if ds, _ := s.ListDrafts(site.ID); len(ds) != 1 {
		t.Fatalf("drafts = %+v", ds)
	}
	if _, err := s.Publish(ctx, site.ID, saved.Draft, PublishOptions{}); err != nil {
		t.Fatal(err)
	}
	if server("main", r.Path) == "" ||
		!strings.Contains(server("main", helloPath), "my-photo.jpg") {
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
	s, site, _, server := mediaSite(
		t,
		repoMediaYAML,
		map[string]string{
			".gitattributes": "static/images/** filter=lfs diff=lfs merge=lfs -text\n",
		},
	)
	e := open(t, s, site.ID, "posts", helloPath)
	if _, err := s.AddMedia(context.Background(), site.ID, MediaUpload{Entry: e.Ref, Base: e.Base, Name: "x.jpg", Data: jpegBytes(t, 4, 4)}); !errors.Is(
		err,
		ErrLFS,
	) {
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
	_, err := s.AddMedia(
		context.Background(),
		site.ID,
		MediaUpload{Entry: e.Ref, Base: e.Base, Name: "x.jpg", Data: jpegBytes(t, 4, 4)},
	)
	wantConflict(t, err, ConflictStale)
}

func TestAddMediaRefusals(t *testing.T) {
	s, site, _, _ := mediaSite(
		t,
		"",
		nil,
	) // the content site has no media folder and nothing to guess from
	e := open(t, s, site.ID, "posts", helloPath)
	if _, err := s.AddMedia(context.Background(), site.ID, MediaUpload{Entry: e.Ref, Base: e.Base, Name: "x.jpg", Data: jpegBytes(t, 4, 4)}); !errors.Is(
		err,
		ErrNoMedia,
	) {
		t.Fatalf("no media: %v", err)
	}
	s2, site2, _, _ := mediaSite(t, repoMediaYAML, nil)
	e2 := open(t, s2, site2.ID, "posts", helloPath)
	if _, err := s2.AddMedia(context.Background(), site2.ID, MediaUpload{Entry: e2.Ref, Base: e2.Base, Name: "x.txt", Data: []byte("hello")}); err == nil {
		t.Fatal("non-image accepted")
	}
	if _, err := s2.AddMedia(context.Background(), "nope", MediaUpload{}); !errors.Is(
		err,
		ErrNotFound,
	) {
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
	if _, err := s.GetMedia(ctx, site.ID, e.Ref, "https://example.com/a.jpg"); !errors.Is(
		err,
		ErrNotFound,
	) {
		t.Errorf("external: %v", err)
	}
	_ = r
}

func s3Server(t *testing.T, puts *[]string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		if !strings.Contains(r.Header.Get("Authorization"), "Credential=AKTEST/") {
			w.WriteHeader(403)
			return
		}
		*puts = append(*puts, r.URL.Path)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestAddMediaS3(t *testing.T) {
	var puts []string
	srv := s3Server(t, &puts)
	s, site, _, _ := mediaSite(
		t,
		"media:\n  storage: s3\n  s3:\n    endpoint: "+srv.URL+"\n    bucket: site\n    publicUrl: https://img.example.com\n    prefix: uploads\n",
		nil,
	)
	ctx := context.Background()
	e := open(t, s, site.ID, "posts", helloPath)
	up := MediaUpload{Entry: e.Ref, Base: e.Base, Name: "Cover.jpg", Data: jpegBytes(t, 8, 8)}
	_, err := s.AddMedia(ctx, site.ID, up)
	if !errors.Is(err, ErrStorageNotBound) ||
		!strings.Contains(err.Error(), "[media-unbound:default]") {
		t.Fatalf("no storage: %v", err)
	}
	if st, _ := s.MediaStatus(site.ID); len(st) != 1 || st[0].Storage != "s3" ||
		st[0].BoundTo != "" ||
		!st[0].Default ||
		st[0].Bucket != "site" {
		t.Fatalf("status = %+v", st)
	}
	// One identity on the config's endpoint: the upload binds it.
	x, err := s.AddStorage(
		AddStorageRequest{Label: "Test", Endpoint: srv.URL, AccessKey: "AKTEST", Secret: "secret"},
	)
	if err != nil {
		t.Fatal(err)
	}
	r, err := s.AddMedia(ctx, site.ID, up)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(r.URL, "https://img.example.com/uploads/cover-") || r.Draft != nil ||
		r.BoundTo != x.ID ||
		len(puts) != 1 ||
		!strings.HasPrefix(puts[0], "/site/uploads/cover-") {
		t.Fatalf("ref %+v puts %v", r, puts)
	}
	if ds, _ := s.ListDrafts(site.ID); len(ds) != 0 {
		t.Fatal("S3 upload made a draft")
	}
	if st, _ := s.MediaStatus(site.ID); st[0].BoundTo != x.ID {
		t.Fatal("binding not reported")
	}
	// A second identity on the same endpoint does not change the binding.
	if _, err := s.AddStorage(AddStorageRequest{Label: "Other", Endpoint: srv.URL, AccessKey: "AKOTHER", Secret: "s"}); err != nil {
		t.Fatal(err)
	}
	if r, err := s.AddMedia(ctx, site.ID, up); err != nil || r.BoundTo != "" {
		t.Fatalf("second upload: %+v, %v", r, err)
	}
	if err := s.RemoveStorage(x.ID); !errors.Is(err, ErrStorageInUse) {
		t.Fatalf("remove bound identity: %v", err)
	}
}

// Review Focus 4: a field's target is used; the body gets the default; an
// unknown name is an error.
func TestAddMediaNamedTarget(t *testing.T) {
	var puts []string
	srv := s3Server(t, &puts)
	cfg := "media:\n  - name: images\n    input: static/images\n    output: /images\n  - name: covers\n    storage: s3\n    s3:\n      bucket: covers\n      publicUrl: https://cdn.example.com\n"
	s, site, _, _ := mediaSite(t, cfg, nil)
	ctx := context.Background()
	e := open(t, s, site.ID, "posts", helloPath)
	data := jpegBytes(t, 8, 8)

	// Two identities and no endpoint in the config: the user must choose.
	a, _ := s.AddStorage(
		AddStorageRequest{Label: "A", Endpoint: srv.URL, AccessKey: "AKTEST", Secret: "secret"},
	)
	if _, err := s.AddStorage(AddStorageRequest{Label: "B", Endpoint: "https://elsewhere.example.com", AccessKey: "AKB", Secret: "s"}); err != nil {
		t.Fatal(err)
	}
	up := MediaUpload{Entry: e.Ref, Base: e.Base, Name: "c.jpg", Data: data, Media: "covers"}
	if _, err := s.AddMedia(ctx, site.ID, up); !errors.Is(err, ErrStorageNotBound) ||
		!strings.Contains(err.Error(), "[media-unbound:covers]") {
		t.Fatalf("ambiguous: %v", err)
	}
	if err := s.BindStorage(site.ID, "images", a.ID); err == nil {
		t.Error("a repo target was bound")
	}
	if err := s.BindStorage(site.ID, "nope", a.ID); !errors.Is(err, ErrNoMediaTarget) {
		t.Errorf("unknown target: %v", err)
	}
	if err := s.BindStorage(site.ID, "covers", a.ID); err != nil {
		t.Fatal(err)
	}
	r, err := s.AddMedia(ctx, site.ID, up)
	if err != nil || !strings.HasPrefix(r.URL, "https://cdn.example.com/c-") || len(puts) != 1 ||
		!strings.HasPrefix(puts[0], "/covers/c-") {
		t.Fatalf("covers: %+v, %v, %v", r, err, puts)
	}
	// The default target is the repo folder.
	body, err := s.AddMedia(
		ctx,
		site.ID,
		MediaUpload{Entry: e.Ref, Base: e.Base, Name: "b.jpg", Data: data},
	)
	if err != nil || body.Path != "static/images/b.jpg" {
		t.Fatalf("default: %+v, %v", body, err)
	}
	up.Media = "missing"
	if _, err := s.AddMedia(ctx, site.ID, up); !errors.Is(err, ErrNoMediaTarget) {
		t.Fatalf("unknown target: %v", err)
	}
	// The binding survives a restart.
	s2 := newServiceWith(t, s.dataDir, s.store)
	if st, err := s2.MediaStatus(site.ID); err != nil || st[1].BoundTo != a.ID {
		t.Fatalf("after restart: %+v, %v", st, err)
	}
	// Unbinding.
	if err := s.BindStorage(site.ID, "covers", ""); err != nil {
		t.Fatal(err)
	}
	if st, _ := s.MediaStatus(site.ID); st[1].BoundTo != "" {
		t.Fatal("still bound")
	}
}

func TestBindStorageEndpointMismatch(t *testing.T) {
	s, site, _, _ := mediaSite(
		t,
		"media:\n  storage: s3\n  s3:\n    endpoint: https://acc.r2.cloudflarestorage.com\n    bucket: b\n    publicUrl: https://cdn.example.com\n",
		nil,
	)
	x, _ := s.AddStorage(
		AddStorageRequest{
			Label:     "AWS",
			Endpoint:  "https://s3.amazonaws.com",
			AccessKey: "AK",
			Secret:    "s",
		},
	)
	err := s.BindStorage(site.ID, "default", x.ID)
	if err == nil || !strings.Contains(err.Error(), "acc.r2.cloudflarestorage.com") ||
		!strings.Contains(err.Error(), "s3.amazonaws.com") {
		t.Fatalf("mismatch: %v", err)
	}
}

// An image added from the Media library has no entry: it goes straight to main, in a subfolder if asked.
func TestUploadMediaCommitsToMain(t *testing.T) {
	s, site, _, server := mediaSite(t, repoMediaYAML, nil)
	ctx := context.Background()
	r, err := s.UploadMedia(
		ctx,
		site.ID,
		MediaFileUpload{Name: "My Photo.JPG", Data: jpegBytes(t, 30, 20), Folder: "2026/travel"},
	)
	if err != nil {
		t.Fatal(err)
	}
	if r.URL != "/images/2026/travel/my-photo.jpg" ||
		r.Path != "static/images/2026/travel/my-photo.jpg" ||
		r.Draft != nil ||
		r.Width != 30 {
		t.Fatalf("ref = %+v", r)
	}
	syncUp(t, s, site.ID)
	pushHeld(t, s, site.ID)
	if server("main", r.Path) == "" {
		t.Fatal("the image is not on main")
	}
	// The same name again gets a new one.
	again, err := s.UploadMedia(
		ctx,
		site.ID,
		MediaFileUpload{Name: "My Photo.JPG", Data: jpegBytes(t, 30, 20), Folder: "2026/travel"},
	)
	if err != nil || again.Path == r.Path {
		t.Fatalf("second = %+v, %v", again, err)
	}
	if _, err := s.UploadMedia(ctx, site.ID, MediaFileUpload{Name: "x.jpg", Data: jpegBytes(t, 4, 4), Folder: "../x"}); err == nil {
		t.Fatal("a folder outside the media folder was accepted")
	}
	if _, err := s.UploadMedia(ctx, site.ID, MediaFileUpload{Name: "notes.txt", Data: []byte("hello")}); err == nil {
		t.Fatal("a text file was accepted as an image")
	}
}

func TestSameEndpointIgnoresAPathOnEither(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"https://x.r2.cloudflarestorage.com", "https://x.r2.cloudflarestorage.com/personal-site", true},
		{"https://x.r2.cloudflarestorage.com/", "https://X.r2.cloudflarestorage.com", true},
		{"https://x.example.com", "https://y.example.com", false},
		{"https://x.example.com", "http://x.example.com", false},
	} {
		if got := sameEndpoint(c.a, c.b); got != c.want {
			t.Errorf("sameEndpoint(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestDeleteAndReplaceMedia(t *testing.T) {
	s, site, _, server := mediaSite(t, repoMediaYAML, nil)
	ctx := context.Background()
	a, err := s.UploadMedia(
		ctx,
		site.ID,
		MediaFileUpload{Name: "a.jpg", Data: jpegBytes(t, 30, 20)},
	)
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.UploadMedia(
		ctx,
		site.ID,
		MediaFileUpload{Name: "b.jpg", Data: jpegBytes(t, 30, 20)},
	)
	if err != nil {
		t.Fatal(err)
	}
	// Replace keeps the path; a different kind of image is refused.
	r, err := s.ReplaceMedia(ctx, site.ID, MediaReplace{Path: a.Path, Data: jpegBytes(t, 10, 10)})
	if err != nil || r.Path != a.Path || r.Width != 10 {
		t.Fatalf("replace = %+v, %v", r, err)
	}
	if _, err := s.ReplaceMedia(ctx, site.ID, MediaReplace{Path: a.Path, Data: pngBytes(t, 4, 4)}); err == nil {
		t.Fatal("a PNG replaced a JPEG")
	}
	// Only files in media folders can be changed.
	if err := s.DeleteMedia(ctx, site.ID, []string{helloPath}); err == nil {
		t.Fatal("an entry was removed as media")
	}
	if _, err := s.ReplaceMedia(ctx, site.ID, MediaReplace{Path: "../x.jpg", Data: jpegBytes(t, 4, 4)}); err == nil {
		t.Fatal("a path outside the site was accepted")
	}
	if err := s.DeleteMedia(ctx, site.ID, []string{a.Path, b.Path}); err != nil {
		t.Fatal(err)
	}
	syncUp(t, s, site.ID)
	if server("main", a.Path) != "" || server("main", b.Path) != "" {
		t.Fatal("the files are still on main")
	}
	if err := s.DeleteMedia(ctx, site.ID, []string{a.Path}); err == nil {
		t.Fatal("removing a missing file succeeded")
	}
}

func TestImageEditKeepsTheOriginal(t *testing.T) {
	s, site, _, server := mediaSite(t, repoMediaYAML, nil)
	ctx := context.Background()
	up, err := s.UploadMedia(
		ctx,
		site.ID,
		MediaFileUpload{Name: "photo.jpg", Data: jpegBytes(t, 120, 80)},
	)
	if err != nil {
		t.Fatal(err)
	}
	p, err := s.PreviewImageEdit(
		ctx,
		site.ID,
		ImageEdit{
			Path: up.Path,
			Edit: media.Edit{Format: media.FormatWebP, Quality: 60, Width: 60},
		},
	)
	if err != nil || p.MIME != "image/webp" || p.Width != 60 || p.OriginalSize == 0 || p.Size == 0 {
		t.Fatalf("preview = %+v, %v", p, err)
	}
	// Converting saves a new file beside the original.
	w, err := s.SaveImageEdit(
		ctx,
		site.ID,
		ImageEdit{Path: up.Path, Edit: media.Edit{Format: media.FormatWebP, Quality: 60}},
	)
	if err != nil || w.Path != "static/images/photo.webp" || w.URL != "/images/photo.webp" {
		t.Fatalf("webp = %+v, %v", w, err)
	}
	// Same format: "-edited", then a number.
	e1, err := s.SaveImageEdit(
		ctx,
		site.ID,
		ImageEdit{Path: up.Path, Edit: media.Edit{Format: media.FormatJPEG, Rotate: 90}},
	)
	if err != nil || e1.Path != "static/images/photo-edited.jpg" {
		t.Fatalf("edited = %+v, %v", e1, err)
	}
	e2, err := s.SaveImageEdit(
		ctx,
		site.ID,
		ImageEdit{Path: up.Path, Edit: media.Edit{Format: media.FormatJPEG, Rotate: 180}},
	)
	if err != nil || e2.Path == e1.Path {
		t.Fatalf("second edit = %+v, %v", e2, err)
	}
	syncUp(t, s, site.ID)
	pushHeld(t, s, site.ID)
	for _, f := range []string{up.Path, w.Path, e1.Path, e2.Path} {
		if server("main", f) == "" {
			t.Errorf("%s is not on main", f)
		}
	}
	if _, err := s.PreviewImageEdit(ctx, site.ID, ImageEdit{Path: helloPath, Edit: media.Edit{Format: media.FormatPNG}}); err == nil {
		t.Fatal("an entry was edited as an image")
	}
	if _, err := s.PreviewImageEdit(ctx, site.ID, ImageEdit{Path: up.Path, Edit: media.Edit{Format: "bmp"}}); err == nil {
		t.Fatal("unknown format accepted")
	}
}

func TestConvertImageRewritesEntriesAsDrafts(t *testing.T) {
	s, site, _, _ := mediaSite(t, repoMediaYAML, nil)
	ctx := context.Background()
	up, err := s.UploadMedia(
		ctx,
		site.ID,
		MediaFileUpload{Name: "photo.jpg", Data: jpegBytes(t, 120, 80)},
	)
	if err != nil {
		t.Fatal(err)
	}
	ref := EntryRef{Collection: "posts", Path: helloPath}
	cur, err := s.GetEntry(site.ID, ref)
	if err != nil {
		t.Fatal(err)
	}
	body := "See ![x](" + up.URL + ") and ![y](" + up.URL + "x).\n"
	if _, err := s.SaveDirect(ctx, site.ID, EntryEdit{Ref: ref, Base: cur.Base, Body: &body}); err != nil {
		t.Fatal(err)
	}
	res, err := s.ConvertImage(
		ctx,
		site.ID,
		ImageEdit{Path: up.Path, Edit: media.Edit{Format: media.FormatWebP, Quality: 60}},
	)
	if err != nil {
		t.Fatal(err)
	}
	if res.Media.Path != "static/images/photo.webp" || len(res.Drafts) != 1 ||
		len(res.Skipped) != 0 {
		t.Fatalf("result = %+v", res)
	}
	d := open(t, s, site.ID, "posts", helloPath)
	if !strings.Contains(d.Body, "![x](/images/photo.webp)") ||
		!strings.Contains(d.Body, "![y]("+up.URL+"x)") {
		t.Fatalf("draft body = %q", d.Body)
	}
	// A second run finds the entry already has a draft: skipped, not overwritten.
	again, err := s.ConvertImage(
		ctx,
		site.ID,
		ImageEdit{Path: up.Path, Edit: media.Edit{Format: media.FormatPNG}},
	)
	if err != nil || len(again.Drafts) != 0 || len(again.Skipped) != 1 {
		t.Fatalf("again = %+v, %v", again, err)
	}
}

func TestDeleteStorageMedia(t *testing.T) {
	var deletes []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete ||
			!strings.Contains(r.Header.Get("Authorization"), "Credential=AKTEST/") {
			w.WriteHeader(403)
			return
		}
		deletes = append(deletes, r.URL.Path)
		w.WriteHeader(204)
	}))
	t.Cleanup(srv.Close)
	s, site, _, _ := mediaSite(
		t,
		"media:\n  storage: s3\n  s3:\n    endpoint: "+srv.URL+"\n    bucket: site\n    publicUrl: https://img.example.com\n    prefix: uploads\n",
		nil,
	)
	ctx := context.Background()
	if _, err := s.AddStorage(AddStorageRequest{Label: "Test", Endpoint: srv.URL, AccessKey: "AKTEST", Secret: "secret"}); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteStorageMedia(ctx, site.ID, "", []string{"other/secret.jpg"}); err == nil {
		t.Fatal("a key outside the prefix was deleted")
	}
	if err := s.DeleteStorageMedia(ctx, site.ID, "", []string{"uploads/../x.jpg"}); err == nil {
		t.Fatal("a key with .. was accepted")
	}
	if len(deletes) != 0 {
		t.Fatalf("deletes before a valid request: %v", deletes)
	}
	if err := s.DeleteStorageMedia(ctx, site.ID, "", []string{"uploads/a.jpg", "uploads/b.jpg"}); err != nil {
		t.Fatal(err)
	}
	if len(deletes) != 2 || deletes[0] != "/site/uploads/a.jpg" ||
		deletes[1] != "/site/uploads/b.jpg" {
		t.Fatalf("deletes = %v", deletes)
	}
}

func TestMediaListsWhenThisDeviceChangedAFile(t *testing.T) {
	s, site, _, _ := mediaSite(t, repoMediaYAML, nil)
	ctx := context.Background()
	a, err := s.UploadMedia(ctx, site.ID, MediaFileUpload{Name: "a.jpg", Data: jpegBytes(t, 8, 8)})
	if err != nil {
		t.Fatal(err)
	}
	page, err := s.ListMedia(ctx, site.ID, MediaQuery{})
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, it := range page.Items {
		if it.Path == a.Path {
			found = true
			if it.Modified == nil || time.Since(*it.Modified) > time.Minute {
				t.Fatalf("modified = %v", it.Modified)
			}
		} else if it.Modified != nil {
			t.Fatalf("%s has a date it was never given: %v", it.Path, it.Modified)
		}
	}
	if !found {
		t.Fatal("upload not listed")
	}
}

func TestAttachmentDraftAndLibrary(t *testing.T) {
	s, site, _, server := mediaSite(t, repoMediaYAML, nil)
	ctx := context.Background()
	data := []byte("hello,world\n")
	entry := open(t, s, site.ID, "posts", helloPath)
	ref, err := s.AddMedia(ctx, site.ID, MediaUpload{
		Entry: entry.Ref, Base: entry.Base, Name: "table.CSV", Data: data, Attachment: true,
	})
	if err != nil || ref.Draft == nil || ref.Width != 0 || ref.URL != "/images/table.csv" {
		t.Fatalf("draft attachment = %+v, %v", ref, err)
	}
	syncUp(t, s, site.ID)
	if got := server(draftBranch(ref.Draft.Name), ref.Path); got != string(data) ||
		server("main", ref.Path) != "" {
		t.Fatalf("draft attachment contents = %q", got)
	}
	if err := s.DiscardDraft(ctx, site.ID, *ref.Draft); err != nil {
		t.Fatal(err)
	}
	if server(draftBranch(ref.Draft.Name), ref.Path) != "" {
		t.Fatal("discard left the attachment behind")
	}
	ref, err = s.UploadMedia(
		ctx,
		site.ID,
		MediaFileUpload{Name: "table.CSV", Data: data, Attachment: true},
	)
	if err != nil || ref.Draft != nil {
		t.Fatalf("library attachment = %+v, %v", ref, err)
	}
	pushHeld(t, s, site.ID)
	if server("main", ref.Path) != string(data) {
		t.Fatalf("library attachment not on main: %+v", ref)
	}
}

func TestAttachmentChecksFinalLFSPath(t *testing.T) {
	s, site, _, _ := mediaSite(t, repoMediaYAML, map[string]string{
		".gitattributes":          "static/images/table-2.csv filter=lfs\n",
		"static/images/table.csv": "existing",
	})
	_, err := s.UploadMedia(context.Background(), site.ID, MediaFileUpload{
		Name: "table.csv", Data: []byte("hello"), Attachment: true,
	})
	if !errors.Is(err, ErrLFS) {
		t.Fatalf("expected LFS refusal, got %v", err)
	}
}

func TestAttachmentS3ContentType(t *testing.T) {
	const payload = "%PDF-1.7\nexample\n"
	type received struct{ mime, body string }
	requests := make(chan received, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			http.Error(w, "expected PUT", http.StatusMethodNotAllowed)
			return
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "could not read request", http.StatusBadRequest)
			return
		}
		requests <- received{r.Header.Get("Content-Type"), string(body)}
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(server.Close)
	cfg := "media:\n  storage: s3\n  s3:\n    endpoint: " + server.URL + "\n    bucket: site\n    publicUrl: https://img.example.com\n    prefix: files\n"
	s, site, _, _ := mediaSite(t, cfg, nil)
	if _, err := s.AddStorage(AddStorageRequest{Label: "Test", Endpoint: server.URL, AccessKey: "AKTEST", Secret: "secret"}); err != nil {
		t.Fatal(err)
	}
	ref, err := s.UploadMedia(context.Background(), site.ID, MediaFileUpload{
		Name: "report.pdf", Data: []byte(payload), Attachment: true,
	})
	if err != nil || !strings.HasSuffix(ref.URL, ".pdf") || ref.Draft != nil {
		t.Fatalf("S3 attachment = %+v, %v", ref, err)
	}
	select {
	case got := <-requests:
		if got.mime != "application/pdf" || got.body != payload {
			t.Fatalf("PUT = %+v", got)
		}
	default:
		t.Fatal("no attachment PUT")
	}
}

func TestPDFThumbnailUsesRequestedRevision(t *testing.T) {
	const name = "static/images/report.pdf"
	const published = "%PDF-1.4\npublished"
	s, site, _, _ := mediaSite(t, repoMediaYAML, map[string]string{name: published})
	s.renderPDF = func(_ context.Context, data []byte) ([]byte, error) {
		return data, nil
	}
	ctx := context.Background()
	preview, err := s.PDFThumbnail(ctx, site.ID, "", name, "")
	if err != nil || preview.MIME != "image/png" || string(preview.Data) != published {
		t.Fatalf("preview = %+v, %v", preview, err)
	}
	if _, err := s.PDFThumbnail(ctx, site.ID, "", name, "unknown"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown revision: %v", err)
	}
	if _, err := s.PDFThumbnail(ctx, site.ID, "", "../report.pdf", ""); !errors.Is(
		err,
		ErrNotFound,
	) {
		t.Fatalf("invalid path: %v", err)
	}
}

func TestPDFThumbnailReadsPrivateStorage(t *testing.T) {
	const payload = "%PDF-1.4\nprivate"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/site/files/report.pdf" ||
			!strings.HasPrefix(r.Header.Get("Authorization"), "AWS4-HMAC-SHA256 ") {
			http.Error(w, "expected signed object read", http.StatusForbidden)
			return
		}
		io.WriteString(w, payload)
	}))
	t.Cleanup(server.Close)
	cfg := "media:\n  storage: s3\n  s3:\n    endpoint: " + server.URL + "\n    bucket: site\n    publicUrl: https://img.example.com\n    prefix: files\n"
	s, site, _, _ := mediaSite(t, cfg, nil)
	s.renderPDF = func(_ context.Context, data []byte) ([]byte, error) { return data, nil }
	id, err := s.AddStorage(
		AddStorageRequest{
			Label:     "Test",
			Endpoint:  server.URL,
			AccessKey: "AKTEST",
			Secret:    "secret",
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.BindStorage(site.ID, "default", id.ID); err != nil {
		t.Fatal(err)
	}
	got, err := s.PDFThumbnail(context.Background(), site.ID, "default", "files/report.pdf", "")
	if err != nil || string(got.Data) != payload {
		t.Fatalf("preview = %+v, %v", got, err)
	}
}

func TestEditObjectStorageImageSavesCopy(t *testing.T) {
	original := jpegBytes(t, 30, 20)
	puts := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/site/images/photo.jpg":
			w.Write(original)
		case r.Method == http.MethodPut && r.URL.Path != "/site/images/photo.jpg":
			puts <- r.URL.Path
			w.WriteHeader(http.StatusOK)
		default:
			http.Error(w, "unexpected object request", http.StatusBadRequest)
		}
	}))
	t.Cleanup(server.Close)
	cfg := "media:\n  storage: s3\n  s3:\n    endpoint: " + server.URL + "\n    bucket: site\n    publicUrl: https://img.example.com\n    prefix: images\n"
	s, site, _, _ := mediaSite(t, cfg, nil)
	id, err := s.AddStorage(
		AddStorageRequest{
			Label:     "Test",
			Endpoint:  server.URL,
			AccessKey: "AKTEST",
			Secret:    "secret",
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.BindStorage(site.ID, "default", id.ID); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	edit := ImageEdit{
		Target: "default",
		Key:    "images/photo.jpg",
		Edit:   media.Edit{Format: "png", Width: 15},
	}
	preview, err := s.PreviewImageEdit(ctx, site.ID, edit)
	if err != nil || preview.MIME != "image/png" || preview.Width != 15 {
		t.Fatalf("preview = %+v, %v", preview, err)
	}
	if len(puts) != 0 {
		t.Fatal("preview wrote to storage")
	}
	copy, err := s.SaveImageEdit(ctx, site.ID, edit)
	if err != nil || !strings.HasPrefix(copy.URL, "https://img.example.com/images/photo-edited-") ||
		copy.Width != 15 {
		t.Fatalf("copy = %+v, %v", copy, err)
	}
	select {
	case key := <-puts:
		if !strings.HasSuffix(key, ".png") || key == "/site/images/photo.jpg" {
			t.Fatalf("unexpected output key %q", key)
		}
	default:
		t.Fatal("expected a new object")
	}
}

func TestPreviewImageDataEditsAFileBeforeItIsUploaded(t *testing.T) {
	s, _, _, _ := mediaSite(t, repoMediaYAML, nil)
	src := jpegBytes(t, 120, 80)
	p, err := s.PreviewImageData(context.Background(), src, media.Edit{
		Format: media.FormatWebP, Quality: 60, Width: 60, CanvasW: 80, CanvasH: 80,
		Gradient: &media.Gradient{
			Kind:   media.GradientMesh,
			Colors: []string{"#112233", "#445566", "#778899", "#aabbcc"},
		},
	})
	if err != nil || p.MIME != "image/webp" || p.Ext != ".webp" || p.Width != 80 ||
		p.Height != 80 ||
		p.OriginalSize != len(src) ||
		len(p.Data) == 0 {
		t.Fatalf("preview = %+v, %v", p, err)
	}
	if _, err := s.PreviewImageData(context.Background(), []byte("not an image"), media.Edit{Format: media.FormatPNG}); err == nil {
		t.Fatal("a file that is not an image was edited")
	}
}
