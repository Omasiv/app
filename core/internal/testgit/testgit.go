package testgit

import (
	"crypto/subtle"
	"net"
	"net/http"
	"net/http/cgi"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// Server is a smart-HTTP git server over loopback, rooted in a test temp dir.
// It requires the git CLI (for git-http-backend); tests skip if it is missing.
type Server struct {
	t    testing.TB
	root string
	srv  *httptest.Server
	h    http.Handler
	addr string // where srv listens, so Restart can listen there again
	url  string

	mu           sync.Mutex
	user, pass   string // both empty = no sign-in needed
	requests     int
	pushes       int
	authAttempts int
	failPush     bool
}

// New starts a Server that is shut down when the test ends.
func New(t testing.TB) *Server {
	t.Helper()
	execPath, err := exec.Command("git", "--exec-path").Output()
	if err != nil {
		t.Skipf("testgit: git CLI not available: %v", err)
	}
	backend := filepath.Join(strings.TrimSpace(string(execPath)), "git-http-backend")
	if _, err := os.Stat(backend); err != nil {
		t.Skipf("testgit: git-http-backend not found: %v", err)
	}

	root := t.TempDir()
	h := &cgi.Handler{
		Path: backend,
		Env: []string{
			"GIT_PROJECT_ROOT=" + root,
			"GIT_HTTP_EXPORT_ALL=1",
			"GIT_CONFIG_GLOBAL=/dev/null",
			"GIT_CONFIG_NOSYSTEM=1",
		},
		Stderr: logWriter{t},
	}
	s := &Server{t: t, root: root}
	s.h = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.allow(r) {
			w.Header().Set("WWW-Authenticate", `Basic realm="testgit"`)
			http.Error(w, "authentication required", http.StatusUnauthorized)
			return
		}
		isPush := r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/git-receive-pack")
		if isPush {
			s.mu.Lock()
			s.pushes++
			s.mu.Unlock()
		}
		if isPush && s.takeFailPush() {
			http.Error(w, "injected push failure", http.StatusInternalServerError)
			return
		}
		// git-http-backend would treat a signed-in request as a named user;
		// keep its view of every request the same.
		r.Header.Del("Authorization")
		h.ServeHTTP(w, r)
	})
	s.srv = httptest.NewServer(s.h)
	s.addr = s.srv.Listener.Addr().String()
	s.url = s.srv.URL
	t.Cleanup(func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.srv != nil {
			s.srv.Close()
		}
	})
	return s
}

// Stop takes the server off the network: connections to it are refused, as
// with no connection. Restart brings it back at the same address.
func (s *Server) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.srv != nil {
		s.srv.Close()
		s.srv = nil
	}
}

// Restart starts the server again after Stop, at the same address, with its
// repositories as they were.
func (s *Server) Restart() {
	s.t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.srv != nil {
		return
	}
	l, err := net.Listen("tcp", s.addr)
	if err != nil {
		s.t.Fatalf("testgit: restart on %s: %v", s.addr, err)
	}
	srv := httptest.NewUnstartedServer(s.h)
	_ = srv.Listener.Close()
	srv.Listener = l
	srv.Start()
	s.srv = srv
}

// RequireAuth makes the server refuse every request that does not carry this
// basic-auth user and password (401 with a WWW-Authenticate header). Calling
// it again replaces the pair.
func (s *Server) RequireAuth(user, password string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.user, s.pass = user, password
}

// FailNextPush makes the next push (receive-pack POST) fail with HTTP 500
// before it reaches git, so no ref changes.
func (s *Server) FailNextPush() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.failPush = true
}

func (s *Server) takeFailPush() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	f := s.failPush
	s.failPush = false
	return f
}

// Requests returns how many requests the server has received.
func (s *Server) Requests() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.requests
}

// Pushes returns how many pushes (receive-pack POSTs) the server has received.
func (s *Server) Pushes() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.pushes
}

// AuthAttempts returns how many requests carried an Authorization header.
func (s *Server) AuthAttempts() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.authAttempts
}

// allow counts the request and reports whether it may be served. It never
// logs the Authorization header.
func (s *Server) allow(r *http.Request) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.requests++
	if r.Header.Get("Authorization") != "" {
		s.authAttempts++
	}
	if s.user == "" && s.pass == "" {
		return true
	}
	user, pass, ok := r.BasicAuth()
	return ok &&
		subtle.ConstantTimeCompare([]byte(user), []byte(s.user)) == 1 &&
		subtle.ConstantTimeCompare([]byte(pass), []byte(s.pass)) == 1
}

// InitBare creates an empty bare repo named name (default branch main) that
// accepts pushes and partial-clone filters, and returns its clone URL.
func (s *Server) InitBare(name string) string {
	s.t.Helper()
	dir := s.Dir(name)
	s.git("init", "--bare", "--initial-branch=main", dir)
	for _, kv := range [][2]string{
		{"http.receivepack", "true"},
		{"uploadpack.allowFilter", "true"},
		{"uploadpack.allowAnySHA1InWant", "true"},
	} {
		s.git("-C", dir, "config", kv[0], kv[1])
	}
	return s.URL(name)
}

// URL is the clone URL for repo name (which may not exist).
func (s *Server) URL(name string) string { return s.url + "/" + name + ".git" }

// Dir is the on-disk path of bare repo name, for inspecting server state.
func (s *Server) Dir(name string) string { return filepath.Join(s.root, name+".git") }

func (s *Server) git(args ...string) {
	s.t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		s.t.Fatalf("testgit: git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
}

// logWriter routes git-http-backend's stderr into the test log.
type logWriter struct{ t testing.TB }

func (w logWriter) Write(p []byte) (int, error) {
	w.t.Log("git-http-backend: " + strings.TrimSpace(string(p)))
	return len(p), nil
}
