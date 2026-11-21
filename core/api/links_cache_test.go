package api

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLinkStoreRoundTrip(t *testing.T) {
	dir := t.TempDir()
	st := openLinkStore(dir, "site1")
	res, ign, err := st.Results()
	if err != nil || len(res) != 0 || len(ign) != 0 {
		t.Fatalf("empty: %v %v %v", res, ign, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "linkcache")); !os.IsNotExist(err) {
		t.Fatalf("reading touched the disk: %v", err)
	}
	at := time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC)
	if err := st.Put("https://a.test/", linkResult{Status: "broken", Detail: "404", Checked: at}); err != nil {
		t.Fatal(err)
	}
	if err := st.PutAll(map[string]linkResult{"https://b.test/": {Status: "moved", To: "https://b.test/new", Checked: at}}); err != nil {
		t.Fatal(err)
	}
	res, _, err = openLinkStore(dir, "site1").Results()
	if err != nil || len(res) != 2 || res["https://a.test/"].Detail != "404" ||
		res["https://b.test/"].To != "https://b.test/new" ||
		!res["https://a.test/"].Checked.Equal(at) {
		t.Fatalf("second instance: %+v %v", res, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "linkcache", "site1.json")); err != nil {
		t.Fatal(err)
	}
	des, _ := os.ReadDir(filepath.Join(dir, "linkcache"))
	if len(des) != 1 {
		t.Errorf("leftover files: %v", des)
	}
	if other, _, _ := openLinkStore(dir, "site2").Results(); len(other) != 0 {
		t.Errorf("sites share a cache: %v", other)
	}
}

func TestLinkStoreIgnore(t *testing.T) {
	st := openLinkStore(t.TempDir(), "s")
	if err := st.SetIgnored("https://a.test/", true); err != nil {
		t.Fatal(err)
	}
	if _, ign, _ := st.Results(); !ign["https://a.test/"] {
		t.Fatalf("not ignored: %v", ign)
	}
	if err := st.SetIgnored("https://a.test/", false); err != nil {
		t.Fatal(err)
	}
	if _, ign, _ := st.Results(); len(ign) != 0 {
		t.Fatalf("still ignored: %v", ign)
	}
}

func TestLinkStoreCorruptFileReadsAsEmpty(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "linkcache"), 0o700)
	os.WriteFile(filepath.Join(dir, "linkcache", "s.json"), []byte("{not json"), 0o600)
	st := openLinkStore(dir, "s")
	if res, _, err := st.Results(); err != nil || len(res) != 0 {
		t.Fatalf("corrupt cache: %v %v", res, err)
	}
	if err := st.Put("https://a.test/", linkResult{Status: "ok"}); err != nil {
		t.Fatalf("a corrupt cache must be writable again: %v", err)
	}
}

func TestApplyCache(t *testing.T) {
	now := time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC)
	ext := []Link{
		{URL: "https://ok.test/", Kind: "external"},
		{URL: "https://broken.test/", Kind: "external"},
		{URL: "https://old.test/", Kind: "external"},
		{URL: "https://none.test/", Kind: "external"},
		{URL: "https://ign.test/", Kind: "external"},
		{URL: "https://broken.test/", Kind: "external"}, // a second occurrence
	}
	results := map[string]linkResult{
		"https://ok.test/":     {Status: "ok", Checked: now},
		"https://broken.test/": {Status: "broken", Detail: "404", Checked: now.Add(-time.Hour)},
		"https://old.test/": {
			Status:  "moved",
			Detail:  "301",
			To:      "https://old.test/new",
			Checked: now.Add(-8 * 24 * time.Hour),
		},
		"https://ign.test/": {Status: "unreachable", Detail: "500", Checked: now},
	}
	listed, unchecked := applyCache(ext, results, map[string]bool{"https://ign.test/": true}, now)
	if unchecked != 1 {
		t.Errorf("unchecked = %d", unchecked)
	}
	if len(listed) != 4 {
		t.Fatalf("listed %d: %+v", len(listed), listed)
	}
	by := map[string]Link{}
	for _, l := range listed {
		by[l.URL] = l
	}
	if l := by["https://broken.test/"]; l.Status != "broken" || l.Detail != "404" || l.Stale ||
		l.Ignored {
		t.Errorf("broken: %+v", l)
	}
	if l := by["https://old.test/"]; l.Status != "moved" || l.To != "https://old.test/new" ||
		!l.Stale {
		t.Errorf("old: %+v", l)
	}
	if l := by["https://ign.test/"]; !l.Ignored || l.Status != "unreachable" {
		t.Errorf("ignored: %+v", l)
	}
	if _, ok := by["https://ok.test/"]; ok {
		t.Error("ok link listed")
	}
}
