package bridge

import (
	"testing"

	"github.com/Omasiv/app/core/wire"
)

func TestSearchFindsEntriesAndRefusesBadQueries(t *testing.T) {
	dir := mediaSite(t)
	var page wire.SearchPage
	mustValue(t, Search(dir, "main", "omasiv", "", "", "hello", "", 0), &page)
	if page.Hits == nil {
		t.Fatal("hits must not be null")
	}
	if r := Search(dir, "main", "omasiv", "", "", "hello", `["site"]`, 0); r.Code != "invalid" {
		t.Fatalf("unknown kind: code = %q, want invalid", r.Code)
	}
	if r := Search(dir, "main", "omasiv", "", "", "hello", `not json`, 0); r.Code != "invalid" {
		t.Fatalf("bad kinds JSON: code = %q, want invalid", r.Code)
	}
}
