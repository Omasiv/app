package media

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestS3ListObjects(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.Method != "GET" || r.URL.Path != "/site" || q.Get("prefix") != "media/" ||
			q.Get("list-type") != "2" ||
			q.Get("continuation-token") != "one+/=" ||
			!strings.HasPrefix(r.Header.Get("Authorization"), "AWS4-HMAC-SHA256 ") {
			http.Error(w, "invalid list request", http.StatusBadRequest)
			return
		}
		io.WriteString(
			w,
			"<ListBucketResult><IsTruncated>true</IsTruncated><NextContinuationToken>two+/=</NextContinuationToken><Contents><Key>media/2025/photo.jpg</Key><Size>0</Size></Contents></ListBucketResult>",
		)
	}))
	defer srv.Close()
	s := S3{Endpoint: srv.URL, Bucket: "site", AccessKey: "AK", Secret: testSecret}
	page, err := s.ListObjects(context.Background(), "media/", "one+/=")
	if err != nil {
		t.Fatal(err)
	}
	if page.NextToken != "two+/=" || len(page.Objects) != 1 ||
		page.Objects[0].Key != "media/2025/photo.jpg" ||
		page.Objects[0].Size != 0 {
		t.Fatalf("page = %+v", page)
	}
}

func TestS3ListObjectsReadsLastModified(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(
			w,
			"<ListBucketResult><Contents><Key>a.jpg</Key><Size>1</Size><LastModified>2026-11-02T10:30:00.000Z</LastModified></Contents><Contents><Key>b.jpg</Key><Size>1</Size></Contents></ListBucketResult>",
		)
	}))
	defer srv.Close()
	page, err := S3{
		Endpoint:  srv.URL,
		Bucket:    "site",
		AccessKey: "AK",
		Secret:    testSecret,
	}.ListObjects(
		context.Background(),
		"",
		"",
	)
	if err != nil {
		t.Fatal(err)
	}
	if got := page.Objects[0].LastModified.UTC().Format("2006-01-02T15:04"); got != "2026-11-02T10:30" ||
		!page.Objects[1].LastModified.IsZero() {
		t.Fatalf("objects = %+v", page.Objects)
	}
}
