package bridge

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Omasiv/app/core/wire"
)

func TestReleaseUpdate(t *testing.T) {
	status := http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`[{"tag_name":"v0.2.0","html_url":"https://github.com/Omasiv/app/releases/tag/v0.2.0","assets":[
			{"name":"omasiv-0.2.0-macos.dmg","browser_download_url":"https://github.com/Omasiv/app/releases/download/v0.2.0/omasiv-0.2.0-macos.dmg"}]}]`))
	}))
	t.Cleanup(srv.Close)
	real := releaseAPI
	releaseAPI = srv.URL
	t.Cleanup(func() { releaseAPI = real })

	var update wire.ReleaseUpdate
	mustValue(t, ReleaseUpdate("0.1.0"), &update)
	if update.Version != "0.2.0" || update.Page == "" || update.Download == "" {
		t.Fatalf("update = %+v", update)
	}
	mustValue(t, ReleaseUpdate("0.2.0"), &update)
	if update.Version != "" {
		t.Fatalf("this is the newest, got %+v", update)
	}
	status = http.StatusForbidden
	if r := ReleaseUpdate("0.1.0"); r.Code == "" {
		t.Fatal("a refused check should fail")
	}
}
