package storage

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/Omasiv/app/core/repo"
)

const testSecret = "SECRET-DO-NOT-LEAK"

// fakeBucket is a minimal S3 that keeps objects in memory and checks the signature header is present.
type fakeBucket struct {
	mu   sync.Mutex
	objs map[string][]byte
	ct   map[string]string
}

func newFakeBucket(t *testing.T) (*fakeBucket, *httptest.Server) {
	t.Helper()
	fb := &fakeBucket{objs: map[string][]byte{}, ct: map[string]string{}}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.Header.Get("Authorization"), "AWS4-HMAC-SHA256 Credential=AK/") {
			http.Error(w, "unsigned", http.StatusForbidden)
			return
		}
		fb.mu.Lock()
		defer fb.mu.Unlock()
		key := strings.TrimPrefix(r.URL.Path, "/site/")
		switch {
		case r.Method == http.MethodGet && r.URL.Query().Get("list-type") == "2":
			_, _ = io.WriteString(w, "<ListBucketResult><IsTruncated>false</IsTruncated>")
			for k, v := range fb.objs {
				if strings.HasPrefix(k, r.URL.Query().Get("prefix")) {
					_, _ = io.WriteString(w, "<Contents><Key>"+k+"</Key><Size>"+strconv.Itoa(len(v))+"</Size></Contents>")
				}
			}
			_, _ = io.WriteString(w, "</ListBucketResult>")
		case r.Method == http.MethodPut:
			if r.Header.Get("If-None-Match") == "*" {
				if _, ok := fb.objs[key]; ok {
					w.WriteHeader(http.StatusPreconditionFailed)
					_, _ = io.WriteString(w, "<Error><Code>PreconditionFailed</Code></Error>")
					return
				}
			}
			body, _ := io.ReadAll(r.Body)
			fb.objs[key] = body
			fb.ct[key] = r.Header.Get("Content-Type")
		case r.Method == http.MethodGet:
			v, ok := fb.objs[key]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				_, _ = io.WriteString(w, "<Error><Code>NoSuchKey</Code></Error>")
				return
			}
			w.Header().Set("Content-Type", fb.ct[key])
			_, _ = w.Write(v)
		case r.Method == http.MethodDelete:
			delete(fb.objs, key)
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	t.Cleanup(srv.Close)
	return fb, srv
}

func bucket(srv *httptest.Server) S3 {
	return S3{Endpoint: srv.URL, Bucket: "site", AccessKey: "AK", Secret: testSecret, PublicURL: "https://cdn.test/"}
}

func TestPutReadDeleteRoundTrip(t *testing.T) {
	_, srv := newFakeBucket(t)
	s := bucket(srv)
	ctx := context.Background()
	url, err := s.Put(ctx, "media/2026/photo.jpg", []byte("jpeg"), "image/jpeg")
	if err != nil {
		t.Fatal(err)
	}
	if url != "https://cdn.test/media/2026/photo.jpg" {
		t.Fatalf("public URL = %s", url)
	}
	got, mt, err := s.Read(ctx, "media/2026/photo.jpg", 1024)
	if err != nil || string(got) != "jpeg" || mt != "image/jpeg" {
		t.Fatalf("Read = %q %q %v", got, mt, err)
	}
	if err := s.Delete(ctx, "media/2026/photo.jpg"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Read(ctx, "media/2026/photo.jpg", 1024); !errors.Is(err, repo.ErrNotFound) {
		t.Fatalf("read after delete = %v, want notFound", err)
	}
}

func TestPutIfAbsentRefusesOverwrite(t *testing.T) {
	_, srv := newFakeBucket(t)
	s := bucket(srv)
	ctx := context.Background()
	if _, err := s.PutIfAbsent(ctx, "a.txt", []byte("1"), "text/plain"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.PutIfAbsent(ctx, "a.txt", []byte("2"), "text/plain"); !errors.Is(err, ErrExists) {
		t.Fatalf("second PutIfAbsent = %v, want ErrExists", err)
	}
	got, _, _ := s.Read(ctx, "a.txt", 16)
	if string(got) != "1" {
		t.Fatalf("object was overwritten: %q", got)
	}
}

func TestListPagesThroughPrefix(t *testing.T) {
	_, srv := newFakeBucket(t)
	s := bucket(srv)
	ctx := context.Background()
	for _, k := range []string{"media/a.jpg", "media/b.jpg", "other.txt"} {
		if _, err := s.Put(ctx, k, []byte("xx"), "text/plain"); err != nil {
			t.Fatal(err)
		}
	}
	page, err := s.List(ctx, "media/", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Objects) != 2 || page.NextToken != "" {
		t.Fatalf("page = %+v", page)
	}
}

func TestReadEnforcesLimitWithoutContentLength(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		_, _ = io.WriteString(w, strings.Repeat("x", 1025))
	}))
	defer srv.Close()
	s := S3{Endpoint: srv.URL, Bucket: "site", AccessKey: "AK", Secret: testSecret}
	if _, _, err := s.Read(context.Background(), "big.bin", 1024); err == nil {
		t.Fatal("Read over the limit returned no error")
	}
}

