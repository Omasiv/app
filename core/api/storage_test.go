package api

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	testAccessKey = "AKIAEXAMPLEKEY1234"
	testSecret    = "s3cr3t-never-on-disk"
)

func addTestStorage(t *testing.T, s *Service, label string) StorageIdentity {
	t.Helper()
	x, err := s.AddStorage(
		AddStorageRequest{
			Label:     label,
			Endpoint:  "https://acc.r2.cloudflarestorage.com/",
			Region:    "auto",
			AccessKey: testAccessKey,
			Secret:    testSecret,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	return x
}

func TestStorageIdentities(t *testing.T) {
	store := newFakeStore()
	dir := t.TempDir()
	s := newServiceWith(t, dir, store)
	x := addTestStorage(t, s, " My R2 ")
	if x.Label != "My R2" || x.Endpoint != "https://acc.r2.cloudflarestorage.com" ||
		x.Kind != StorageKindS3 ||
		x.AccessKeyHint != "1234" {
		t.Fatalf("added = %+v", x)
	}
	if k, ok := s.storageKeys(x.ID); !ok || k.AccessKey != testAccessKey || k.Secret != testSecret {
		t.Fatalf("keys = %+v, %v", k, ok)
	}

	for name, req := range map[string]AddStorageRequest{
		"no label":    {Endpoint: "https://e", AccessKey: "a", Secret: "b"},
		"no endpoint": {Label: "x", AccessKey: "a", Secret: "b"},
		"ftp":         {Label: "x", Endpoint: "ftp://e", AccessKey: "a", Secret: "b"},
		"no secret":   {Label: "x", Endpoint: "https://e", AccessKey: "a"},
	} {
		if _, err := s.AddStorage(req); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}

	label, ak := "Work R2", "AKIANEWKEY9999"
	if _, err := s.UpdateStorage(x.ID, StorageUpdate{AccessKey: &ak}); err == nil {
		t.Error("an access key without a secret was accepted")
	}
	sec := "new-secret"
	got, err := s.UpdateStorage(x.ID, StorageUpdate{Label: &label, AccessKey: &ak, Secret: &sec})
	if err != nil || got.Label != "Work R2" || got.AccessKeyHint != "9999" {
		t.Fatalf("update = %+v, %v", got, err)
	}
	if k, _ := s.storageKeys(x.ID); k.Secret != "new-secret" {
		t.Fatal("keys were not replaced")
	}

	// It survives a restart.
	s2 := newServiceWith(t, dir, store)
	if list, _ := s2.ListStorage(); len(list) != 1 || list[0].Label != "Work R2" {
		t.Fatalf("after restart: %+v", list)
	}

	if err := s.RemoveStorage(x.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Get(storageSecretKey(x.ID)); err == nil {
		t.Error("keys outlived the identity")
	}
	if err := s.RemoveStorage(x.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("second remove: %v", err)
	}
}

func TestRemoveStorageInUse(t *testing.T) {
	s := newServiceWith(t, t.TempDir(), newFakeStore())
	x := addTestStorage(t, s, "R2")
	s.sites["s1"] = SiteSummary{
		ID:              "s1",
		Name:            "Blog",
		StorageBindings: map[string]string{"covers": x.ID},
	}
	s.sites["s2"] = SiteSummary{
		ID:              "s2",
		Name:            "Docs",
		StorageBindings: map[string]string{"default": x.ID},
	}
	err := s.RemoveStorage(x.ID)
	if !errors.Is(err, ErrStorageInUse) || !strings.Contains(err.Error(), "Blog, Docs") {
		t.Fatalf("remove in use = %v", err)
	}
}

func TestStorageIdentityNoSecretsOnDisk(t *testing.T) {
	dir := t.TempDir()
	s := newServiceWith(t, dir, newFakeStore())
	x := addTestStorage(t, s, "R2")
	s.mu.Lock()
	s.sites["s1"] = SiteSummary{
		ID:              "s1",
		Name:            "Blog",
		StorageBindings: map[string]string{"default": x.ID},
	}
	err := saveSites(dir, s.sites)
	s.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	_ = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, _ := os.ReadFile(p)
		if strings.Contains(string(b), testAccessKey) || strings.Contains(string(b), testSecret) {
			t.Errorf("%s holds a key", p)
		}
		return nil
	})
}

func TestStaleBindingDoesNotBlockRemoval(t *testing.T) {
	s, site, _, _ := mediaSite(t, repoMediaYAML, nil)
	x := addTestStorage(t, s, "R2")
	s.mu.Lock()
	sc := s.sites[site.ID]
	sc.StorageBindings = map[string]string{"renamed-away": x.ID}
	s.sites[site.ID] = sc
	s.mu.Unlock()
	if err := s.BindStorage(site.ID, "renamed-away", ""); err != nil {
		t.Fatalf("unbinding a target gone from the config: %v", err)
	}
	if err := s.RemoveStorage(x.ID); err != nil {
		t.Fatal(err)
	}
}

func TestAuthorValidation(t *testing.T) {
	s := newServiceWith(t, t.TempDir(), newFakeStore())
	s.accounts["a"] = Account{ID: "a", Host: "git.example.com", Label: "work"}
	for _, u := range []AccountUpdate{
		{AuthorName: ptr("Sid <sid@example.com>")},
		{AuthorName: ptr("Sid\x00")},
		{AuthorEmail: ptr("sid@exa\rmple.com")},
		{Label: ptr("work\nx")},
	} {
		if _, err := s.UpdateAccount("a", u); err == nil {
			t.Errorf("accepted %+v", u)
		}
	}
	got := commitAuthor(
		&Account{Host: "h", Label: "x", AuthorName: "A <b>\n", AuthorEmail: "c@d>"},
		s.now(),
	)
	if got.Name != "A b" || got.Email != "c@d" {
		t.Fatalf("author = %+v", got)
	}
}

func ptr(s string) *string { return &s }

func TestCheckStorage(t *testing.T) {
	var wrote bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/photos":
			io.WriteString(w, "<ListBucketResult></ListBucketResult>")
		case r.Method == http.MethodPut && strings.HasPrefix(r.URL.Path, "/photos/"):
			wrote = true
		default:
			http.Error(w, "no", http.StatusForbidden)
		}
	}))
	defer srv.Close()
	s := newServiceWith(t, t.TempDir(), newFakeStore())
	x, err := s.AddStorage(
		AddStorageRequest{
			Label:     "R2",
			Endpoint:  srv.URL,
			Region:    "auto",
			AccessKey: testAccessKey,
			Secret:    testSecret,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.CheckStorage(context.Background(), x.ID, "photos")
	if err != nil || !got.OK || !wrote {
		t.Fatalf("check = %+v, %v, wrote %v", got, err, wrote)
	}
	// A bucket the server refuses is an answer, not an error, and never shows the secret.
	got, err = s.CheckStorage(context.Background(), x.ID, "other")
	if err != nil || got.OK || got.Detail == "" || strings.Contains(got.Detail, testSecret) {
		t.Fatalf("refused check = %+v, %v", got, err)
	}
	if _, err := s.CheckStorage(context.Background(), x.ID, " "); err == nil {
		t.Error("an empty bucket was accepted")
	}
	if _, err := s.CheckStorage(context.Background(), "nope", "photos"); err == nil {
		t.Error("an unknown storage was accepted")
	}
}
