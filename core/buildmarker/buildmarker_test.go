package buildmarker

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Omasiv/app/core/repo"
)

const tok = "0123456789abcdef0123456789abcdef"

func TestPathsFollowEachGenerator(t *testing.T) {
	cases := map[string]string{
		"astro":    "public/omasiv-build.json",
		"hugo":     "static/omasiv-build.json",
		"zola":     "static/omasiv-build.json",
		"jekyll":   "omasiv-build.json",
		"eleventy": "src/omasiv-build.11ty.cjs",
	}
	for gen, want := range cases {
		input := ""
		if gen == "eleventy" {
			input = "src"
		}
		got, ok := Path(gen, input)
		if !ok || got != want {
			t.Errorf("Path(%s) = %q, %v; want %q", gen, got, ok, want)
		}
	}
	if _, ok := Path("generic", ""); ok {
		t.Error("a generic site has a marker")
	}
}

func TestNewTokenIsFreshHex(t *testing.T) {
	a, err := NewToken()
	if err != nil {
		t.Fatal(err)
	}
	b, _ := NewToken()
	if len(a) != 32 || a == b || strings.Trim(a, "0123456789abcdef") != "" {
		t.Fatalf("tokens %q, %q", a, b)
	}
}

func TestOwnedOnlyWhileUnedited(t *testing.T) {
	for _, gen := range []string{"astro", "eleventy"} {
		p, _ := Path(gen, ".")
		site := fstest.MapFS{p: {Data: Render(gen, tok)}}
		got, owned, err := Owned(site, gen, p)
		if err != nil || !owned || got != tok {
			t.Fatalf("%s: Owned = %q, %v, %v", gen, got, owned, err)
		}
		site[p] = &fstest.MapFile{Data: append(Render(gen, tok), []byte("// edited\n")...)}
		if _, owned, _ := Owned(site, gen, p); owned {
			t.Fatalf("%s: an edited marker counts as the app's", gen)
		}
	}
	if _, owned, err := Owned(fstest.MapFS{}, "astro", "public/omasiv-build.json"); owned || err != nil {
		t.Fatalf("no marker: owned %v, %v", owned, err)
	}
}

// TestEleventyMarkerParses checks the template is valid JavaScript. It is not built with Eleventy here.
func TestEleventyMarkerParses(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	p := filepath.Join(t.TempDir(), "omasiv-build.11ty.cjs")
	if err := os.WriteFile(p, Render("eleventy", tok), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(node, "--check", p).CombinedOutput(); err != nil {
		t.Fatalf("node --check: %v\n%s", err, out)
	}
}

func liveServer(t *testing.T, body string, status int) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != Served || r.URL.Query().Get("r") == "" {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestLiveCheckStates(t *testing.T) {
	ctx := context.Background()

	same := liveServer(t, `{"build":"`+tok+`"}`, http.StatusOK)
	live, err := Live(ctx, same.Client(), same.URL)
	if err != nil || Check(tok, live, err) != Success {
		t.Fatalf("matching live token: %q, %v -> %s", live, err, Check(tok, live, err))
	}

	other := liveServer(t, `{"build":"ffffffffffffffffffffffffffffffff"}`, http.StatusOK)
	live, err = Live(ctx, other.Client(), other.URL)
	if err != nil || Check(tok, live, err) != Pending {
		t.Fatalf("other live token: %q, %v -> %s", live, err, Check(tok, live, err))
	}

	missing := liveServer(t, "nope", http.StatusOK)
	_, err = Live(ctx, missing.Client(), missing.URL)
	if Check(tok, "", err) != Unknown || repo.CodeOf(err) != repo.CodeNetwork {
		t.Fatalf("no marker in the answer: %v -> %s", err, Check(tok, "", err))
	}

	down := liveServer(t, "", http.StatusInternalServerError)
	_, err = Live(ctx, down.Client(), down.URL)
	if Check(tok, "", err) != Unknown {
		t.Fatalf("site answers 500: %v -> %s", err, Check(tok, "", err))
	}

	if _, err := Live(ctx, nil, "ftp://example.com"); repo.CodeOf(err) != repo.CodeInvalid {
		t.Fatalf("bad address: %v", err)
	}
}
