package api

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"slices"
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

func TestFindSiteIconsLinksAndFallbacks(t *testing.T) {
	t.Parallel()
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`<link rel="shortcut icon" href="/custom.png">
<link rel="apple-touch-icon" href="/custom.png"><link rel="ICON" href="/favicon.svg">
<link rel="stylesheet" href="/ignored.png">`))
	})
	for _, path := range []string{"/custom.png", "/favicon.svg", "/favicon.png", "/favicon.ico"} {
		mux.HandleFunc(path, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "image/png; charset=binary")
			_, _ = w.Write(iconPNG)
		})
	}
	s, site, live := iconService(t, mux)
	got, err := s.FindSiteIcons(t.Context(), site.ID)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		live + "/custom.png",
		live + "/favicon.svg",
		live + "/favicon.png",
		live + "/favicon.ico",
	}
	urls := make([]string, 0, len(got))
	for _, icon := range got {
		urls = append(urls, icon.URL)
		if icon.Type != "image/png" || icon.Size != len(iconPNG) || icon.TooLarge {
			t.Errorf("FindSiteIcons(%q) candidate = %+v, want small image/png", site.ID, icon)
		}
		if wantData := "data:image/png;base64," + base64.StdEncoding.EncodeToString(iconPNG); icon.Data != wantData {
			t.Errorf("FindSiteIcons(%q) data = %q, want %q", site.ID, icon.Data, wantData)
		}
	}
	if !slices.Equal(urls, want) {
		t.Errorf("FindSiteIcons(%q) URLs = %v, want %v", site.ID, urls, want)
	}
	if sites, err := s.ListSites(); err != nil || sites[0].Icon != "" {
		t.Errorf("FindSiteIcons(%q) stored icon = %+v, %v; want unchanged", site.ID, sites, err)
	}
}

func TestFindSiteIconsSizesAndInline(t *testing.T) {
	t.Parallel()
	inline := "data:image/png;base64," + base64.StdEncoding.EncodeToString(iconPNG)
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`<link rel="icon" href="` + inline + `">
<link rel="icon" href="/large.png"><link rel="icon" href="/huge.png">
<link rel="icon" href="/not-image">`))
	})
	for path, size := range map[string]int{"/large.png": maxIcon + 1, "/huge.png": maxIconAdd + 1} {
		mux.HandleFunc(path, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write([]byte(strings.Repeat("x", size)))
		})
	}
	mux.HandleFunc("/not-image", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<html>not an image</html>"))
	})
	s, site, live := iconService(t, mux)
	got, err := s.FindSiteIcons(t.Context(), site.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("FindSiteIcons(%q) = %d candidates, want inline and large only", site.ID, len(got))
	}
	if got[0].Data != inline || got[0].URL != "inline" {
		t.Errorf("FindSiteIcons(%q) inline = %+v, want %q", site.ID, got[0], inline)
	}
	if got[1].URL != live+"/large.png" || got[1].Size != maxIcon+1 || !got[1].TooLarge {
		t.Errorf(
			"FindSiteIcons(%q) large = %+v, want %d bytes flagged too large",
			site.ID,
			got[1],
			maxIcon+1,
		)
	}
}

func TestSetSiteIconValidation(t *testing.T) {
	t.Parallel()
	_, _, s, site := contentSite(t)
	valid := "data:image/png;base64," + base64.StdEncoding.EncodeToString(iconPNG)
	if got, err := s.SetSiteIcon(site.ID, valid); err != nil || got.Icon != valid {
		t.Fatalf("SetSiteIcon(valid) = %q, %v; want %q, nil", got.Icon, err, valid)
	}
	for _, tt := range []struct{ name, icon string }{
		{name: "nonimage", icon: "data:text/html;base64,PGh0bWw+"},
		{name: "remote", icon: "https://example.com/icon.png"},
		{name: "oversize", icon: "data:image/png;base64," + strings.Repeat("A", maxIconAdd*4/3+65)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := s.SetSiteIcon(site.ID, tt.icon); err == nil {
				t.Errorf("SetSiteIcon(%s) error = nil, want rejection", tt.name)
			}
			if sites, err := s.ListSites(); err != nil || sites[0].Icon != valid {
				t.Errorf(
					"SetSiteIcon(%s) stored icon = %+v, %v; want previous icon kept",
					tt.name,
					sites,
					err,
				)
			}
		})
	}
}
