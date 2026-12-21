package reader

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Omasiv/app/core/repo"
)

func TestFetchChapters(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/7.json":
			_, _ = w.Write([]byte(`{"version":"1.2.0","chapters":[
{"startTime":300.5,"title":" Maps and Reality "},
{"startTime":0,"title":"Intro","img":"https://x.example/a.jpg"},
{"startTime":120,"title":"Ad","toc":false},
{"startTime":300.5,"title":"Same time"},
{"startTime":-1,"title":"Before"}]}`))
		case "/bad.json":
			_, _ = w.Write([]byte(`<html>`))
		case "/big.json":
			_, _ = w.Write([]byte(`{"chapters":[` + strings.Repeat(" ", maxChapters) + `]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	ctx := context.Background()

	got, err := FetchChapters(ctx, srv.Client(), srv.URL+"/7.json")
	if err != nil {
		t.Fatal(err)
	}
	want := []Chapter{{0, "Intro"}, {300.5, "Maps and Reality"}}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("chapters = %+v", got)
	}

	for _, tc := range []struct {
		path string
		code repo.Code
	}{{"/gone.json", repo.CodeNotFound}, {"/bad.json", repo.CodeInvalid}, {"/big.json", repo.CodeInvalid}} {
		if _, err := FetchChapters(ctx, srv.Client(), srv.URL+tc.path); repo.CodeOf(err) != tc.code {
			t.Errorf("%s: err = %v, want %s", tc.path, err, tc.code)
		}
	}
	if _, err := FetchChapters(ctx, srv.Client(), "ftp://x.example/c.json"); repo.CodeOf(err) != repo.CodeInvalid {
		t.Errorf("ftp: err = %v", err)
	}
}
