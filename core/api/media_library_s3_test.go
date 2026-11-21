package api

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListMediaS3Fallback(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("prefix") != "media/" || q.Get("continuation-token") != "" {
			http.Error(w, "unavailable", http.StatusForbidden)
			return
		}
		io.WriteString(
			w,
			"<ListBucketResult><IsTruncated>true</IsTruncated><NextContinuationToken>next</NextContinuationToken><Contents><Key>media/2025/01/old.jpg</Key><Size>17</Size></Contents><Contents><Key>media/other/file.jpg</Key><Size>16</Size></Contents></ListBucketResult>",
		)
	}))
	defer srv.Close()

	cfg := "media:\n  storage: s3\n  s3:\n    bucket: site\n    publicUrl: https://img.example.com\n    prefix: 'media/{year}/{month}'\n"
	s, site, _, _ := mediaSite(t, cfg, map[string]string{
		helloPath: "+++\ntitle = 'Hello'\n+++\n![Photo](https://img.example.com/media/2026/11/current.jpg)",
	})
	x, err := s.AddStorage(
		AddStorageRequest{Label: "Test", Endpoint: srv.URL, AccessKey: "AKTEST", Secret: "secret"},
	)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.BindStorage(site.ID, "default", x.ID); err != nil {
		t.Fatal(err)
	}
	page, err := s.ListMedia(context.Background(), site.ID, MediaQuery{})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.TargetStatuses) != 1 || page.TargetStatuses[0].Complete || len(page.Items) != 2 {
		t.Fatalf("inventory = %+v", page)
	}
	old, current := page.Items[0], page.Items[1]
	if old.Key != "media/2025/01/old.jpg" || old.Size == nil || *old.Size != 17 || !old.Exists {
		t.Fatalf("listed asset = %+v", old)
	}
	if current.Key != "media/2026/11/current.jpg" || current.Exists || current.Size != nil ||
		len(current.Usage) != 1 {
		t.Fatalf("reference-only asset = %+v", current)
	}
}

func TestInvalidMediaPublicURL(t *testing.T) {
	cfg := "media:\n  storage: s3\n  s3:\n    bucket: site\n    publicUrl: 'https://%'\n    prefix: media\n"
	s, site, _, _ := mediaSite(t, cfg, nil)
	page, err := s.ListMedia(context.Background(), site.ID, MediaQuery{})
	if err != nil || len(page.TargetStatuses) != 1 ||
		page.TargetStatuses[0].Reason != "invalid public URL" {
		t.Fatalf("inventory = %+v, %v", page, err)
	}
}