func TestRefusedKeysAreAuthAndLeakNothing(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = io.WriteString(w, "<Error><Code>AccessDenied</Code></Error>")
	}))
	defer srv.Close()
	s := S3{Endpoint: srv.URL, Bucket: "site", AccessKey: "AK", Secret: testSecret}
	_, err := s.Put(context.Background(), "a.txt", []byte("x"), "text/plain")
	if repo.CodeOf(err) != repo.CodeAuth {
		t.Fatalf("code = %q, want auth (%v)", repo.CodeOf(err), err)
	}
	if strings.Contains(err.Error(), testSecret) {
		t.Fatalf("error leaks the secret: %v", err)
	}
}

func TestAnErrorSaysTheStoragesOwnReasonWithoutTheKeys(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, "<Error><Code>InvalidArgument</Code><Message>Credential access key has\n length 9, should be 32: ACCESSKEY "+testSecret+"</Message></Error>")
	}))
	defer srv.Close()
	s := S3{Endpoint: srv.URL, Bucket: "site", AccessKey: "ACCESSKEY", Secret: testSecret}
	_, err := s.List(context.Background(), "", "")
	if err == nil || !strings.Contains(err.Error(), "InvalidArgument: Credential access key has length 9, should be 32") {
		t.Fatalf("err = %v, want the storage's sentence", err)
	}
	if strings.Contains(err.Error(), testSecret) || strings.Contains(err.Error(), "ACCESSKEY") {
		t.Fatalf("error leaks a key: %v", err)
	}
}

func TestRedirectsAreNotFollowed(t *testing.T) {
	hit := false
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hit = true }))
	defer other.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL+r.URL.Path, http.StatusTemporaryRedirect)
	}))
	defer srv.Close()
	s := S3{Endpoint: srv.URL, Bucket: "site", AccessKey: "AK", Secret: testSecret}
	if _, err := s.Put(context.Background(), "a.txt", []byte("x"), "text/plain"); err == nil {
		t.Fatal("a redirect was accepted as success")
	}
	if hit {
		t.Fatal("the signed request was re-sent to the redirect target")
	}
}

func TestRejectsBadEndpointsAndKeys(t *testing.T) {
	ctx := context.Background()
	bad := []S3{
		{Endpoint: "ftp://x", Bucket: "b"},
		{Endpoint: "https://u:p@x", Bucket: "b"},
		{Endpoint: "https://x?q=1", Bucket: "b"},
	}
	for _, s := range bad {
		if _, err := s.Put(ctx, "a", nil, "text/plain"); repo.CodeOf(err) != repo.CodeInvalid {
			t.Errorf("endpoint %q accepted: %v", s.Endpoint, err)
		}
	}
	s := S3{Endpoint: "https://x.example", Bucket: "b"}
	for _, k := range []string{"", "/abs", "../escape", "a\\b", "a\nb"} {
		if _, err := s.Put(ctx, k, nil, "text/plain"); repo.CodeOf(err) != repo.CodeInvalid {
			t.Errorf("key %q accepted: %v", k, err)
		}
	}
}

func TestKeyFillsDateTemplate(t *testing.T) {
	now := mustTime(t, "2026-11-02T10:30:00Z")
	if got := Key("/media/{year}/{month}/", "p.jpg", now); got != "media/2026/11/p.jpg" {
		t.Fatalf("Key = %q", got)
	}
	if got := Key("", "p.jpg", now); got != "p.jpg" {
		t.Fatalf("Key without prefix = %q", got)
	}
}
