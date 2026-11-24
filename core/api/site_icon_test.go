package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/secrets"
)

var iconPNG = []byte("\x89PNG\r\n\x1a\nfake")

func iconService(t *testing.T, h http.Handler) (*Service, SiteSummary, string) {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	_, url := seedFiles(t, contentFiles)
	s, err := New(
		t.TempDir(),
		secrets.NewMemory(),
		Options{LinkClient: srv.Client(), AllowLocalLinks: true},
	)
	if err != nil {
		t.Fatal(err)
	}
	site, err := s.AddSite(context.Background(), url, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetLiveURL(site.ID, srv.URL+"/"); err != nil {
		t.Fatal(err)
	}
	return s, site, srv.URL
}

func TestRefreshSiteIconFromLinkTag(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(
			[]byte(`<html><head><link rel="shortcut icon" href="/img/i.png"></head></html>`),
		)
	})
	mux.HandleFunc("/img/i.png", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(iconPNG)
	})
	s, site, _ := iconService(t, mux)
	got, err := s.RefreshSiteIcon(context.Background(), site.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(got.Icon, "data:image/png;base64,") {
		t.Fatalf("icon = %q", got.Icon)
	}
	if sites, _ := s.ListSites(); sites[0].Icon != got.Icon {
		t.Fatal("the icon was not kept")
	}
}

func TestRefreshSiteIconFallsBackToFaviconIco(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/favicon.ico" {
			w.Header().Set("Content-Type", "image/x-icon")
			_, _ = w.Write([]byte{0, 0, 1, 0})
			return
		}
		_, _ = w.Write([]byte(`<html><head></head></html>`))
	})
	s, site, _ := iconService(t, mux)
	got, err := s.RefreshSiteIcon(context.Background(), site.ID)
	if err != nil || !strings.HasPrefix(got.Icon, "data:image/x-icon;base64,") {
		t.Fatalf("icon = %q, %v", got.Icon, err)
	}
}

func TestRefreshSiteIconNotAnImage(t *testing.T) {
	s, site, _ := iconService(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`<html></html>`))
	}))
	if got, err := s.RefreshSiteIcon(context.Background(), site.ID); err == nil || got.Icon != "" {
		t.Fatalf("icon = %q, %v; want an error and no icon", got.Icon, err)
	}
}

func TestSetSiteName(t *testing.T) {
	_, _, s, site := contentSite(t)
	if err := s.SetSiteName(site.ID, "  My blog  "); err != nil {
		t.Fatal(err)
	}
	if sites, _ := s.ListSites(); sites[0].Name != "My blog" {
		t.Fatalf("name = %q", sites[0].Name)
	}
	if err := s.SetSiteName(site.ID, " "); err == nil {
		t.Fatal("an empty name was accepted")
	}
}
