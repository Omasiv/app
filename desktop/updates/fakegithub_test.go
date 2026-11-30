package updates

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/updater"
)

// fakeRel is one release the fake GitHub serves: its tag, whether it is a prerelease, and the
// bytes of its one artifact.
type fakeRel struct {
	tag        string
	prerelease bool
	body       []byte
}

// artifactName is the file name for a release. It carries the running platform and architecture,
// so the Wails default asset matcher picks it on any machine the tests run on.
func artifactName(tag string) string {
	return fmt.Sprintf(
		"omasiv_%s_%s_%s.zip",
		strings.TrimPrefix(tag, "v"),
		runtime.GOOS,
		runtime.GOARCH,
	)
}

// fakeGitHub serves the three GitHub paths the updater reads, plus the signature files next to
// each artifact. It runs on a local port, so no test reaches the network.
type fakeGitHub struct {
	t        *testing.T
	srv      *httptest.Server
	releases []fakeRel // newest first
	// sigs maps a request path to the bytes served there, for "<artifact>.sig" files.
	sigs map[string][]byte
	// failAPI makes every API request answer 500 when set.
	failAPI atomic.Bool
	// sigHits counts requests for .sig files.
	sigHits atomic.Int32
	// latestHits receives a value on each request for the latest release, if anyone listens.
	latestHits chan struct{}
	mu         sync.Mutex
}

func newFakeGitHub(t *testing.T, releases ...fakeRel) *fakeGitHub {
	t.Helper()
	f := &fakeGitHub{
		t:          t,
		releases:   releases,
		sigs:       map[string][]byte{},
		latestHits: make(chan struct{}, 16),
	}
	f.srv = httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(f.srv.Close)
	return f
}

// signWith stores a signature for the artifact of tag, as the release workflow would publish it.
func (f *fakeGitHub) signWith(tag string, sig []byte) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sigs[f.sigPath(tag)] = sig
}

// withdraw removes every release, as if none had been published.
func (f *fakeGitHub) withdraw() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.releases = nil
}

func (f *fakeGitHub) sigPath(tag string) string {
	return "/omasiv/app/releases/download/" + tag + "/" + artifactName(tag) + ".sig"
}

// releaseJSON is the GitHub API shape the provider reads.
type releaseJSON struct {
	TagName    string      `json:"tag_name"`
	Name       string      `json:"name"`
	Body       string      `json:"body"`
	Prerelease bool        `json:"prerelease"`
	Draft      bool        `json:"draft"`
	HTMLURL    string      `json:"html_url"`
	Assets     []assetJSON `json:"assets"`
}

type assetJSON struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	ContentType string `json:"content_type"`
	Size        int64  `json:"size"`
	URL         string `json:"url"`
}

func (f *fakeGitHub) releaseFor(rel fakeRel) releaseJSON {
	name := artifactName(rel.tag)
	return releaseJSON{
		TagName:    rel.tag,
		Name:       "omasiv " + rel.tag,
		Body:       "Notes for " + rel.tag,
		Prerelease: rel.prerelease,
		HTMLURL:    f.srv.URL + "/omasiv/app/releases/tag/" + rel.tag,
		Assets: []assetJSON{
			{
				ID:          1,
				Name:        name,
				ContentType: "application/zip",
				Size:        int64(len(rel.body)),
				URL:         f.srv.URL + "/assets/" + name,
			},
			{
				ID:          2,
				Name:        "SHA256SUMS",
				ContentType: "text/plain",
				Size:        1,
				URL:         f.srv.URL + "/assets/SHA256SUMS",
			},
		},
	}
}

func (f *fakeGitHub) serve(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	path := r.URL.Path
	switch {
	case strings.HasSuffix(path, ".sig"):
		f.sigHits.Add(1)
		sig, ok := f.sigs[path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(sig)
	case path == "/repos/omasiv/app/releases/latest":
		f.notifyLatest()
		if f.failAPI.Load() {
			http.Error(w, "boom", http.StatusInternalServerError)
			return
		}
		for _, rel := range f.releases {
			if !rel.prerelease {
				writeJSON(w, f.releaseFor(rel))
				return
			}
		}
		http.NotFound(w, r)
	case path == "/repos/omasiv/app/releases":
		if f.failAPI.Load() {
			http.Error(w, "boom", http.StatusInternalServerError)
			return
		}
		out := make([]releaseJSON, 0, len(f.releases))
		for _, rel := range f.releases {
			out = append(out, f.releaseFor(rel))
		}
		writeJSON(w, out)
	case path == "/assets/SHA256SUMS":
		var b strings.Builder
		for _, rel := range f.releases {
			fmt.Fprintf(&b, "%s  %s\n", digestHex(rel.body), artifactName(rel.tag))
		}
		_, _ = w.Write([]byte(b.String()))
	case strings.HasPrefix(path, "/assets/"):
		name := strings.TrimPrefix(path, "/assets/")
		for _, rel := range f.releases {
			if artifactName(rel.tag) == name {
				_, _ = w.Write(rel.body)
				return
			}
		}
		http.NotFound(w, r)
	default:
		http.NotFound(w, r)
	}
}

func (f *fakeGitHub) notifyLatest() {
	select {
	case f.latestHits <- struct{}{}:
	default:
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func digestHex(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}

// newTestKey returns a signing key pair for a test.
func newTestKey(t *testing.T) (ed25519.PrivateKey, ed25519.PublicKey) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	return priv, pub
}

// fakeHost records what the updater and the service emit, and never opens a window.
type fakeHost struct {
	mu     sync.Mutex
	events []recorded
	quits  atomic.Int32
}

type recorded struct {
	name string
	data any
}

func (h *fakeHost) Emit(name string, data ...any) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	var payload any
	if len(data) > 0 {
		payload = data[0]
	}
	h.events = append(h.events, recorded{name, payload})
	return true
}

func (h *fakeHost) OnEvent(string, func(any)) func() { return func() {} }

func (h *fakeHost) OpenWindow(updater.WindowOptions) updater.WindowHandle { return nil }

func (h *fakeHost) Quit() { h.quits.Add(1) }

// emitted returns the names of the events recorded so far, in order.
func (h *fakeHost) emitted() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	names := make([]string, 0, len(h.events))
	for _, e := range h.events {
		names = append(names, e.name)
	}
	return names
}

// waitFor polls cond until it holds or the test times out.
func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}
