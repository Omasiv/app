package media

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestFileName(t *testing.T) {
	taken := map[string]bool{"photo.jpg": true, "photo-2.jpg": true}
	exists := func(n string) bool { return taken[n] }
	for in, want := range map[string]string{
		"Photo.JPG":            "photo-3.jpg",
		"My Holiday (1).jpeg":  "my-holiday-1.jpg",
		"Crème Brûlée.png":     "creme-brulee.jpg",
		`C:\Users\me\shot.png`: "shot.jpg",
		"日本.png":               "image.jpg",
		"../../etc/passwd.jpg": "passwd.jpg",
	} {
		if got := FileName(in, ".jpg", exists); got != want {
			t.Errorf("FileName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestLFSTracked(t *testing.T) {
	attrs := []byte(
		"# comment\n*.psd filter=lfs diff=lfs merge=lfs -text\nstatic/images/** filter=lfs diff=lfs\nstatic/images/small/** -filter\n/docs/*.pdf filter=lfs\nraw/ filter=lfs\n",
	)
	for p, want := range map[string]bool{
		"art/cover.psd":             true,
		"cover.psd":                 true,
		"static/images/a.jpg":       true,
		"static/images/2026/a.jpg":  true,
		"static/images/small/a.jpg": false,
		"static/other/a.jpg":        false,
		"docs/a.pdf":                true,
		"docs/sub/a.pdf":            false,
		"raw/a.jpg":                 false,
	} {
		if got := LFSTracked(attrs, p); got != want {
			t.Errorf("LFSTracked(%q) = %v, want %v", p, got, want)
		}
	}
	if LFSTracked(nil, "a.jpg") {
		t.Error("no .gitattributes tracks nothing")
	}
}

// AWS's documented example: GET Object with a Range header
// (docs.aws.amazon.com, "Signature Calculations for the Authorization Header").
func TestSigV4AWSExample(t *testing.T) {
	req, _ := http.NewRequest(
		http.MethodGet,
		"https://examplebucket.s3.amazonaws.com/test.txt",
		nil,
	)
	req.Header.Set("Range", "bytes=0-9")
	req.Header.Set(
		"X-Amz-Content-Sha256",
		"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
	)
	req.Header.Set("X-Amz-Date", "20130524T000000Z")
	got := authorization(
		req,
		"AKIAIOSFODNN7EXAMPLE",
		"wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY",
		"us-east-1",
		"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
		time.Date(2013, 5, 24, 0, 0, 0, 0, time.UTC),
	)
	want := "AWS4-HMAC-SHA256 Credential=AKIAIOSFODNN7EXAMPLE/20130524/us-east-1/s3/aws4_request, SignedHeaders=host;range;x-amz-content-sha256;x-amz-date, Signature=f0e8bdb87c964420e857bd35b5d6ed310bd44f0170aba48dd91039c6036bdb41"
	if got != want {
		t.Fatalf("authorization =\n%s\nwant\n%s", got, want)
	}
}

const testSecret = "sEcReT/KEY+do-not-print"

func TestS3Put(t *testing.T) {
	var gotPath, gotAuth, gotType string
	var gotBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotAuth, gotType = r.URL.EscapedPath(), r.Header.Get(
			"Authorization",
		), r.Header.Get(
			"Content-Type",
		)
		gotBody, _ = io.ReadAll(r.Body)
		if r.Method != http.MethodPut || r.Header.Get("X-Amz-Content-Sha256") == "" {
			w.WriteHeader(400)
		}
	}))
	defer srv.Close()
	now := time.Date(2026, 11, 17, 10, 0, 0, 0, time.UTC)
	s := S3{
		Endpoint:  srv.URL,
		Bucket:    "site",
		Region:    "auto",
		PublicURL: "https://img.example.com/",
		AccessKey: "AK",
		Secret:    testSecret,
		Now:       func() time.Time { return now },
	}
	key := Key("{year}/{month}", "my photo.jpg", now)
	u, err := s.Put(context.Background(), key, []byte("jpegbytes"), "image/jpeg")
	if err != nil {
		t.Fatal(err)
	}
	if u != "https://img.example.com/2026/11/my%20photo.jpg" ||
		gotPath != "/site/2026/11/my%20photo.jpg" ||
		gotType != "image/jpeg" ||
		string(gotBody) != "jpegbytes" {
		t.Fatalf("url %q path %q type %q body %q", u, gotPath, gotType, gotBody)
	}
	if !strings.HasPrefix(
		gotAuth,
		"AWS4-HMAC-SHA256 Credential=AK/20261117/auto/s3/aws4_request, SignedHeaders=content-type;host;x-amz-content-sha256;x-amz-date, Signature=",
	) {
		t.Fatalf("auth = %q", gotAuth)
	}
}

func TestS3ErrorsHideSecrets(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(403)
		io.WriteString(
			w,
			"<Error><Code>SignatureDoesNotMatch</Code><StringToSign>"+r.Header.Get(
				"Authorization",
			)+"</StringToSign></Error>",
		)
	}))
	s := S3{
		Endpoint:  srv.URL,
		Bucket:    "site",
		PublicURL: "https://p",
		AccessKey: "AKSECRETID",
		Secret:    testSecret,
	}
	_, err := s.Put(context.Background(), "a.jpg", []byte("x"), "image/jpeg")
	srv.Close()
	_, err2 := s.Put(context.Background(), "a.jpg", []byte("x"), "image/jpeg") // server gone
	for _, e := range []error{err, err2} {
		if !errors.Is(e, ErrS3) {
			t.Fatalf("err = %v, want ErrS3", e)
		}
		for _, secret := range []string{testSecret, "AKSECRETID", "Signature="} {
			if strings.Contains(e.Error(), secret) {
				t.Fatalf("error leaks %q: %v", secret, e)
			}
		}
	}
	if !strings.Contains(err.Error(), "403 SignatureDoesNotMatch") {
		t.Fatalf("err = %v", err)
	}
}
