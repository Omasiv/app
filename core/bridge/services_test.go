package bridge

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Omasiv/app/core/internal/fakepds"
	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/wire"
)

const (
	storageKey    = "AKIA-DO-NOT-LEAK"
	storageSecret = "SECRET-DO-NOT-LEAK"
)

// storageServer is an https object storage that gives every request the same answer. It returns the requests it saw.
func storageServer(t *testing.T, status int, body string) (*httptest.Server, *[]*http.Request) {
	t.Helper()
	var seen []*http.Request
	ts := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r)
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(ts.Close)
	prev := newS3HTTP
	newS3HTTP = func() *http.Client { return ts.Client() }
	t.Cleanup(func() { newS3HTTP = prev })
	return ts, &seen
}

func TestStorageTestReadsTheFirstPage(t *testing.T) {
	ts, seen := storageServer(t, 200, "<ListBucketResult><IsTruncated>true</IsTruncated><NextContinuationToken>n</NextContinuationToken></ListBucketResult>")
	if r := StorageTest(ts.URL, "auto", storageKey, storageSecret, "photos"); r.Code != "" {
		t.Fatalf("%s: %s", r.Code, r.Message)
	}
	if len(*seen) != 1 {
		t.Fatalf("%d requests, want 1", len(*seen))
	}
	r := (*seen)[0]
	if r.Method != http.MethodGet || r.URL.Query().Get("list-type") != "2" || !strings.Contains(r.URL.Path, "photos") {
		t.Errorf("request = %s %s", r.Method, r.URL)
	}
	if !strings.Contains(r.Header.Get("Authorization"), "/auto/s3/") {
		t.Error("the request is not signed for the region")
	}
}

func TestStorageTestFailures(t *testing.T) {
	check := func(name string, r *Reply, code string) {
		t.Helper()
		if r.Code != code {
			t.Errorf("%s: code %q (%s), want %q", name, r.Code, r.Message, code)
		}
		if strings.Contains(r.Message, storageKey) || strings.Contains(r.Message, storageSecret) {
			t.Errorf("%s: the message holds a key", name)
		}
	}
	for status, code := range map[int]string{403: wire.CodeAuth, 404: wire.CodeNotFound, 500: wire.CodeNetwork} {
		ts, _ := storageServer(t, status, "<Error><Code>Nope</Code></Error>")
		check(http.StatusText(status), StorageTest(ts.URL, "", storageKey, storageSecret, "photos"), code)
	}
	ts, seen := storageServer(t, 200, "")
	check("http", StorageTest("http://s3.example.com", "", storageKey, storageSecret, "photos"), wire.CodeInvalid)
	check("no bucket", StorageTest(ts.URL, "", storageKey, storageSecret, " "), wire.CodeInvalid)
	check("no key", StorageTest(ts.URL, "", "", storageSecret, "photos"), wire.CodeInvalid)
	check("no secret", StorageTest(ts.URL, "", storageKey, "", "photos"), wire.CodeInvalid)
	if len(*seen) != 0 {
		t.Errorf("%d requests were sent for refused input", len(*seen))
	}
	ts.Close()
	check("closed", StorageTest(ts.URL, "", storageKey, storageSecret, "photos"), wire.CodeNetwork)
}

const otherDID = "did:plc:zzzzzzzzzzzzzzzzzzzzzzzz"

func servicesOf(t *testing.T, change func(fstest.MapFS)) wire.SiteServices {
	t.Helper()
	files := readFiles()
	change(files)
	dir := cloneFor(t, readSite(t, testgit.New(t), files))
	var got wire.SiteServices
	mustValue(t, SiteServices(dir, "main", "omasiv"), &got)
	return got
}

// Settings that are not on the device yet are not fetched, and are not reported as no accounts.
func TestSiteServicesUsesNoNetwork(t *testing.T) {
	files := readFiles()
	set(files, "bluesky.yml", bskyFile)
	srv := testgit.New(t)
	url, dir := readSite(t, srv, files), filepath.Join(t.TempDir(), "clone.git")
	// A clone that holds no file contents, with the branches where the core keeps them.
	for _, args := range [][]string{
		{"clone", "-q", "--bare", "--filter=blob:none", url, dir},
		{"-C", dir, "fetch", "-q", "--filter=blob:none", "origin", "+refs/heads/*:refs/remotes/origin/*"},
	} {
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	before := srv.Requests()
	if r := SiteServices(dir, "main", "omasiv"); r.Code != wire.CodeBlobNotLocal {
		t.Fatalf("code %q (%s), want blobNotLocal", r.Code, r.Message)
	}
	if n := srv.Requests() - before; n != 0 {
		t.Errorf("%d network requests, want none", n)
	}
}

func set(files fstest.MapFS, name, text string) {
	files[".omasiv/"+name] = &fstest.MapFile{Data: []byte(text)}
}

func TestSiteServicesNamesTheAccounts(t *testing.T) {
	all := func(did string) func(fstest.MapFS) {
		return func(f fstest.MapFS) {
			set(f, "bluesky.yml", bskyFile)
			set(f, "atproto.yml", "did: "+did+"\npublication: at://"+did+"/site.standard.publication/3lwaaaaaaaa2a\nurl: https://example.com\nkey: standard\ncollections:\n  posts:\n    publish: explicit\n    url: /blog/{slug}/\n")
			set(f, "fediverse.yml", "acct: sid\ninstance: https://social.example\nurl: https://example.com/\ncollections:\n  posts:\n    post: explicit\n    url: /blog/{slug}/\n    template: \"{title} {url}\"\n    visibility: public\n")
			set(f, "micropub.yml", "endpoint: https://blog.example/micropub\nurl: https://example.com/\ncollections:\n  posts:\n    post: explicit\n    url: /blog/{slug}/\n    template: \"{title} {url}\"\n")
			set(f, "devto.yml", "account: sid\nurl: https://example.com\nkey: devto\ncollections:\n  posts:\n    post: explicit\n    url: /blog/{slug}/\n")
		}
	}
	got := servicesOf(t, all(otherDID))
	if want := []string{fakepds.DID, otherDID}; !slices.Equal(got.Bluesky, want) {
		t.Errorf("bluesky = %v, want %v", got.Bluesky, want)
	}
	if got.Fediverse != "sid@social.example" || got.Micropub != "https://blog.example/micropub" || got.Devto != "sid" {
		t.Errorf("got %+v", got)
	}
	if got := servicesOf(t, all(fakepds.DID)); !slices.Equal(got.Bluesky, []string{fakepds.DID}) {
		t.Errorf("the same account twice: %v", got.Bluesky)
	}
}

func TestSiteServicesWithoutOrWithBrokenSettings(t *testing.T) {
	none := servicesOf(t, func(fstest.MapFS) {})
	if len(none.Bluesky) != 0 || none.Fediverse+none.Micropub+none.Devto != "" {
		t.Errorf("no settings: %+v", none)
	}
	broken := servicesOf(t, func(f fstest.MapFS) {
		set(f, "bluesky.yml", "did: [\n")
		set(f, "devto.yml", "account: sid\nurl: https://example.com\nkey: devto\ncollections:\n  posts:\n    post: explicit\n    url: /blog/{slug}/\n")
	})
	if len(broken.Bluesky) != 0 || broken.Devto != "sid" {
		t.Errorf("broken settings: %+v", broken)
	}
}
