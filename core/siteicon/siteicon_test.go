package siteicon

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

var png = append([]byte("\x89PNG\r\n\x1a\n"), bytes.Repeat([]byte{0}, 64)...)

func serve(t *testing.T, files map[string]string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, ok := files[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestFindListsThePagesIconsThenTheUsualOnes(t *testing.T) {
	srv := serve(t, map[string]string{
		"/": `<html><head>
			<link rel="icon" href="/small.png" sizes="16x16">
			<link rel="icon" href="/logo.svg" type="image/svg+xml">
			<link rel="icon" href="/dark.png" media="(prefers-color-scheme: dark)">
			<link rel="apple-touch-icon" href="/touch.png">
			<link rel="icon" href="/big.png" sizes="16x16 64x64">
		</head></html>`,
		"/small.png": string(png), "/touch.png": string(png), "/big.png": string(png),
		"/favicon.ico": string(png), "/logo.svg": "<svg/>", "/dark.png": string(png),
	})
	got, err := Find(context.Background(), srv.Client(), srv.URL+"/")
	if err != nil {
		t.Fatal(err)
	}
	var urls []string
	for _, c := range got {
		urls = append(urls, c.URL[len(srv.URL):])
		if c.Type != "image/png" || c.TooLarge || len(c.Data) != len(png) {
			t.Errorf("%s = %s, %d bytes, too large %v", c.URL, c.Type, len(c.Data), c.TooLarge)
		}
	}
	want := []string{"/touch.png", "/big.png", "/small.png", "/favicon.ico"}
	if len(urls) != len(want) {
		t.Fatalf("icons = %v, want %v", urls, want)
	}
	for i := range want {
		if urls[i] != want[i] {
			t.Fatalf("icons = %v, want %v", urls, want)
		}
	}
}

func TestFindMarksALargeIconAndSkipsWhatIsNotAnImage(t *testing.T) {
	large := string(append(png, bytes.Repeat([]byte{1}, MaxKept)...))
	srv := serve(t, map[string]string{
		"/":            `<link rel="icon" href="/page.html">`,
		"/page.html":   "<html>not an icon</html>",
		"/favicon.png": large,
	})
	got, err := Find(context.Background(), srv.Client(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || !got[0].TooLarge {
		t.Fatalf("icons = %+v, want only the large favicon, marked", got)
	}
	empty := serve(t, map[string]string{"/": "<html></html>"})
	if _, err := Find(context.Background(), empty.Client(), empty.URL); err == nil {
		t.Fatal("a site with no icon should be an error")
	}
	if _, err := Find(context.Background(), empty.Client(), "ftp://x"); err == nil {
		t.Fatal("a live address that is not http should be refused")
	}
}
