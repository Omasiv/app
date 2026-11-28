package media

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestReadObjectBounded(t *testing.T) {
	const limit = int64(20 << 20)
	data := make([]byte, limit+1)
	for i := range data {
		data[i] = 'x'
	}
	tooLarge := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.Header.Get("Authorization") == "" {
			t.Errorf(
				"ReadObject request = %s auth=%t, want signed GET",
				r.Method,
				r.Header.Get("Authorization") != "",
			)
		}
		if tooLarge {
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(data)
		} else {
			w.Header().Set("Content-Type", "image/png; charset=binary")
			w.Header().Set("Content-Length", fmt.Sprint(limit))
			_, _ = w.Write(data[:limit])
		}
	}))
	defer server.Close()
	s := S3{
		Endpoint:  server.URL,
		Bucket:    "site",
		PublicURL: "https://cdn.test",
		AccessKey: "AK",
		Secret:    testSecret,
	}
	got, contentType, err := s.ReadObject(context.Background(), "images/a.png", limit)
	if err != nil {
		t.Fatalf("ReadObject(20 MiB) error = %v, want nil", err)
	}
	if int64(len(got)) != limit || contentType != "image/png" {
		t.Errorf(
			"ReadObject result = %d bytes, %q, want %d bytes and image/png",
			len(got),
			contentType,
			limit,
		)
	}
	tooLarge = true
	if _, _, err = s.ReadObject(context.Background(), "images/a.png", limit); err == nil {
		t.Error("ReadObject(20 MiB+1) error = nil, want size limit error")
	}
}

func TestReadObjectBoundsMissingLengthAndCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		_, _ = io.WriteString(w, strings.Repeat("x", 1025))
	}))
	defer server.Close()
	s := S3{Endpoint: server.URL, Bucket: "site", AccessKey: "AK", Secret: testSecret}
	if _, _, err := s.ReadObject(context.Background(), "large.bin", 1024); err == nil {
		t.Fatal("ReadObject(missing Content-Length) error = nil, want size limit error")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, err := s.ReadObject(ctx, "large.bin", 1024); !errors.Is(err, context.Canceled) {
		t.Errorf("ReadObject(canceled) error = %v, want context.Canceled", err)
	}
}

func TestReadObjectBoundsLyingContentLength(t *testing.T) {
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode:    http.StatusOK,
			Header:        make(http.Header),
			Body:          io.NopCloser(strings.NewReader(strings.Repeat("x", 1025))),
			ContentLength: 1,
			Request:       r,
		}, nil
	})}
	s := S3{
		Endpoint:  "https://storage.test",
		Bucket:    "site",
		AccessKey: "AK",
		Secret:    testSecret,
		Client:    client,
	}
	if _, _, err := s.ReadObject(context.Background(), "object.bin", 1024); err == nil {
		t.Fatal("ReadObject(lying Content-Length) error = nil, want size limit error")
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestPutIfAbsentPreservesExistingObject(t *testing.T) {
	stored := []byte("existing bytes")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Errorf("PutIfAbsent method = %s, want PUT", r.Method)
		}
		if r.Header.Get("If-None-Match") != "*" {
			t.Errorf("PutIfAbsent If-None-Match = %q, want *", r.Header.Get("If-None-Match"))
		}
		if !strings.Contains(r.Header.Get("Authorization"), "if-none-match") {
			t.Errorf(
				"PutIfAbsent signed headers = %q, want conditional header signed",
				r.Header.Get("Authorization"),
			)
		}
		body, _ := io.ReadAll(r.Body)
		if r.Header.Get("If-None-Match") == "*" && len(stored) != 0 {
			w.WriteHeader(http.StatusPreconditionFailed)
			return
		}
		stored = body
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	s := S3{
		Endpoint:  server.URL,
		Bucket:    "site",
		PublicURL: "https://cdn.test",
		AccessKey: "AK",
		Secret:    testSecret,
	}
	if _, err := s.PutIfAbsent(context.Background(), "images/a.png", []byte("new bytes"), "image/png"); !errors.Is(
		err,
		ErrObjectExists,
	) {
		t.Fatalf("PutIfAbsent error = %v, want ErrObjectExists", err)
	}
	if string(stored) != "existing bytes" {
		t.Errorf("existing object = %q, want unchanged bytes", stored)
	}
}

func TestObjectTransferRejectsMalformedKeysAndRedactsErrors(t *testing.T) {
	s := S3{
		Endpoint:  "http://127.0.0.1:1",
		Bucket:    "site",
		PublicURL: "https://cdn.test",
		AccessKey: "private-access",
		Secret:    "private-secret",
	}
	for _, key := range []string{"", "/absolute", "../escape", "a/../escape", `a\b`} {
		if _, _, err := s.ReadObject(context.Background(), key, 10); err == nil {
			t.Errorf("ReadObject(%q) error = nil, want invalid key error", key)
		}
		if _, err := s.PutIfAbsent(context.Background(), key, []byte("x"), "text/plain"); err == nil {
			t.Errorf("PutIfAbsent(%q) error = nil, want invalid key error", key)
		}
	}
	_, _, err := s.ReadObject(context.Background(), "safe/key", 10)
	if err == nil || strings.Contains(err.Error(), "private-access") ||
		strings.Contains(err.Error(), "private-secret") ||
		strings.Contains(err.Error(), "safe/key") {
		t.Errorf("ReadObject error = %v, want non-sensitive failure", err)
	}
}

func TestObjectTransfersDoNotFollowRedirects(t *testing.T) {
	redirected := false
	second := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) { redirected = true; w.WriteHeader(http.StatusOK) },
		),
	)
	defer second.Close()
	first := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, second.URL, http.StatusTemporaryRedirect)
	}))
	defer first.Close()
	s := S3{
		Endpoint:  first.URL,
		Bucket:    "site",
		PublicURL: "https://cdn.test",
		AccessKey: "AK",
		Secret:    testSecret,
	}
	if _, _, err := s.ReadObject(context.Background(), "key", 10); err == nil {
		t.Fatal("ReadObject(redirect) error = nil, want refusal")
	}
	if _, err := s.PutIfAbsent(context.Background(), "key", []byte("x"), "text/plain"); err == nil {
		t.Fatal("PutIfAbsent(redirect) error = nil, want refusal")
	}
	if redirected {
		t.Error(
			"object transfer followed redirect, want signed credentials confined to configured endpoint",
		)
	}
}
