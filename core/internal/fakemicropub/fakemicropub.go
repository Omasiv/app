// Package fakemicropub is an in-process Micropub endpoint for tests (hard rule
// 7): the config query and form-encoded entry creation with a bearer token,
// answered with 201 and a Location header. Every request to its host is served
// through Client's transport; nothing touches the network.
package fakemicropub

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
)

const (
	// Host and URL of the one test endpoint.
	Host = "micro.example.com"
	URL  = "https://" + Host + "/micropub"
	// Token is the access token the fake accepts until Revoke.
	Token = "token-micro"
)

// Post is an entry the fake created.
type Post struct {
	Content, Name, Location string
	Categories              []string
	Photos, PhotoAlts       []string
}

// Server is the fake. Safe for concurrent use.
type Server struct {
	mu      sync.Mutex
	posts   []Post
	revoked bool
	drop    bool
	// NoLocation makes creation answer 201 without a Location header.
	NoLocation bool
	// Accepted makes creation answer 202 instead of 201.
	Accepted bool
}

// New returns a fake endpoint.
func New() *Server { return &Server{} }

// Client returns an http.Client whose every request is answered by the fake.
func (s *Server) Client() *http.Client {
	return &http.Client{
		Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
			rec := httptest.NewRecorder()
			s.serve(rec, r)
			s.mu.Lock()
			drop := s.drop && r.Method == http.MethodPost
			if drop {
				s.drop = false
			}
			s.mu.Unlock()
			if drop {
				return nil, errors.New("fakemicropub: connection reset")
			}
			return rec.Result(), nil
		}),
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

// Posts returns the entries created, oldest first.
func (s *Server) Posts() []Post {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Post(nil), s.posts...)
}

// Revoke makes every request answer 401.
func (s *Server) Revoke() { s.mu.Lock(); s.revoked = true; s.mu.Unlock() }

// Restore undoes Revoke.
func (s *Server) Restore() { s.mu.Lock(); s.revoked = false; s.mu.Unlock() }

// DropNextResponse makes the next creation succeed on the server but fail on the wire.
func (s *Server) DropNextResponse() { s.mu.Lock(); s.drop = true; s.mu.Unlock() }

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r.URL.Hostname() != Host || r.URL.Path != "/micropub" {
		http.NotFound(w, r)
		return
	}
	if s.revoked || r.Header.Get("Authorization") != "Bearer "+Token {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	switch r.Method {
	case http.MethodGet:
		if r.URL.Query().Get("q") != "config" {
			http.Error(w, `{"error":"invalid_request"}`, http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"media-endpoint":"` + URL + `/media","syndicate-to":[]}`))
	case http.MethodPost:
		if r.Header.Get("Content-Type") != "application/x-www-form-urlencoded" {
			http.Error(w, `{"error":"invalid_request"}`, http.StatusBadRequest)
			return
		}
		if err := r.ParseForm(); err != nil || r.PostForm.Get("h") != "entry" {
			http.Error(w, `{"error":"invalid_request"}`, http.StatusBadRequest)
			return
		}
		p := Post{
			Content:    r.PostForm.Get("content"),
			Name:       r.PostForm.Get("name"),
			Categories: r.PostForm["category[]"],
			Photos:     r.PostForm["photo[]"],
			PhotoAlts:  r.PostForm["mp-photo-alt[]"],
			Location:   "https://" + Host + "/2026/11/22/" + strconv.Itoa(len(s.posts)+1),
		}
		s.posts = append(s.posts, p)
		if !s.NoLocation {
			w.Header().Set("Location", p.Location)
		}
		if s.Accepted {
			w.WriteHeader(http.StatusAccepted)
		} else {
			w.WriteHeader(http.StatusCreated)
		}
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
