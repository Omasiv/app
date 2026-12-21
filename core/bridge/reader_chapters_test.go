package bridge

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Omasiv/app/core/wire"
)

func TestReaderChapters(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/c.json" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{"version":"1.2.0","chapters":[{"startTime":61.5,"title":"Two"},{"startTime":0,"title":"One"}]}`))
	}))
	defer srv.Close()

	var got []wire.ReaderChapter
	mustValue(t, ReaderChapters(srv.URL+"/c.json"), &got)
	if len(got) != 2 || got[0] != (wire.ReaderChapter{Start: 0, Title: "One"}) || got[1].Start != 61.5 {
		t.Fatalf("chapters = %+v", got)
	}
	if r := ReaderChapters(srv.URL + "/none.json"); r.Code != "notFound" {
		t.Fatalf("missing file: code = %q", r.Code)
	}
}
